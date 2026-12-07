// Package olmv0util provides utilities for OLM v0 operator testing.
// This file converts legacy ConfigMap catalog fixtures into in-cluster built
// FBC catalog images, so fixtures authored for the (now deprecated) ConfigMap
// catalog source type keep exercising the same operator content against
// FBC-only catalogs served by operator-registry v2.
package olmv0util

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	o "github.com/onsi/gomega"
	"sigs.k8s.io/yaml"

	exutil "github.com/openshift/operator-framework-olm/tests-extension/test/qe/util"
	"k8s.io/apimachinery/pkg/util/wait"
	e2e "k8s.io/kubernetes/test/e2e/framework"
)

// legacyCSV holds the fields of a ClusterServiceVersion needed to compose an
// FBC bundle entry. The raw manifest is kept verbatim for the bundle image.
type legacyCSV struct {
	name        string
	version     string
	replaces    string
	manifest    []byte
	ownedCRDs   []legacyCRDRef
	packageName string
}

// legacyCRDRef is a GVK description of a CRD owned by a CSV.
type legacyCRDRef struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Kind    string `json:"kind"`
}

// legacyPackage mirrors the legacy packages ConfigMap key entries.
type legacyPackage struct {
	name           string
	defaultChannel string
	channels       []legacyChannel
}

// legacyChannel mirrors a channel entry of a legacy package manifest.
type legacyChannel struct {
	name       string
	currentCSV string
}

// legacyCatalog is the parsed content of a legacy ConfigMap catalog fixture.
type legacyCatalog struct {
	csvs []legacyCSV
	crds [][]byte
	pkgs []legacyPackage
}

// fbcBundleImageRef maps a CSV name to its in-cluster built bundle image.
type bundleImageRefs map[string]string

// FBCCatalogOption customizes BuildFBCCatalogFromLegacyFixture.
type FBCCatalogOption func(*fbcCatalogOptions)

type fbcCatalogOptions struct {
	// skipServeValidation omits the `opm serve --cache-only` build step so
	// catalogs with intentionally invalid content (which opm serve rejects
	// at startup) can still be built as images.
	skipServeValidation bool
	// csvTransform, when set, is applied to each CSV manifest before the
	// bundle image is built. It receives the CSV YAML and returns the
	// modified YAML.
	csvTransform func([]byte) []byte
}

// SkipServeValidation builds the catalog image without pre-populating (and
// thereby validating) the serve cache. Use for fixtures whose content is
// intentionally invalid at serve time.
func SkipServeValidation() FBCCatalogOption {
	return func(o *fbcCatalogOptions) { o.skipServeValidation = true }
}

// WithCSVTransform applies a transform to every CSV manifest before the
// bundle image is built.
func WithCSVTransform(transform func([]byte) []byte) FBCCatalogOption {
	return func(o *fbcCatalogOptions) { o.csvTransform = transform }
}

// legacyTemplateFixture is the subset of an OpenShift Template needed to read
// the ConfigMap objects embedded in legacy catalog fixtures.
type legacyTemplateFixture struct {
	Objects []struct {
		Data map[string]string `json:"data"`
	} `json:"objects"`
}

// parseLegacyCatalogFixture reads a legacy ConfigMap catalog fixture (an
// OpenShift Template whose single object is a ConfigMap carrying the
// clusterServiceVersions, customResourceDefinitions, and packages data keys)
// and returns its parsed content. Template parameters embedded in the data
// (${NAME}, ${NAMESPACE}) are substituted with the provided values.
func parseLegacyCatalogFixture(path, name, namespace string) (*legacyCatalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read legacy catalog fixture: %w", err)
	}
	var fixture legacyTemplateFixture
	if err := yaml.Unmarshal(raw, &fixture); err != nil {
		return nil, fmt.Errorf("parse legacy catalog fixture %s as template: %w", path, err)
	}
	var data map[string]string
	switch {
	case len(fixture.Objects) > 0:
		data = fixture.Objects[0].Data
	default:
		// Some fixtures are plain ConfigMap manifests rather than OpenShift
		// Templates.
		var plain struct {
			Data map[string]string `json:"data"`
		}
		if err := yaml.Unmarshal(raw, &plain); err != nil {
			return nil, fmt.Errorf("parse legacy catalog fixture %s as configmap: %w", path, err)
		}
		data = plain.Data
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("legacy catalog fixture %s has no configmap data", path)
	}
	substitute := func(s string) string {
		s = strings.ReplaceAll(s, "${NAME}", name)
		return strings.ReplaceAll(s, "${NAMESPACE}", namespace)
	}

	catalog := &legacyCatalog{}

	csvList := substitute(data["clusterServiceVersions"])
	var csvMaps []map[string]any
	if err := yaml.Unmarshal([]byte(csvList), &csvMaps); err != nil {
		return nil, fmt.Errorf("parse clusterServiceVersions of %s: %w", path, err)
	}
	for _, m := range csvMaps {
		csv := legacyCSV{}
		if metadata, ok := m["metadata"].(map[string]any); ok {
			if n, ok := metadata["name"].(string); ok {
				csv.name = n
			}
		}
		if spec, ok := m["spec"].(map[string]any); ok {
			if v, ok := spec["version"].(string); ok {
				csv.version = v
			}
			if r, ok := spec["replaces"].(string); ok {
				csv.replaces = r
			}
			if crds, ok := spec["customresourcedefinitions"].(map[string]any); ok {
				if owned, ok := crds["owned"].([]any); ok {
					for _, entry := range owned {
						refBytes, err := json.Marshal(entry)
						if err != nil {
							continue
						}
						var ref legacyCRDRef
						if err := json.Unmarshal(refBytes, &ref); err == nil && ref.Name != "" {
							csv.ownedCRDs = append(csv.ownedCRDs, ref)
						}
					}
				}
			}
		}
		manifest, err := yaml.Marshal(m)
		if err != nil {
			return nil, fmt.Errorf("re-marshal CSV %s of %s: %w", csv.name, path, err)
		}
		csv.manifest = manifest
		catalog.csvs = append(catalog.csvs, csv)
	}

	crdList := substitute(data["customResourceDefinitions"])
	var crdMaps []map[string]any
	if err := yaml.Unmarshal([]byte(crdList), &crdMaps); err != nil {
		// Some fixtures carry the CRD list as strings of YAML documents.
		var crdStrings []string
		if err2 := yaml.Unmarshal([]byte(crdList), &crdStrings); err2 != nil {
			return nil, fmt.Errorf("parse customResourceDefinitions of %s: %v", path, err)
		}
		for _, s := range crdStrings {
			catalog.crds = append(catalog.crds, []byte(s))
		}
	} else {
		for _, m := range crdMaps {
			manifest, err := yaml.Marshal(m)
			if err != nil {
				return nil, fmt.Errorf("re-marshal CRD of %s: %w", path, err)
			}
			catalog.crds = append(catalog.crds, manifest)
		}
	}

	pkgList := substitute(data["packages"])
	var pkgMaps []map[string]any
	if err := yaml.Unmarshal([]byte(pkgList), &pkgMaps); err != nil {
		return nil, fmt.Errorf("parse packages of %s: %w", path, err)
	}
	for _, m := range pkgMaps {
		pkg := legacyPackage{}
		if n, ok := m["packageName"].(string); ok {
			pkg.name = n
		}
		if d, ok := m["defaultChannelName"].(string); ok {
			pkg.defaultChannel = d
		}
		if d, ok := m["defaultChannel"].(string); ok {
			pkg.defaultChannel = d
		}
		if channels, ok := m["channels"].([]any); ok {
			for _, c := range channels {
				cMap, ok := c.(map[string]any)
				if !ok {
					continue
				}
				ch := legacyChannel{}
				if n, ok := cMap["name"].(string); ok {
					ch.name = n
				}
				if csv, ok := cMap["currentCSVName"].(string); ok {
					ch.currentCSV = csv
				}
				if csv, ok := cMap["currentCSV"].(string); ok {
					ch.currentCSV = csv
				}
				pkg.channels = append(pkg.channels, ch)
			}
		}
		catalog.pkgs = append(catalog.pkgs, pkg)
	}

	// Assign each CSV to a package. Legacy fixtures follow the convention
	// that a CSV name starts with its package name; fall back to the first
	// package.
	for i := range catalog.csvs {
		for _, pkg := range catalog.pkgs {
			if strings.HasPrefix(catalog.csvs[i].name, pkg.name+".") {
				catalog.csvs[i].packageName = pkg.name
				break
			}
		}
		if catalog.csvs[i].packageName == "" && len(catalog.pkgs) > 0 {
			catalog.csvs[i].packageName = catalog.pkgs[0].name
			e2e.Logf("CSV %s does not match any package prefix; assigning to package %s", catalog.csvs[i].name, catalog.pkgs[0].name)
		}
	}
	return catalog, nil
}

// bundleImageLabels are the standard OLM bundle image labels read by the
// catalog operator's bundle unpacker.
const bundleDockerfileLabels = `LABEL operators.operatorframework.io.bundle.mediatype.v1=registry+v1
LABEL operators.operatorframework.io.bundle.manifests.v1=manifests/
LABEL operators.operatorframework.io.bundle.metadata.v1=metadata/
`

// buildLegacyBundleImage builds a bundle image in-cluster (binary build,
// scratch base) carrying the CSV and the CRDs it owns, and returns the
// internal registry reference.
func buildLegacyBundleImage(oc *exutil.CLI, namespace, name, pkg string, channels []string, csv []byte, crds [][]byte) string {
	buildDir, err := os.MkdirTemp("", "fbc-bundle-build-")
	o.Expect(err).NotTo(o.HaveOccurred())
	defer func() { _ = os.RemoveAll(buildDir) }()

	manifestsDir := filepath.Join(buildDir, "manifests")
	metadataDir := filepath.Join(buildDir, "metadata")
	for _, dir := range []string{manifestsDir, metadataDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			e2e.Failf("failed to create bundle build dir: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(manifestsDir, "csv.yaml"), csv, 0644); err != nil {
		e2e.Failf("failed to write csv.yaml: %v", err)
	}
	for i, crd := range crds {
		if err := os.WriteFile(filepath.Join(manifestsDir, fmt.Sprintf("crd-%d.yaml", i)), crd, 0644); err != nil {
			e2e.Failf("failed to write crd-%d.yaml: %v", i, err)
		}
	}
	annotations := fmt.Sprintf("annotations:\n"+
		"    operators.operatorframework.io.bundle.mediatype.v1: \"registry+v1\"\n"+
		"    operators.operatorframework.io.bundle.manifests.v1: \"manifests/\"\n"+
		"    operators.operatorframework.io.bundle.metadata.v1: \"metadata/\"\n"+
		"    operators.operatorframework.io.bundle.package.v1: %q\n"+
		"    operators.operatorframework.io.bundle.channels.v1: %q\n",
		pkg, strings.Join(channels, ","))
	if err := os.WriteFile(filepath.Join(metadataDir, "annotations.yaml"), []byte(annotations), 0644); err != nil {
		e2e.Failf("failed to write annotations.yaml: %v", err)
	}
	dockerfile := "FROM scratch\n" +
		bundleDockerfileLabels +
		fmt.Sprintf("LABEL operators.operatorframework.io.bundle.package.v1=%q\n", pkg) +
		fmt.Sprintf("LABEL operators.operatorframework.io.bundle.channels.v1=%q\n", strings.Join(channels, ",")) +
		"ADD ./manifests/*.yaml /manifests/\n" +
		"ADD ./metadata/annotations.yaml /metadata/annotations.yaml\n"
	if err := os.WriteFile(filepath.Join(buildDir, "Dockerfile"), []byte(dockerfile), 0644); err != nil {
		e2e.Failf("failed to write bundle Dockerfile: %v", err)
	}

	imageRef := startBinaryBuildAndWait(oc, namespace, name, buildDir, "")
	e2e.Logf("bundle image built: %s", imageRef)
	return imageRef
}

// BuildFBCCatalogImage builds an FBC catalog image in-cluster from the opm
// base image used by the cluster's catalog operator. When skipServeValidation
// is false the image build pre-populates the serve cache with
// `opm serve --cache-only`, which validates the content at build time; pass
// true for intentionally invalid content that must fail at serve time.
// Returns the internal registry image reference.
func BuildFBCCatalogImage(oc *exutil.CLI, namespace, name, baseImage string, fbcContent []byte, skipServeValidation bool) string {
	buildDir, err := os.MkdirTemp("", "fbc-catalog-build-")
	o.Expect(err).NotTo(o.HaveOccurred())
	defer func() { _ = os.RemoveAll(buildDir) }()

	configsDir := filepath.Join(buildDir, "configs")
	if err := os.MkdirAll(configsDir, 0755); err != nil {
		e2e.Failf("failed to create configs dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(configsDir, "index.json"), fbcContent, 0644); err != nil {
		e2e.Failf("failed to write index.json: %v", err)
	}

	// Dockerfile pattern from
	// https://github.com/operator-framework/operator-registry/blob/master/opm-example.Dockerfile
	dockerfile := "FROM " + baseImage + "\n" +
		"ENTRYPOINT [\"/bin/opm\"]\n" +
		"CMD [\"serve\", \"/configs\", \"--cache-dir=/tmp/cache\"]\n" +
		"COPY configs /configs\n"
	if !skipServeValidation {
		dockerfile += "RUN [\"/bin/opm\", \"serve\", \"/configs\", \"--cache-dir=/tmp/cache\", \"--cache-only\"]\n"
	}
	dockerfile += "LABEL operators.operatorframework.io.index.configs.v1=/configs\n"
	if err := os.WriteFile(filepath.Join(buildDir, "Dockerfile"), []byte(dockerfile), 0644); err != nil {
		e2e.Failf("failed to write catalog Dockerfile: %v", err)
	}

	imageRef := startBinaryBuildAndWait(oc, namespace, name, buildDir, baseImage)
	e2e.Logf("catalog image built: %s", imageRef)
	return imageRef
}

// startBinaryBuildAndWait creates an ImageStream and BuildConfig for a binary
// Docker build, runs it from buildDir, waits for completion, and returns the
// internal registry image reference. When baseImage is empty the Dockerfile's
// own FROM line (e.g. FROM scratch) is used; otherwise the build is based on
// baseImage.
func startBinaryBuildAndWait(oc *exutil.CLI, namespace, name, buildDir, baseImage string) string {
	isTemplate := exutil.FixturePath("testdata", "olm", "custom-schema-imagestream.yaml")
	err := ApplyResourceFromTemplate(oc, "--ignore-unknown-parameters=true", "-f", isTemplate,
		"-p", "NAME="+name, "NAMESPACE="+namespace)
	o.Expect(err).NotTo(o.HaveOccurred())

	bcTemplate := exutil.FixturePath("testdata", "olm", "fbc-bundle-buildconfig.yaml")
	bcParams := []string{"-p", "NAME=" + name, "-p", "NAMESPACE=" + namespace, "-p", "ARCH=" + GetNodeArch(oc)}
	if baseImage != "" {
		bcTemplate = exutil.FixturePath("testdata", "olm", "custom-schema-buildconfig.yaml")
		bcParams = append(bcParams, "-p", "BASE_IMAGE="+baseImage)
	}
	err = ApplyResourceFromTemplate(oc, append([]string{"--ignore-unknown-parameters=true", "-f", bcTemplate}, bcParams...)...)
	o.Expect(err).NotTo(o.HaveOccurred())

	output, err := oc.AsAdmin().WithoutNamespace().Run("start-build").Args(
		name, "-n", namespace, "--from-dir="+buildDir, "--follow",
	).Output()
	if err != nil {
		e2e.Logf("build output: %s", output)
	}
	o.Expect(err).NotTo(o.HaveOccurred())

	err = wait.PollUntilContextTimeout(context.TODO(), 5*time.Second, 300*time.Second, false, func(ctx context.Context) (bool, error) {
		phase, getErr := oc.AsAdmin().WithoutNamespace().Run("get").Args(
			"build", name+"-1", "-n", namespace,
			"-o=jsonpath={.status.phase}",
		).Output()
		if getErr != nil {
			e2e.Logf("error checking build status: %v", getErr)
			return false, nil
		}
		if phase == "Complete" {
			return true, nil
		}
		if phase == "Failed" || phase == "Error" || phase == "Cancelled" {
			return false, fmt.Errorf("build %s-1 failed with phase %s", name, phase)
		}
		return false, nil
	})
	o.Expect(err).NotTo(o.HaveOccurred())

	return fmt.Sprintf("image-registry.openshift-image-registry.svc:5000/%s/%s:latest", namespace, name)
}

// fbcProperty is a single FBC bundle property.
type fbcProperty struct {
	Type  string         `json:"type"`
	Value map[string]any `json:"value"`
}

// fbcEntry is a single FBC channel entry.
type fbcEntry struct {
	Name     string `json:"name"`
	Replaces string `json:"replaces,omitempty"`
}

// composeFBC renders the FBC JSON content for a parsed legacy catalog whose
// CSVs are backed by the provided bundle image references. One JSON object
// per line, the same format opm serves from a configs directory.
func composeFBC(catalog *legacyCatalog, refs bundleImageRefs) []byte {
	var lines []string

	for _, pkg := range catalog.pkgs {
		pkgEntry := map[string]any{
			"schema": "olm.package",
			"name":   pkg.name,
		}
		if pkg.defaultChannel != "" {
			pkgEntry["defaultChannel"] = pkg.defaultChannel
		}
		line, err := json.Marshal(pkgEntry)
		o.Expect(err).NotTo(o.HaveOccurred())
		lines = append(lines, string(line))

		// Entries are the package's CSVs (with their upgrade edges) plus the
		// channel head declared by the legacy package manifest — but only
		// when the head matches one of the CSVs. A head that matches no
		// bundle keeps the channel entries head-only, which leaves the real
		// bundles outside every channel and makes opm serve reject the
		// catalog at startup, mirroring bad legacy fixtures.
		for _, ch := range pkg.channels {
			entries := []fbcEntry{}
			seen := map[string]bool{}
			headMatchesCSV := false
			for i := range catalog.csvs {
				if catalog.csvs[i].packageName != pkg.name {
					continue
				}
				if catalog.csvs[i].name == ch.currentCSV {
					headMatchesCSV = true
				}
			}
			if headMatchesCSV {
				for i := range catalog.csvs {
					if catalog.csvs[i].packageName != pkg.name || seen[catalog.csvs[i].name] {
						continue
					}
					seen[catalog.csvs[i].name] = true
					entries = append(entries, fbcEntry{Name: catalog.csvs[i].name, Replaces: catalog.csvs[i].replaces})
				}
			}
			if ch.currentCSV != "" && !seen[ch.currentCSV] {
				entries = append(entries, fbcEntry{Name: ch.currentCSV})
			}
			channel := map[string]any{
				"schema":  "olm.channel",
				"name":    ch.name,
				"package": pkg.name,
				"entries": entries,
			}
			line, err := json.Marshal(channel)
			o.Expect(err).NotTo(o.HaveOccurred())
			lines = append(lines, string(line))
		}
	}

	for i := range catalog.csvs {
		csv := &catalog.csvs[i]
		props := []fbcProperty{{
			Type:  "olm.package",
			Value: map[string]any{"packageName": csv.packageName, "version": csv.version},
		}}
		for _, owned := range csv.ownedCRDs {
			group := ""
			if parts := strings.SplitN(owned.Name, ".", 2); len(parts) == 2 {
				group = parts[1]
			}
			props = append(props, fbcProperty{
				Type:  "olm.gvk",
				Value: map[string]any{"group": group, "kind": owned.Kind, "version": owned.Version},
			})
		}
		bundle := map[string]any{
			"schema":     "olm.bundle",
			"name":       csv.name,
			"package":    csv.packageName,
			"image":      refs[csv.name],
			"properties": props,
		}
		line, err := json.Marshal(bundle)
		o.Expect(err).NotTo(o.HaveOccurred())
		lines = append(lines, string(line))
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// BuildFBCCatalogFromLegacyFixture converts a legacy ConfigMap catalog
// fixture into an FBC catalog: it builds a bundle image in-cluster for every
// CSV in the fixture, composes the FBC content, builds the catalog image from
// the opm base image used by the cluster's catalog operator, and returns the
// catalog image reference. Pass SkipServeValidation for fixtures whose
// content is intentionally invalid at serve time.
func BuildFBCCatalogFromLegacyFixture(oc *exutil.CLI, namespace, name, fixturePath string, opts ...FBCCatalogOption) string {
	options := fbcCatalogOptions{}
	for _, opt := range opts {
		opt(&options)
	}

	catalog, err := parseLegacyCatalogFixture(fixturePath, name, namespace)
	o.Expect(err).NotTo(o.HaveOccurred())
	o.Expect(catalog.pkgs).NotTo(o.BeEmpty(), "legacy fixture %s has no packages", fixturePath)

	refs := bundleImageRefs{}
	for i := range catalog.csvs {
		csv := &catalog.csvs[i]
		manifest := csv.manifest
		if options.csvTransform != nil {
			manifest = options.csvTransform(manifest)
		}
		// Bundle carries the CSV plus the CRDs its CSV owns.
		var ownedCRDs [][]byte
		for _, crd := range catalog.crds {
			var crdMap map[string]any
			if err := yaml.Unmarshal(crd, &crdMap); err != nil {
				continue
			}
			crdName, _ := crdMap["metadata"].(map[string]any)["name"].(string)
			for _, owned := range csv.ownedCRDs {
				if owned.Name == crdName {
					ownedCRDs = append(ownedCRDs, crd)
					break
				}
			}
		}
		channels := []string{}
		for _, pkg := range catalog.pkgs {
			if pkg.name == csv.packageName {
				for _, ch := range pkg.channels {
					channels = append(channels, ch.name)
				}
			}
		}
		bundleName := fmt.Sprintf("%s-bundle-%d", name, i)
		refs[csv.name] = buildLegacyBundleImage(oc, namespace, bundleName, csv.packageName, channels, manifest, ownedCRDs)
	}

	fbcContent := composeFBC(catalog, refs)
	baseImage := GetOPMBaseImage(oc)
	imageRef := BuildFBCCatalogImage(oc, namespace, name, baseImage, fbcContent, options.skipServeValidation)
	e2e.Logf("FBC catalog image built from legacy fixture %s: %s", filepath.Base(fixturePath), imageRef)
	return imageRef
}

// ReadLegacyFixtureCSVManifests returns the CSV manifests of a legacy
// ConfigMap catalog fixture, with template parameters substituted. It lets
// tests inspect fixture content (e.g. a CSV's minKubeVersion) without a
// cluster round-trip.
func ReadLegacyFixtureCSVManifests(path, name, namespace string) [][]byte {
	catalog, err := parseLegacyCatalogFixture(path, name, namespace)
	o.Expect(err).NotTo(o.HaveOccurred())
	var manifests [][]byte
	for i := range catalog.csvs {
		manifests = append(manifests, catalog.csvs[i].manifest)
	}
	return manifests
}

// UpdateCatalogSourceImage patches a CatalogSource to a new image and waits
// for its connection to return to READY.
func (catsrc *CatalogSourceDescription) UpdateCatalogSourceImage(oc *exutil.CLI, newImage string) {
	_, err := oc.AsAdmin().WithoutNamespace().Run("patch").Args(
		"catsrc", catsrc.Name, "-n", catsrc.Namespace,
		"--type", "merge", "-p", fmt.Sprintf(`{"spec":{"image":%q}}`, newImage),
	).Output()
	o.Expect(err).NotTo(o.HaveOccurred())
	err = wait.PollUntilContextTimeout(context.TODO(), 10*time.Second, 300*time.Second, false, func(ctx context.Context) (bool, error) {
		status, _ := oc.AsAdmin().WithoutNamespace().Run("get").Args(
			"catsrc", catsrc.Name, "-n", catsrc.Namespace,
			"-o=jsonpath={.status..lastObservedState}",
		).Output()
		if status != "READY" {
			e2e.Logf("catsrc %s lastObservedState is %s, not READY", catsrc.Name, status)
			return false, nil
		}
		return true, nil
	})
	exutil.AssertWaitPollNoErr(err, fmt.Sprintf("catsrc %s did not return to READY after image update", catsrc.Name))
}
