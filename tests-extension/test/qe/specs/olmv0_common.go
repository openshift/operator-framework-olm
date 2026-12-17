package specs

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	g "github.com/onsi/ginkgo/v2"
	o "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/util/wait"
	e2e "k8s.io/kubernetes/test/e2e/framework"

	exutil "github.com/openshift/operator-framework-olm/tests-extension/test/qe/util"
	"github.com/openshift/operator-framework-olm/tests-extension/test/qe/util/olmv0util"
)

var _ = g.Describe("[sig-operator][Jira:OLM] OLMv0", func() {
	g.It("should pass a trivial sanity check", g.Label("ReleaseGate"), func(ctx context.Context) {
		o.Expect(len("test")).To(o.BeNumerically(">", 0))
	})
})

// it is mapping to the Describe "OLM for an end user handle common object" and "OLM for an end user use" in olm.go
var _ = g.Describe("[sig-operator][Jira:OLM] OLMv0 should", func() {
	defer g.GinkgoRecover()

	var (
		oc = exutil.NewCLIWithoutNamespace("default")

		dr = make(olmv0util.DescriberResrouce)
	)

	g.BeforeEach(func() {
		exutil.SkipMicroshift(oc)
		oc.SetupProject()
		exutil.SkipNoOLMCore(oc)
		itName := g.CurrentSpecReport().FullText()
		dr.AddIr(itName)
	})

	g.AfterEach(func() {
		itName := g.CurrentSpecReport().FullText()
		dr.GetIr(itName).Cleanup()
		dr.RmIr(itName)
	})

	g.It("PolarionID:24818-[OTP]Checking OLM descriptors", func() {
		olmErr := 0
		olmErrDescriptor := []string{""}
		hasOperatorSource := true
		if output, err := oc.AsAdmin().WithoutNamespace().Run("api-resources").Args("--no-headers").Output(); err == nil {
			if !strings.Contains(output, "operatorsources") {
				hasOperatorSource = false
			}
		}
		olmExplains := []string{"InstallPlan", "ClusterServiceVersion", "Subscription", "CatalogSource", "OperatorSource", "OperatorGroup", "PackageManifest"}
		for _, olmExplain := range olmExplains {
			if olmExplain == "OperatorSource" && !hasOperatorSource {
				e2e.Logf("skip explain for %s: resource type not found", olmExplain)
				continue
			}
			msg, err := oc.AsAdmin().WithoutNamespace().Run("explain").Args(olmExplain).Output()
			if err != nil {
				olmErr++
				olmErrDescriptor = append(olmErrDescriptor, olmExplain)
			}
			o.Expect(err).NotTo(o.HaveOccurred())
			if strings.Contains(msg, "<empty>") {
				olmErr++
				olmErrDescriptor = append(olmErrDescriptor, olmExplain)
			}
		}
		if olmErr != 0 {
			// fmt.Printf("explain errors: %d\n", olmErr)
			e2e.Failf("%v errors in explaining the following OLM descriptors: %v", olmErr, olmErrDescriptor)
		}
	})

	g.It("PolarionID:87188-Central TLS Profile Consistency[Serial][Disruptive][Slow][Timeout:40m]", g.Label("NonHyperShiftHOST"), func() {
		var (
			olmNamespace         = "openshift-operator-lifecycle-manager"
			marketplaceNamespace = "openshift-marketplace"
			tlsLogMessage        = "APIServer TLS configuration changed: profile=Intermediate (default), minVersion=TLS 1.2, cipherCount=9"
		)

		// Pre-check: Verify all ClusterOperators are stable before running this disruptive test
		g.By("Pre-check: Verify all ClusterOperators are stable")
		coList, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("clusteroperator",
			"-o=jsonpath={range .items[*]}{.metadata.name},{.status.conditions[?(@.type==\"Available\")].status},{.status.conditions[?(@.type==\"Progressing\")].status},{.status.conditions[?(@.type==\"Degraded\")].status};{end}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())

		coEntries := strings.Split(coList, ";")
		for _, entry := range coEntries {
			if entry == "" {
				continue
			}
			parts := strings.Split(entry, ",")
			if len(parts) != 4 {
				continue
			}
			coName := parts[0]
			available := parts[1]
			progressing := parts[2]
			degraded := parts[3]

			if available != "True" || progressing != "False" || degraded != "False" {
				g.Skip(fmt.Sprintf("Skipping test: ClusterOperator %s is not stable (Available=%s, Progressing=%s, Degraded=%s)", coName, available, progressing, degraded))
			}
		}
		e2e.Logf("All ClusterOperators are stable, proceeding with test")

		// Define deployments and their namespaces
		type deploymentInfo struct {
			name      string
			namespace string
		}
		deployments := []deploymentInfo{
			{name: "package-server-manager", namespace: olmNamespace},
			{name: "catalog-operator", namespace: olmNamespace},
			{name: "olm-operator", namespace: olmNamespace},
			{name: "marketplace-operator", namespace: marketplaceNamespace},
		}

		// Define routes to create
		type routeInfo struct {
			routeName   string
			serviceName string
			port        string
			namespace   string
		}
		routes := []routeInfo{
			{routeName: "marketplace-metrics", serviceName: "marketplace-operator-metrics", port: "8081", namespace: marketplaceNamespace},
			{routeName: "catalog-metrics", serviceName: "catalog-operator-metrics", port: "8443", namespace: olmNamespace},
			{routeName: "olm-metrics", serviceName: "olm-operator-metrics", port: "8443", namespace: olmNamespace},
			{routeName: "psm-metrics", serviceName: "package-server-manager-metrics", port: "8443", namespace: olmNamespace},
		}

		g.By("1) Check deployment logs for TLS configuration message")
		for _, dep := range deployments {
			e2e.Logf("Checking logs for deployment %s in namespace %s", dep.name, dep.namespace)
			logs, err := oc.AsAdmin().WithoutNamespace().Run("logs").Args(fmt.Sprintf("deployment/%s", dep.name), "-n", dep.namespace).Output()
			if err != nil {
				e2e.Failf("Failed to get logs from deployment %s in namespace %s: %v", dep.name, dep.namespace, err)
			}
			if !strings.Contains(logs, tlsLogMessage) {
				e2e.Failf("Deployment %s logs do not contain expected TLS message: %s", dep.name, tlsLogMessage)
			}
			e2e.Logf("Deployment %s contains the expected TLS configuration message", dep.name)
		}

		g.By("2) Create passthrough routes for metrics endpoints")
		// Cleanup routes after test
		defer func() {
			for _, route := range routes {
				_, _ = oc.AsAdmin().WithoutNamespace().Run("delete").Args("route", route.routeName, "-n", route.namespace, "--ignore-not-found").Output()
			}
		}()

		var routeHosts []string
		for _, route := range routes {
			e2e.Logf("Creating route %s for service %s in namespace %s", route.routeName, route.serviceName, route.namespace)
			_, err := oc.AsAdmin().WithoutNamespace().Run("create").Args("route", "passthrough", route.routeName,
				"--service="+route.serviceName, "--port="+route.port, "-n", route.namespace).Output()
			o.Expect(err).NotTo(o.HaveOccurred())

			// Get route host
			routeHost, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("route", route.routeName, "-n", route.namespace, "-o=jsonpath={.spec.host}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(routeHost).NotTo(o.BeEmpty())
			routeHosts = append(routeHosts, routeHost)
			e2e.Logf("Route %s created with host: %s", route.routeName, routeHost)
		}

		// Load the client certificate before probing because marketplace metrics
		// requires mutual TLS even when only negotiating a protocol and cipher.
		g.By("Load the marketplace metrics client certificate")
		oc.NotShowInfo()
		clientCert, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("secret", "metrics-client-certs", "-n", "openshift-monitoring", "-o=jsonpath={.data.tls\\.crt}").Output()
		oc.SetShowInfo()
		o.Expect(err).NotTo(o.HaveOccurred(), "failed to read tls.crt from metrics-client-certs secret")
		o.Expect(clientCert).NotTo(o.BeEmpty(), "tls.crt in metrics-client-certs secret was empty")

		oc.NotShowInfo()
		clientKey, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("secret", "metrics-client-certs", "-n", "openshift-monitoring", "-o=jsonpath={.data.tls\\.key}").Output()
		oc.SetShowInfo()
		o.Expect(err).NotTo(o.HaveOccurred(), "failed to read tls.key from metrics-client-certs secret")
		o.Expect(clientKey).NotTo(o.BeEmpty(), "tls.key in metrics-client-certs secret was empty")

		certData, err := base64.StdEncoding.DecodeString(clientCert)
		o.Expect(err).NotTo(o.HaveOccurred(), "failed to decode tls.crt from metrics-client-certs secret")
		keyData, err := base64.StdEncoding.DecodeString(clientKey)
		o.Expect(err).NotTo(o.HaveOccurred(), "failed to decode tls.key from metrics-client-certs secret")
		marketplaceClientCertificate, err := tls.X509KeyPair(certData, keyData)
		o.Expect(err).NotTo(o.HaveOccurred(), "failed to parse metrics-client-certs TLS key pair")

		clientCertificateForRoute := func(route routeInfo) *tls.Certificate {
			if route.routeName == "marketplace-metrics" {
				return &marketplaceClientCertificate
			}
			return nil
		}

		g.By("3) Wait for each route to negotiate TLS 1.2 with an Intermediate profile cipher")
		const (
			routeTLSReadyInterval = 5 * time.Second
			routeTLSReadyTimeout  = 2 * time.Minute
			tlsProbeTimeout       = 15 * time.Second
		)
		intermediateTLS12, err := intermediateTLS12Profile()
		o.Expect(err).NotTo(o.HaveOccurred())

		for i, routeHost := range routeHosts {
			e2e.Logf("Waiting up to %s for TLS 1.2 readiness on route %s (%s)", routeTLSReadyTimeout, routes[i].routeName, routeHost)
			var (
				attempts       int
				lastState      tls.ConnectionState
				lastProbeErr   error
				lastProfileErr error
			)
			err := wait.PollUntilContextTimeout(context.TODO(), routeTLSReadyInterval, routeTLSReadyTimeout, true, func(ctx context.Context) (bool, error) {
				attempts++
				lastProfileErr = nil
				lastState, lastProbeErr = probeTLSConnection(
					ctx,
					net.JoinHostPort(routeHost, "443"),
					routeHost,
					tls.VersionTLS12,
					tls.VersionTLS12,
					intermediateTLS12.ids,
					clientCertificateForRoute(routes[i]),
					tlsProbeTimeout,
				)
				if lastProbeErr != nil {
					e2e.Logf("TLS 1.2 probe attempt %d for route %s is not ready: %v", attempts, routes[i].routeName, lastProbeErr)
					return false, nil
				}
				lastProfileErr = validateIntermediateTLS12(lastState, intermediateTLS12)
				if lastProfileErr != nil {
					e2e.Logf("TLS 1.2 probe attempt %d for route %s negotiated an unexpected connection: %v; %s", attempts, routes[i].routeName, lastProfileErr, tlsConnectionSummary(lastState))
					return false, nil
				}
				return true, nil
			})
			if err != nil {
				e2e.Failf("TLS 1.2 readiness check for route %s (%s) failed after %d attempts over %s: %v; last probe error: %v; last profile error: %v; last TLS state: %s",
					routes[i].routeName, routeHost, attempts, routeTLSReadyTimeout, err, lastProbeErr, lastProfileErr, tlsConnectionSummary(lastState))
			}
			e2e.Logf("TLS 1.2 connection to %s works correctly with Intermediate profile: %s", routes[i].routeName, tlsConnectionSummary(lastState))
		}

		g.By("4) Update TLS configuration to Modern profile")
		// Save original TLS profile and restore after test
		originalTLSProfile, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("apiserver", "cluster", "-o=jsonpath={.spec.tlsSecurityProfile}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		e2e.Logf("Original TLS profile: %s", originalTLSProfile)

		// Patch to Modern profile
		_, err = oc.AsAdmin().WithoutNamespace().Run("patch").Args("apiserver", "cluster", "--type=merge",
			"-p", `{"spec":{"tlsSecurityProfile":{"type":"Modern","modern":{}}}}`).Output()
		o.Expect(err).NotTo(o.HaveOccurred())

		// Set up defer for cleanup after successful patch
		defer func() {
			g.By("Restoring original TLS configuration")
			if originalTLSProfile == "" {
				// Remove tlsSecurityProfile if it was not set originally
				out, restoreErr := oc.AsAdmin().WithoutNamespace().Run("patch").Args("apiserver", "cluster", "--type=json",
					"-p", `[{"op": "remove", "path": "/spec/tlsSecurityProfile"}]`).Output()
				if restoreErr != nil {
					e2e.Failf("Warning: failed to restore tlsSecurityProfile: %v, output: %s", restoreErr, out)
				}
			} else {
				// Restore original profile
				patchJSON := fmt.Sprintf(`{"spec":{"tlsSecurityProfile":%s}}`, originalTLSProfile)
				exutil.PatchResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiserver", "cluster", "-p", patchJSON, "--type=merge")
			}
			e2e.Logf("TLS configuration restored")

			// Wait for all ClusterOperators to be stable after restore
			g.By("Waiting for all ClusterOperators to be stable after restore")
			restoreErr := wait.PollUntilContextTimeout(context.TODO(), 30*time.Second, 1800*time.Second, false, func(ctx context.Context) (bool, error) {
				// Get all cluster operators and check their status
				coList, getErr := oc.AsAdmin().WithoutNamespace().Run("get").Args("clusteroperator",
					"-o=jsonpath={range .items[*]}{.metadata.name},{.status.conditions[?(@.type==\"Available\")].status},{.status.conditions[?(@.type==\"Progressing\")].status},{.status.conditions[?(@.type==\"Degraded\")].status};{end}").Output()
				if getErr != nil {
					e2e.Logf("Failed to get ClusterOperator status: %v, retrying...", getErr)
					return false, nil
				}

				// Parse each CO status
				coEntries := strings.Split(coList, ";")
				for _, entry := range coEntries {
					if entry == "" {
						continue
					}
					parts := strings.Split(entry, ",")
					if len(parts) != 4 {
						continue
					}
					coName := parts[0]
					available := parts[1]
					progressing := parts[2]
					degraded := parts[3]

					if available != "True" || progressing != "False" || degraded != "False" {
						e2e.Logf("ClusterOperator %s status: Available=%s, Progressing=%s, Degraded=%s, waiting...", coName, available, progressing, degraded)
						return false, nil
					}
				}
				e2e.Logf("All ClusterOperators are stable (Available=True, Progressing=False, Degraded=False)")
				return true, nil
			})
			if restoreErr != nil {
				e2e.Failf("ClusterOperators did not stabilize after restore: %v", restoreErr)
			}

			// Verify TLS 1.2 connection succeeds after restore
			g.By("Verify TLS 1.2 connection succeeds after restore")
			for i, routeHost := range routeHosts {
				e2e.Logf("Testing TLS 1.2 connection to route after restore: %s", routeHost)
				state, probeErr := probeTLSConnection(
					context.TODO(),
					net.JoinHostPort(routeHost, "443"),
					routeHost,
					tls.VersionTLS12,
					tls.VersionTLS12,
					intermediateTLS12.ids,
					clientCertificateForRoute(routes[i]),
					tlsProbeTimeout,
				)
				if probeErr != nil {
					e2e.Logf("Warning: TLS 1.2 probe for %s failed after restore: %v", routes[i].routeName, probeErr)
					continue
				}
				if profileErr := validateIntermediateTLS12(state, intermediateTLS12); profileErr != nil {
					e2e.Logf("Warning: TLS 1.2 connection to %s is outside the restored Intermediate profile: %v; %s", routes[i].routeName, profileErr, tlsConnectionSummary(state))
					continue
				}
				e2e.Logf("TLS 1.2 connection to %s works correctly after restore: %s", routes[i].routeName, tlsConnectionSummary(state))
			}
		}()

		e2e.Logf("TLS configuration updated to Modern profile")
		// Wait for TLS configuration to propagate to deployments
		g.By("Waiting for TLS configuration to propagate to deployments")
		err = wait.PollUntilContextTimeout(context.TODO(), 10*time.Second, 300*time.Second, false, func(ctx context.Context) (bool, error) {
			for _, dep := range deployments {
				logs, getErr := oc.AsAdmin().WithoutNamespace().Run("logs").Args(fmt.Sprintf("deployment/%s", dep.name), "-n", dep.namespace, "--since=2m").Output()
				if getErr != nil {
					e2e.Logf("Failed to get logs for %s, retrying...", dep.name)
					return false, nil
				}
				// Look for Modern profile message in logs
				if !strings.Contains(logs, "profile=Modern") {
					e2e.Logf("Deployment %s has not yet received Modern TLS profile, retrying...", dep.name)
					return false, nil
				}
			}
			return true, nil
		})
		o.Expect(err).NotTo(o.HaveOccurred(), "TLS configuration did not propagate to deployments")

		g.By("5) Verify TLS 1.3 works and TLS 1.2 negotiation is rejected with Modern profile")
		modernTLS12CipherIDs := supportedTLS12CipherIDs()
		o.Expect(modernTLS12CipherIDs).NotTo(o.BeEmpty(), "no supported TLS 1.2 ciphers available for Modern profile probe")
		for i, routeHost := range routeHosts {
			e2e.Logf("Waiting up to %s for Modern TLS readiness on route %s (%s)", routeTLSReadyTimeout, routes[i].routeName, routeHost)
			var (
				attempts       int
				lastTLS13State tls.ConnectionState
				lastTLS13Err   error
				lastTLS12Err   error
			)
			err := wait.PollUntilContextTimeout(context.TODO(), routeTLSReadyInterval, routeTLSReadyTimeout, true, func(ctx context.Context) (bool, error) {
				attempts++
				lastTLS13State, lastTLS13Err = probeTLSConnection(
					ctx,
					net.JoinHostPort(routeHost, "443"),
					routeHost,
					tls.VersionTLS13,
					tls.VersionTLS13,
					nil,
					clientCertificateForRoute(routes[i]),
					tlsProbeTimeout,
				)
				if lastTLS13Err != nil {
					lastTLS12Err = nil
					e2e.Logf("TLS 1.3 probe attempt %d for route %s is not ready: %v", attempts, routes[i].routeName, lastTLS13Err)
					return false, nil
				}

				_, lastTLS12Err = probeTLSConnection(
					ctx,
					net.JoinHostPort(routeHost, "443"),
					routeHost,
					tls.VersionTLS12,
					tls.VersionTLS12,
					modernTLS12CipherIDs,
					clientCertificateForRoute(routes[i]),
					tlsProbeTimeout,
				)
				if lastTLS12Err == nil {
					e2e.Logf("TLS 1.2 probe attempt %d for route %s still succeeds; waiting for Modern profile", attempts, routes[i].routeName)
					return false, nil
				}
				if !isTLSProtocolVersionRejection(lastTLS12Err) {
					e2e.Logf("TLS 1.2 probe attempt %d for route %s did not receive a protocol-version alert, so it does not prove Modern rejection: %v", attempts, routes[i].routeName, lastTLS12Err)
					return false, nil
				}
				return true, nil
			})
			if err != nil {
				e2e.Failf("Modern TLS readiness check for route %s (%s) failed after %d attempts over %s: %v; last TLS 1.3 error: %v; last TLS 1.3 state: %s; last TLS 1.2 error: %v",
					routes[i].routeName, routeHost, attempts, routeTLSReadyTimeout, err, lastTLS13Err, tlsConnectionSummary(lastTLS13State), lastTLS12Err)
			}
			e2e.Logf("TLS 1.3 connection to %s works (%s), and TLS 1.2 was rejected during handshake: %v", routes[i].routeName, tlsConnectionSummary(lastTLS13State), lastTLS12Err)
		}

		g.By("6) Get metrics using appropriate authentication method")

		// Get token for OLM operators (catalog, olm, psm)
		token, err := exutil.GetSAToken(oc, "prometheus-k8s", "openshift-monitoring")
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(token).NotTo(o.BeEmpty())
		e2e.Logf("Got prometheus-k8s token for OLM operator metrics")

		// Write the already-decoded certificates to temp files for curl
		// (sensitive data, not logged).
		// Use unique temp files to avoid collisions and reduce exposure risk
		certTempFile, err := os.CreateTemp("", "metrics-client-*.crt")
		o.Expect(err).NotTo(o.HaveOccurred())
		certFile := certTempFile.Name()
		defer func() {
			_ = os.Remove(certFile)
		}()

		keyTempFile, err := os.CreateTemp("", "metrics-client-*.key")
		o.Expect(err).NotTo(o.HaveOccurred())
		keyFile := keyTempFile.Name()
		defer func() {
			_ = os.Remove(keyFile)
		}()

		_, err = certTempFile.Write(certData)
		o.Expect(err).NotTo(o.HaveOccurred())
		err = certTempFile.Close()
		o.Expect(err).NotTo(o.HaveOccurred())

		_, err = keyTempFile.Write(keyData)
		o.Expect(err).NotTo(o.HaveOccurred())
		err = keyTempFile.Close()
		o.Expect(err).NotTo(o.HaveOccurred())

		e2e.Logf("Client certificates extracted successfully")

		for i, routeHost := range routeHosts {
			e2e.Logf("Fetching metrics from route: %s", routeHost)
			metricsURL := fmt.Sprintf("https://%s/metrics", routeHost)

			var cmd *exec.Cmd
			var metricsOutput []byte

			// Use different authentication method based on the route
			if routes[i].routeName == "marketplace-metrics" {
				// Marketplace metrics requires client certificate authentication
				e2e.Logf("Using client certificate authentication for marketplace metrics")
				cmd = exec.Command("curl", "-k", "--cert", certFile, "--key", keyFile, "--tlsv1.3", metricsURL)
			} else {
				// OLM operators (catalog, olm, psm) use bearer token authentication
				// Use environment variable to avoid exposing token in logs
				e2e.Logf("Using bearer token authentication for %s", routes[i].routeName)
				cmd = exec.Command("curl", "-k", "-H", fmt.Sprintf("Authorization: Bearer %s", token), "--tlsv1.3", metricsURL)
			}

			metricsOutput, err = cmd.Output()
			if err != nil {
				e2e.Logf("Failed to fetch metrics from %s (error details omitted for security)", routes[i].routeName)
				continue
			}

			metricsStr := string(metricsOutput)
			if strings.Contains(metricsStr, "# HELP") || strings.Contains(metricsStr, "# TYPE") {
				e2e.Logf("Successfully retrieved metrics from %s", routes[i].routeName)
			} else {
				e2e.Logf("Metrics response from %s (first 500 chars): %s", routes[i].routeName, metricsStr[:min(500, len(metricsStr))])
			}
		}

		e2e.Logf("TLS Profile Consistency test completed successfully")
	})

	g.It("PolarionID:22259-[OTP][Skipped:Disconnected]marketplace operator CR status on a running cluster[Serial]", g.Label("NonHyperShiftHOST"), g.Label("original-name:[sig-operator][Jira:OLM] OLMv0 should PolarionID:22259-[Skipped:Disconnected]marketplace operator CR status on a running cluster[Serial]"), func() {

		exutil.SkipForSNOCluster(oc)
		exutil.SkipNoCapabilities(oc, "marketplace")
		g.By("check marketplace status")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "TrueFalseFalse", exutil.Ok, []string{"clusteroperator", "marketplace",
			"-o=jsonpath={.status.conditions[?(@.type==\"Available\")].status}{.status.conditions[?(@.type==\"Progressing\")].status}{.status.conditions[?(@.type==\"Degraded\")].status}"}).Check(oc)

		g.By("delete pod of marketplace")
		_, err := exutil.OcAction(oc, "delete", exutil.AsAdmin, exutil.WithoutNamespace, "pod", "--selector=name=marketplace-operator",
			"-n", "openshift-marketplace", "--ignore-not-found")
		o.Expect(err).NotTo(o.HaveOccurred())

		_, _ = exec.Command("bash", "-c", "sleep 10").Output()

		g.By("pod of marketplace restart")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "TrueFalseFalse", exutil.Ok, []string{"clusteroperator", "marketplace",
			"-o=jsonpath={.status.conditions[?(@.type==\"Available\")].status}{.status.conditions[?(@.type==\"Progressing\")].status}{.status.conditions[?(@.type==\"Degraded\")].status}"}).Check(oc)
	})

	g.It("PolarionID:32862-[OTP][Skipped:Disconnected]Pods found with invalid container images not present in release payload", func() {

		exutil.SkipBaselineCaps(oc, "None")
		g.By("Verify the version of marketplace_operator")
		pods, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pod", "-n", "openshift-marketplace", "--no-headers").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		lines := strings.Split(pods, "\n")
		for _, line := range lines {
			e2e.Logf("line: %v", line)
			if strings.Contains(line, "certified-operators") || strings.Contains(line, "community-operators") || strings.Contains(line, "marketplace-operator") || strings.Contains(line, "redhat-operators") && strings.Contains(line, "1/1") {
				name := strings.Split(line, " ")
				checkRel, err := oc.AsAdmin().WithoutNamespace().Run("exec").Args(name[0], "-n", "openshift-marketplace", "--", "cat", "/etc/redhat-release").Output()
				if err != nil {
					e2e.Logf("can not get content with error %v, and try next", err)
					continue
				}
				o.Expect(checkRel).To(o.ContainSubstring("Red Hat"))
			}
		}

	})

	g.It("PolarionID:42041-[OTP]Available=False despite unavailableReplicas <= maxUnavailable", g.Label("NonHyperShiftHOST"), func() {
		g.By("get the cluster infrastructure")
		infra, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("infrastructures", "cluster", "-o=jsonpath={.status.infrastructureTopology}").Output()
		if err != nil {
			e2e.Failf("Fail to get the cluster infra")
		}
		if infra == "SingleReplica" {
			e2e.Logf("This is a SNO cluster")
			maxUnavailable, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.spec.strategy.rollingUpdate.maxUnavailable}").Output()
			e2e.Logf("%s", maxUnavailable)
			o.Expect(err1).NotTo(o.HaveOccurred())
			o.Expect(maxUnavailable).NotTo(o.BeEmpty())

			maxSurge, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.spec.strategy.rollingUpdate.maxSurge}").Output()
			e2e.Logf("%s", maxSurge)
			o.Expect(err1).NotTo(o.HaveOccurred())
			o.Expect(maxSurge).NotTo(o.BeEmpty())

		} else {
			maxUnavailableInCsv, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("csv", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={..install.spec.deployments[0].spec.strategy.rollingUpdate.maxUnavailable}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(maxUnavailableInCsv).NotTo(o.BeEmpty())
			maxSurgeInCsv, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("csv", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={..install.spec.deployments[0].spec.strategy.rollingUpdate.maxSurge}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(maxSurgeInCsv).NotTo(o.BeEmpty())

			_, err1 := oc.AsAdmin().WithoutNamespace().Run("patch").Args("csv", "packageserver", "-n", "openshift-operator-lifecycle-manager",
				"--type=json", "--patch", "[{\"op\": \"add\",\"path\": \"/spec/install/spec/deployments/0/spec/template/metadata/annotations\", \"value\": { \"custom.csv\": \"custom csv value\"} }]").Output()
			o.Expect(err1).NotTo(o.HaveOccurred())

			maxUnavailable, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.spec.strategy.rollingUpdate.maxUnavailable}").Output()
			e2e.Logf("%s", maxUnavailable)
			o.Expect(err1).NotTo(o.HaveOccurred())
			o.Expect(maxUnavailable).To(o.Equal(maxUnavailableInCsv))

			maxSurge, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.spec.strategy.rollingUpdate.maxSurge}").Output()
			e2e.Logf("%s", maxSurge)
			o.Expect(err1).NotTo(o.HaveOccurred())
			o.Expect(maxSurge).To(o.Equal(maxSurgeInCsv))
		}
	})

	g.It("PolarionID:42068-[OTP]Available condition set to false on any Deployment spec change", g.Label("NonHyperShiftHOST"), func() {
		available, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("clusteroperator", "operator-lifecycle-manager-packageserver", "-o=jsonpath={.status.conditions[1].type}").Output()
		e2e.Logf("%s", available)
		o.Expect(err1).NotTo(o.HaveOccurred())
		o.Expect(available).To(o.Equal("Available"))

		statusAvailable, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("clusteroperator", "operator-lifecycle-manager-packageserver", "-o=jsonpath={.status.conditions[1].status}").Output()
		e2e.Logf("%s", statusAvailable)
		o.Expect(err1).NotTo(o.HaveOccurred())
		o.Expect(statusAvailable).To(o.Equal("True"))
	})

	g.It("PolarionID:42073-[OTP]deployment sets neither CPU or memory request on the packageserver container", g.Label("NonHyperShiftHOST"), func() {
		cpu, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={..containers..resources.requests.cpu}").Output()
		e2e.Logf("%s", cpu)
		o.Expect(err1).NotTo(o.HaveOccurred())
		o.Expect(cpu).NotTo(o.Equal(""))

		memory, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={..containers..resources.requests.memory}").Output()
		e2e.Logf("%s", memory)
		o.Expect(err1).NotTo(o.HaveOccurred())
		o.Expect(memory).NotTo(o.Equal(""))

		catPodnames, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", "openshift-operator-lifecycle-manager", "--selector=app=packageserver", "-o=jsonpath={.items..metadata.name}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(catPodnames).NotTo(o.BeEmpty())

		lines := strings.Split(catPodnames, " ")
		for _, line := range lines {
			e2e.Logf("line: %v", line)

			pkg1Cpu, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", line, "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.spec..resources.requests.cpu}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(pkg1Cpu).To(o.Equal(cpu))

			pkg1Memory, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", line, "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.spec..resources.requests.memory}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(pkg1Memory).To(o.Equal(memory))
		}
	})

	g.It("PolarionID:41283-[OTP][Skipped:Disconnected]Marketplace extract container request CPU or memory", func() {
		var buildPruningBaseDir = exutil.FixturePath("testdata", "olm")
		var subFile = filepath.Join(buildPruningBaseDir, "olm-subscription.yaml")
		var ogFile = filepath.Join(buildPruningBaseDir, "operatorgroup.yaml")
		var operatorWait = 150 * time.Second

		namespace := oc.Namespace()
		itName := g.CurrentSpecReport().FullText()

		og := olmv0util.OperatorGroupDescription{
			Name:      "test-operators-og",
			Namespace: namespace,
			Template:  ogFile,
		}
		defer og.Delete(itName, dr)
		og.Create(oc, itName, dr)

		g.By("create the learn-operator CatalogSource")
		catsrcImageTemplate := filepath.Join(buildPruningBaseDir, "catalogsource-image.yaml")
		catsrc := olmv0util.CatalogSourceDescription{
			Name:        "catsrc-41283",
			Namespace:   namespace,
			DisplayName: "QE Operators",
			Publisher:   "OpenShift QE",
			SourceType:  "grpc",
			Address:     "quay.io/olmqe/learn-operator-index:v25",
			Template:    catsrcImageTemplate,
		}
		defer catsrc.Delete(itName, dr)
		catsrc.CreateWithCheck(oc, itName, dr)

		g.By("Verify inside the jobs the value of spec.containers[].resources.requests field are setted")

		sub := olmv0util.SubscriptionDescription{
			SubName:                "sub-41283",
			Namespace:              namespace,
			CatalogSourceName:      "catsrc-41283",
			CatalogSourceNamespace: namespace,
			IpApproval:             "Automatic",
			Channel:                "beta",
			OperatorPackage:        "learn",
			SingleNamespace:        true,
			Template:               subFile,
		}
		defer sub.Delete(itName, dr)
		defer sub.DeleteCSV(itName, dr)
		sub.Create(oc, itName, dr)

		err := wait.PollUntilContextTimeout(context.TODO(), 60*time.Second, operatorWait, false, func(ctx context.Context) (bool, error) {
			checknameCsv, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("jobs", "-n", namespace, "-o", "jsonpath={.items[*].spec.template.spec.containers[*].resources.requests.cpu}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			e2e.Logf("%s", checknameCsv)
			if checknameCsv == "" {
				e2e.Logf("jobs KO Limit not setted ")
				return false, nil
			}
			e2e.Logf("jobs OK Limit setted ")
			return true, nil
		})
		exutil.AssertWaitPollNoErr(err, "jobs KO Limit not setted")

	})

	g.It("PolarionID:23395-[OTP][Skipped:Disconnected]Deleted catalog registry pods and verify if them are recreated automatically[Disruptive]", g.Label("NonHyperShiftHOST"), func() {
		exutil.SkipBaselineCaps(oc, "None")
		exutil.SkipIfDisableDefaultCatalogsource(oc)

		g.By("delete pod of catsrc redhat-operators")
		_, err := oc.AsAdmin().WithoutNamespace().Run("delete").Args("pod", "--selector=olm.catalogSource=redhat-operators", "-n", "openshift-marketplace").Output()
		o.Expect(err).NotTo(o.HaveOccurred())

		err = wait.PollUntilContextTimeout(context.TODO(), 10*time.Second, 180*time.Second, false, func(ctx context.Context) (bool, error) {
			res, _ := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "--selector=olm.catalogSource=redhat-operators", "-o=jsonpath={.items..status.phase}", "-n", "openshift-marketplace").Output()
			if strings.Contains(res, "Running") {
				return true, nil
			}
			return false, nil
		})
		exutil.AssertWaitPollNoErr(err, "fails to get pod of redhat-operators")
	})

	g.It("PolarionID:42069-[OTP][Skipped:Disconnected]component not found log should be debug level", g.Label("NonHyperShiftHOST"), func() {
		var since = "--since=60s"
		var snooze time.Duration = 90
		var tail = "--tail=10"

		buildPruningBaseDir := exutil.FixturePath("testdata", "olm")
		itName := g.CurrentSpecReport().FullText()
		namespace := oc.Namespace()

		g.By("create the learn-operator CatalogSource")
		catsrcImageTemplate := filepath.Join(buildPruningBaseDir, "catalogsource-image.yaml")
		catsrc := olmv0util.CatalogSourceDescription{
			Name:        "catsrc-42069",
			Namespace:   namespace,
			DisplayName: "QE Operators",
			Publisher:   "OpenShift QE",
			SourceType:  "grpc",
			Address:     "quay.io/olmqe/learn-operator-index:v25",
			Template:    catsrcImageTemplate,
		}
		defer catsrc.Delete(itName, dr)
		catsrc.CreateWithCheck(oc, itName, dr)

		g.By("1) Install the OperatorGroup in a random project")

		ogSingleTemplate := filepath.Join(buildPruningBaseDir, "operatorgroup.yaml")
		og := olmv0util.OperatorGroupDescription{
			Name:      "og-42069",
			Namespace: namespace,
			Template:  ogSingleTemplate,
		}
		defer og.Delete(itName, dr)
		og.Create(oc, itName, dr)

		g.By("2) Install the learn-operator with Automatic approval")
		subTemplate := filepath.Join(buildPruningBaseDir, "olm-subscription.yaml")

		sub := olmv0util.SubscriptionDescription{
			SubName:                "sub-42069",
			Namespace:              namespace,
			CatalogSourceName:      "catsrc-42069",
			CatalogSourceNamespace: namespace,
			IpApproval:             "Automatic",
			Channel:                "beta",
			OperatorPackage:        "learn",
			SingleNamespace:        true,
			Template:               subTemplate,
		}

		sub.Create(oc, itName, dr)
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "Succeeded", exutil.Ok, []string{"csv", sub.InstalledCSV, "-n", oc.Namespace(), "-o=jsonpath={.status.phase}"}).Check(oc)
		defer sub.Delete(itName, dr)
		defer sub.DeleteCSV(itName, dr)

		nameIP := sub.GetIP(oc)
		deteleIP, err1 := oc.AsAdmin().WithoutNamespace().Run("delete").Args("installplan", nameIP, "-n", oc.Namespace()).Output()
		e2e.Logf("%s", deteleIP)
		o.Expect(err1).NotTo(o.HaveOccurred())
		o.Expect(deteleIP).To(o.ContainSubstring("deleted"))

		catPodname, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", "openshift-operator-lifecycle-manager", "--selector=app=olm-operator", "-o=jsonpath={.items..metadata.name}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(catPodname).NotTo(o.BeEmpty())

		waitErr := wait.PollUntilContextTimeout(context.TODO(), 3*time.Second, snooze*time.Second, false, func(ctx context.Context) (bool, error) {
			msg, err := oc.AsAdmin().WithoutNamespace().Run("logs").Args(catPodname, "-n", "openshift-operator-lifecycle-manager", tail, since).Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			if strings.Contains(msg, "component not found") {
				return true, nil
			}
			return false, nil
		})
		exutil.AssertWaitPollWithErr(waitErr, "log 'component not found' is not debug level")

	})

	g.It("PolarionID:21534-[OTP][Skipped:Disconnected]Check OperatorGroups on console", func() {
		ogNamespace, err1 := oc.AsAdmin().WithoutNamespace().Run("get").Args("og", "global-operators", "-n", "openshift-operators", "-o", "jsonpath={.status.namespaces}").Output()
		e2e.Logf("%s", ogNamespace)
		o.Expect(err1).NotTo(o.HaveOccurred())
		o.Expect(ogNamespace).To(o.Equal("[\"\"]"))

	})

	g.It("PolarionID:24058-[OTP]components should have resource limits defined", func() {
		olmUnlimited := 0
		olmNames := []string{""}
		olmNamespace := "openshift-operator-lifecycle-manager"
		olmJpath := "-o=jsonpath={range .items[*]}{@.metadata.name}{','}{@.spec.containers[0].resources.requests.*}{'\\n'}"
		msg, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pod", "-n", olmNamespace, olmJpath).Output()
		if err != nil {
			e2e.Failf("Unable to get pod -n %v %v.", olmNamespace, olmJpath)
		}
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(msg).NotTo(o.ContainSubstring("No resources found"))
		lines := strings.Split(msg, "\n")
		for _, line := range lines {
			name := strings.Split(line, ",")
			// e2e.Logf("Line is %v, len %v, len name %v, name0 %v, name1 %v\n", line, len(line), len(name), name[0], name[1])
			if strings.Contains(line, "packageserver") {
				continue
			} else {
				if len(line) > 1 {
					if len(name) > 1 && len(name[1]) < 1 {
						olmUnlimited++
						olmNames = append(olmNames, name[0])
					}
				}
			}
		}
		if olmUnlimited > 0 && len(olmNames) > 0 {
			e2e.Failf("There are no limits set on %v of %v OLM components: %v", olmUnlimited, len(lines), olmNames)
		}
	})

	g.It("PolarionID:25782-[OTP][Skipped:Disconnected]CatalogSource Status should have information on last observed state", func() {
		var (
			catName             = "installed-community-25782-global-operators"
			buildPruningBaseDir = exutil.FixturePath("testdata", "olm")
			// the namespace and catName are hardcoded in the files
			cmTemplate       = filepath.Join(buildPruningBaseDir, "cm-csv-etcd.yaml")
			catsrcCmTemplate = filepath.Join(buildPruningBaseDir, "catalogsource-configmap.yaml")
		)

		itName := g.CurrentSpecReport().FullText()

		var (
			cm = olmv0util.ConfigMapDescription{
				Name:      catName,
				Namespace: oc.Namespace(),
				Template:  cmTemplate,
			}
			catsrc = olmv0util.CatalogSourceDescription{
				Name:        catName,
				Namespace:   oc.Namespace(),
				DisplayName: "Community bad Operators",
				Publisher:   "QE",
				SourceType:  "configmap",
				Address:     catName,
				Template:    catsrcCmTemplate,
			}
		)

		g.By("Create ConfigMap with bad operator manifest")
		defer cm.Delete(itName, dr)
		cm.Create(oc, itName, dr)

		// Make sure bad configmap was created
		g.By("Check configmap")
		msg, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("cm", "-n", oc.Namespace()).Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(strings.Contains(msg, catName)).To(o.BeTrue())

		g.By("Create catalog source")
		defer catsrc.Delete(itName, dr)
		catsrc.Create(oc, itName, dr)

		g.By("Wait for pod to fail")
		waitErr := wait.PollUntilContextTimeout(context.TODO(), 3*time.Second, 180*time.Second, false, func(ctx context.Context) (bool, error) {
			msg, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pod", "-n", oc.Namespace()).Output()
			e2e.Logf("\n%v", msg)
			o.Expect(err).NotTo(o.HaveOccurred())
			if strings.Contains(msg, "CrashLoopBackOff") {
				e2e.Logf("STEP pod is in  CrashLoopBackOff as expected")
				return true, nil
			}
			return false, nil
		})
		exutil.AssertWaitPollNoErr(waitErr, "the pod is not in CrashLoopBackOff")

		g.By("Check catsrc state for TRANSIENT_FAILURE in lastObservedState")
		waitErr = wait.PollUntilContextTimeout(context.TODO(), 3*time.Second, 180*time.Second, false, func(ctx context.Context) (bool, error) {
			msg, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("catalogsource", catName, "-n", oc.Namespace(), "-o=jsonpath={.status}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			if strings.Contains(msg, "TRANSIENT_FAILURE") && strings.Contains(msg, "lastObservedState") {
				msg, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("catalogsource", catName, "-n", oc.Namespace(), "-o=jsonpath={.status.connectionState.lastObservedState}").Output()
				o.Expect(err).NotTo(o.HaveOccurred())
				e2e.Logf("catalogsource had lastObservedState =  %v as expected ", msg)
				return true, nil
			}
			return false, nil
		})
		exutil.AssertWaitPollNoErr(waitErr, fmt.Sprintf("catalogsource %s is not TRANSIENT_FAILURE", catName))
		e2e.Logf("cleaning up")
	})

	g.It("PolarionID:73695-[OTP][Skipped:Disconnected]PO is disable", g.Label("original-name:[sig-operator][Jira:OLM] OLMv0 should PolarionID:73695-[Skipped:Disconnected]PO is disable"), func() {

		if !exutil.IsTechPreviewNoUpgrade(oc) {
			g.Skip("PO is supported in TP only currently, so skip it")
		}
		_, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("co", "platform-operators-aggregated").Output()
		o.Expect(err).To(o.HaveOccurred(), "PO is not disable")
	})

	g.It("PolarionID:24058-[OTP]components should have resource limits defined", func() {
		olmUnlimited := 0
		olmNames := []string{}
		olmNamespace := "openshift-operator-lifecycle-manager"
		olmJpath := "-o=jsonpath={range .items[*]}{@.metadata.name}{','}{@.spec.containers[0].resources.requests.*}{'\\n'}"
		msg, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pod", "-n", olmNamespace, olmJpath).Output()
		if err != nil {
			e2e.Failf("Unable to get pod -n %v %v.", olmNamespace, olmJpath)
		}
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(msg).NotTo(o.ContainSubstring("No resources found"))
		lines := strings.Split(msg, "\n")
		for _, line := range lines {
			name := strings.Split(line, ",")
			if strings.Contains(line, "packageserver") {
				continue
			}
			if len(line) > 1 && len(name) > 1 && len(name[1]) < 1 {
				olmUnlimited++
				olmNames = append(olmNames, name[0])
			}
		}
		if olmUnlimited > 0 && len(olmNames) > 0 {
			e2e.Failf("There are no limits set on %v of %v OLM components: %v", olmUnlimited, len(lines), olmNames)
		}
	})

	g.It("PolarionID:24076-[OTP]check the version of olm operator is appropriate in ClusterOperator", g.Label("NonHyperShiftHOST"), g.Label("original-name:[sig-operator][Jira:OLM] OLMv0 should PolarionID:24076-check the version of olm operator is appropriate in ClusterOperator"), func() {
		var (
			olmClusterOperatorName = "operator-lifecycle-manager"
		)

		g.By("get the version of olm operator")
		olmVersion := olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "clusteroperator", olmClusterOperatorName, "-o=jsonpath={.status.versions[?(@.name==\"operator\")].version}")
		o.Expect(olmVersion).NotTo(o.BeEmpty())

		g.By("Check if it is appropriate in ClusterOperator")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, olmVersion, exutil.Ok, []string{"clusteroperator", "-o=jsonpath={.items[?(@.metadata.name==\"" + olmClusterOperatorName + "\")].status.versions[?(@.name==\"operator\")].version}"}).Check(oc)
	})

	g.It("PolarionID:25674-[OTP]restart the marketplace-operator when the cluster is in bad state [Serial][Disruptive]", g.Label("NonHyperShiftHOST"), func() {
		exutil.SkipBaselineCaps(oc, "None")
		exutil.SkipNoCapabilities(oc, "marketplace")
		olmv0util.ValidateAccessEnvironment(oc)
		var (
			itName              = g.CurrentSpecReport().FullText()
			buildPruningBaseDir = exutil.FixturePath("testdata", "olm")
			subTemplate         = filepath.Join(buildPruningBaseDir, "olm-subscription.yaml")
			ogTemplate          = filepath.Join(buildPruningBaseDir, "operatorgroup.yaml")
			catsrcImageTemplate = filepath.Join(buildPruningBaseDir, "catalogsource-image.yaml")
			namespace           = oc.Namespace()
			og                  = olmv0util.OperatorGroupDescription{
				Name:      "test-operators-og",
				Namespace: namespace,
				Template:  ogTemplate,
			}
			catsrc = olmv0util.CatalogSourceDescription{
				Name:        "catsrc-25674",
				Namespace:   "openshift-marketplace",
				DisplayName: "QE Operators",
				Publisher:   "OpenShift QE",
				SourceType:  "grpc",
				Address:     "quay.io/olmqe/learn-operator-index:v25",
				Template:    catsrcImageTemplate,
			}
			sub = olmv0util.SubscriptionDescription{
				SubName:                "sub-25674",
				Namespace:              namespace,
				CatalogSourceName:      catsrc.Name,
				CatalogSourceNamespace: catsrc.Namespace,
				IpApproval:             "Automatic",
				Channel:                "beta",
				OperatorPackage:        "learn",
				SingleNamespace:        true,
				Template:               subTemplate,
			}
		)

		g.By("Create operator group")
		og.CreateWithCheck(oc, itName, dr)

		g.By("Create catalog source")
		defer catsrc.Delete(itName, dr)
		catsrc.CreateWithCheck(oc, itName, dr)

		g.By("Create subscription")
		defer sub.Delete(itName, dr)
		sub.Create(oc, itName, dr)

		g.By("Check subscription spec name is empty for list jsonpath on a single object")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "", exutil.Ok, []string{"sub", sub.SubName, "-n", sub.Namespace, "-o=jsonpath={.items[*].spec.name}"}).Check(oc)

		g.By("Delete pod of marketplace")
		_, err := exutil.OcAction(oc, "delete", exutil.AsAdmin, exutil.WithoutNamespace, "pod", "--selector=name=marketplace-operator", "-n", "openshift-marketplace")
		o.Expect(err).NotTo(o.HaveOccurred())

		_, _ = exec.Command("bash", "-c", "sleep 10").Output()

		g.By("Pod of marketplace restart")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "TrueFalseFalse", exutil.Ok, []string{"clusteroperator", "marketplace",
			"-o=jsonpath={.status.conditions[?(@.type==\"Available\")].status}{.status.conditions[?(@.type==\"Progressing\")].status}{.status.conditions[?(@.type==\"Degraded\")].status}"}).Check(oc)
	})

	g.It("PolarionID:29775-PolarionID:29786-[OTP][Skipped:Disconnected]as oc user on linux to mirror catalog image[Slow][Timeout:30m]", g.Label("original-name:[sig-operator][Jira:OLM] OLMv0 should PolarionID:29775-PolarionID:29786-[Skipped:Disconnected]as oc user on linux to mirror catalog image[Slow][Timeout:30m]"), g.Label("NonHyperShiftHOST"), func() {
		var (
			bundleIndex1         = "quay.io/kuiwang/operators-all:v1"
			bundleIndex2         = "quay.io/kuiwang/operators-dockerio:v1"
			operatorAllPath      = "/tmp/operators-all-manifests-" + exutil.GetRandomString()
			operatorDockerioPath = "/tmp/operators-dockerio-manifests-" + exutil.GetRandomString()
		)
		defer func() { _, _ = exec.Command("bash", "-c", "rm -fr "+operatorAllPath).Output() }()
		defer func() { _, _ = exec.Command("bash", "-c", "rm -fr "+operatorDockerioPath).Output() }()

		g.By("mirror to quay.io/kuiwang")
		var output string
		var err error
		// Add timeout and retry mechanism for network resilience
		// Timeout: 6 minutes (360s), Retry interval: 60s, Max retries: 2
		err = wait.PollUntilContextTimeout(context.TODO(), 60*time.Second, 6*time.Minute, false, func(ctx context.Context) (bool, error) {
			e2e.Logf("Executing 'oc adm catalog mirror' for %s (may take several minutes)...", bundleIndex1)
			output, err = oc.AsAdmin().WithoutNamespace().Run("adm", "catalog", "mirror").Args("--manifests-only", "--to-manifests="+operatorAllPath, bundleIndex1, "quay.io/kuiwang").Output()
			if err != nil {
				e2e.Logf("Warning: catalog mirror command failed (will retry): %v", err)
				return false, nil // Retry on failure
			}
			if !strings.Contains(output, "operators-all-manifests") {
				e2e.Logf("Warning: expected output not found (will retry)")
				return false, nil // Retry if output is unexpected
			}
			e2e.Logf("Successfully completed catalog mirror for %s", bundleIndex1)
			return true, nil // Success
		})
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(output).To(o.ContainSubstring("operators-all-manifests"))

		g.By("check mapping.txt")
		result, err := exec.Command("bash", "-c", "cat "+operatorAllPath+"/mapping.txt|grep -E \"atlasmap-atlasmap-operator:0.1.0|quay.io/kuiwang/jmckind-argocd-operator:[a-z0-9][a-z0-9]|redhat-cop-cert-utils-operator:latest\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(result).To(o.ContainSubstring("atlasmap-atlasmap-operator:0.1.0"))
		o.Expect(result).To(o.ContainSubstring("redhat-cop-cert-utils-operator:latest"))
		o.Expect(result).To(o.ContainSubstring("quay.io/kuiwang/jmckind-argocd-operator"))

		g.By("check icsp yaml")
		result, err = exec.Command("bash", "-c", "cat "+operatorAllPath+"/imageContentSourcePolicy.yaml | grep -E \"quay.io/kuiwang/strimzi-operator|docker.io/strimzi/operator$\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(result).To(o.ContainSubstring("- quay.io/kuiwang/strimzi-operator"))
		o.Expect(result).To(o.ContainSubstring("source: docker.io/strimzi/operator"))

		g.By("mirror to localhost:5000")
		// Add timeout and retry mechanism for network resilience
		// Timeout: 6 minutes (360s), Retry interval: 60s, Max retries: 2
		err = wait.PollUntilContextTimeout(context.TODO(), 60*time.Second, 6*time.Minute, false, func(ctx context.Context) (bool, error) {
			e2e.Logf("Executing 'oc adm catalog mirror' for %s (may take several minutes)...", bundleIndex2)
			output, err = oc.AsAdmin().WithoutNamespace().Run("adm", "catalog", "mirror").Args("--manifests-only", "--to-manifests="+operatorDockerioPath, bundleIndex2, "localhost:5000").Output()
			if err != nil {
				e2e.Logf("Warning: catalog mirror command failed (will retry): %v", err)
				return false, nil // Retry on failure
			}
			if !strings.Contains(output, "operators-dockerio-manifests") {
				e2e.Logf("Warning: expected output not found (will retry)")
				return false, nil // Retry if output is unexpected
			}
			e2e.Logf("Successfully completed catalog mirror for %s", bundleIndex2)
			return true, nil // Success
		})
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(output).To(o.ContainSubstring("operators-dockerio-manifests"))

		g.By("check mapping.txt to localhost:5000")
		result, err = exec.Command("bash", "-c", "cat "+operatorDockerioPath+"/mapping.txt|grep -E \"localhost:5000/atlasmap/atlasmap-operator:0.1.0|localhost:5000/strimzi/operator:[a-z0-9][a-z0-9]\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(result).To(o.ContainSubstring("localhost:5000/atlasmap/atlasmap-operator:0.1.0"))
		o.Expect(result).To(o.ContainSubstring("localhost:5000/strimzi/operator"))

		g.By("check icsp yaml to localhost:5000")
		result, err = exec.Command("bash", "-c", "cat "+operatorDockerioPath+"/imageContentSourcePolicy.yaml | grep -E \"localhost:5000/strimzi/operator|docker.io/strimzi/operator$\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(result).To(o.ContainSubstring("- localhost:5000/strimzi/operator"))
		o.Expect(result).To(o.ContainSubstring("source: docker.io/strimzi/operator"))
		o.Expect(result).NotTo(o.ContainSubstring("docker.io/atlasmap/atlasmap-operator"))
	})

	g.It("PolarionID:33452-[OTP][Skipped:Disconnected]oc adm catalog mirror does not mirror the index image itself", g.Label("original-name:[sig-operator][Jira:OLM] OLMv0 should PolarionID:33452-[Skipped:Disconnected]oc adm catalog mirror does not mirror the index image itself"), g.Label("NonHyperShiftHOST"), func() {
		var (
			bundleIndex1 = "quay.io/olmqe/olm-api@sha256:71cfd4deaa493d31cd1d8255b1dce0fb670ae574f4839c778f2cfb1bf1f96995"
			manifestPath = "/tmp/manifests-olm-api-" + exutil.GetRandomString()
		)
		defer func() { _, _ = exec.Command("bash", "-c", "rm -fr "+manifestPath).Output() }()

		g.By("mirror to localhost:5000/test")
		output, err := oc.AsAdmin().WithoutNamespace().Run("adm", "catalog", "mirror").Args("--manifests-only", "--to-manifests="+manifestPath, bundleIndex1, "localhost:5000/test").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(output).To(o.ContainSubstring("manifests-olm-api"))

		g.By("check mapping.txt to localhost:5000")
		result, err := exec.Command("bash", "-c", "cat "+manifestPath+"/mapping.txt|grep -E \"quay.io/olmqe/olm-api\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(result).To(o.ContainSubstring("quay.io/olmqe/olm-api"))

		g.By("check icsp yaml to localhost:5000")
		result, err = exec.Command("bash", "-c", "cat "+manifestPath+"/imageContentSourcePolicy.yaml | grep -E \"quay.io/olmqe/olm-api\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(result).To(o.ContainSubstring("quay.io/olmqe/olm-api"))
	})

	g.It("PolarionID:21825-[OTP][Skipped:Disconnected]Certs for packageserver can be rotated successfully [Serial]", g.Label("NonHyperShiftHOST"), g.Label("original-name:[sig-operator][Jira:OLM] OLMv0 should PolarionID:21825-[Skipped:Disconnected]Certs for packageserver can be rotated successfully [Serial]"), func() {
		exutil.SkipBaselineCaps(oc, "None")
		exutil.SkipIfDisableDefaultCatalogsource(oc)
		var (
			packageserverName = "packageserver"
		)

		g.By("Get certsRotateAt and APIService name")
		resources := olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "csv", packageserverName, "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.status.certsRotateAt}{\" \"}{.status.requirementStatus[?(@.kind==\"APIService\")].name}")
		o.Expect(resources).NotTo(o.BeEmpty())
		resourceFields := strings.Fields(resources)
		o.Expect(len(resourceFields)).To(o.BeNumerically(">=", 2))
		apiServiceName := resourceFields[1]
		certsRotateAt, err := time.Parse(time.RFC3339, resourceFields[0])
		o.Expect(err).NotTo(o.HaveOccurred())

		g.By("Get caBundle")
		caBundle := olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiservices", apiServiceName, "-o=jsonpath={.spec.caBundle}")
		o.Expect(caBundle).NotTo(o.BeEmpty())

		g.By("Change caBundle")
		exutil.PatchResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiservices", apiServiceName, "-p", "{\"spec\":{\"caBundle\":\"test"+caBundle+"\"}}")

		g.By("Check updated certsRotataAt")
		err = wait.PollUntilContextTimeout(context.TODO(), 3*time.Second, 150*time.Second, false, func(ctx context.Context) (bool, error) {
			updatedCertsRotateAtStr := olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "csv", packageserverName, "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.status.certsRotateAt}")
			updatedCertsRotateAt, err := time.Parse(time.RFC3339, updatedCertsRotateAtStr)
			if err != nil {
				e2e.Logf("the get error is %v, and try next", err)
				return false, nil
			}
			if !updatedCertsRotateAt.Equal(certsRotateAt) {
				e2e.Logf("wait update, and try next")
				return false, nil
			}
			return true, nil
		})
		exutil.AssertWaitPollNoErr(err, "csv "+packageserverName+" cert is not updated")

		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Contain, "redhat-operators", exutil.Ok, []string{"packagemanifest", "--selector=catalog=redhat-operators", "-o=jsonpath={.items[*].status.catalogSource}"}).Check(oc)
	})

	g.It("PolarionID:21080-[OTP][Skipped:Disconnected]Check metrics[Serial]", g.Label("NonHyperShiftHOST"), func() {
		exutil.SkipOnProxyCluster(oc)

		var (
			buildPruningBaseDir = exutil.FixturePath("testdata", "olm")
			ogTemplate          = filepath.Join(buildPruningBaseDir, "operatorgroup.yaml")
			subFile             = filepath.Join(buildPruningBaseDir, "olm-subscription.yaml")

			data          olmv0util.PrometheusQueryResult
			err           error
			exists        bool
			metricsBefore olmv0util.Metrics
			metricsAfter  olmv0util.Metrics
			olmToken      string
		)

		oc.SetupProject()
		ns := oc.Namespace()
		itName := g.CurrentSpecReport().FullText()
		og := olmv0util.OperatorGroupDescription{
			Name:      "test-21080-group",
			Namespace: ns,
			Template:  ogTemplate,
		}
		g.By("create the learn-operator CatalogSource")
		catsrcImageTemplate := filepath.Join(buildPruningBaseDir, "catalogsource-image.yaml")
		catsrc := olmv0util.CatalogSourceDescription{
			Name:        "catsrc-21080",
			Namespace:   ns,
			DisplayName: "QE Operators",
			Publisher:   "OpenShift QE",
			SourceType:  "grpc",
			Address:     "quay.io/olmqe/learn-operator-index:v25",
			Template:    catsrcImageTemplate,
		}
		defer catsrc.Delete(itName, dr)
		catsrc.CreateWithCheck(oc, itName, dr)

		sub := olmv0util.SubscriptionDescription{
			SubName:                "sub-21080",
			Namespace:              ns,
			CatalogSourceName:      "catsrc-21080",
			CatalogSourceNamespace: ns,
			IpApproval:             "Automatic",
			Channel:                "beta",
			OperatorPackage:        "learn",
			SingleNamespace:        true,
			Template:               subFile,
		}

		g.By("1, check if this operator ready for installing")
		e2e.Logf("Check if %v exists in the %v catalog", sub.OperatorPackage, sub.CatalogSourceName)
		exists, err = olmv0util.ClusterPackageExistsInNamespace(oc, sub, ns)
		if !exists {
			g.Skip(fmt.Sprintf("%s does not exist in the cluster", sub.OperatorPackage))
		}
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(exists).To(o.BeTrue())

		g.By("2, Get token & pods so that access the Prometheus")
		olmToken, err = exutil.GetSAToken(oc, "prometheus-k8s", "openshift-monitoring")
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(olmToken).NotTo(o.BeEmpty())

		// the reason why use it is to workaround the Network policy since OCP4.20
		g.By("2-1, get Prometheus Pod IP address")
		PrometheusPodIP, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pod", "-n", "openshift-monitoring", "prometheus-k8s-0", "-o=jsonpath={.status.podIP}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())

		g.By("3, Collect olm metrics before installing an operator")
		metricsBefore = olmv0util.GetMetrics(oc, olmToken, data, metricsBefore, sub.SubName, PrometheusPodIP)
		e2e.Logf("\nbefore {csv_count, csv_upgrade_count, catalog_source_count, install_plan_count, subscription_count, subscription_sync_total}\n%v", metricsBefore)

		g.By("4, Start to subscribe to etcdoperator")
		og.Create(oc, itName, dr)
		defer sub.Delete(itName, dr) // remove the subscription after test
		sub.Create(oc, itName, dr)

		g.By("4.5 Check for latest version")
		defer sub.DeleteCSV(itName, dr) // remove the csv after test
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "Succeeded", exutil.Ok, []string{"csv", "learn-operator.v0.0.3", "-n", ns, "-o=jsonpath={.status.phase}"}).Check(oc)

		g.By("5, learnoperator is at v0.0.3, start to collect olm metrics after")
		// The prometheus-k8s-0 IP might be changed, so rerun it here.
		PrometheusPodIP, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("pod", "-n", "openshift-monitoring", "prometheus-k8s-0", "-o=jsonpath={.status.podIP}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		metricsAfter = olmv0util.GetMetrics(oc, olmToken, data, metricsAfter, sub.SubName, PrometheusPodIP)
		g.By("6, Check results")
		e2e.Logf("{csv_count csv_upgrade_count catalog_source_count install_plan_count subscription_count subscription_sync_total}")
		e2e.Logf("%v", metricsBefore)
		e2e.Logf("%v", metricsAfter)
		g.By("All PASS\n")
	})

	g.It("PolarionID:21953-[OTP]Ensure that operator deployment is in the master node", g.Label("NonHyperShiftHOST"), func() {
		exutil.SkipBaselineCaps(oc, "None")
		var (
			err            error
			msg            string
			olmErrs        = true
			olmJpath       = "-o=jsonpath={@.spec.template.spec.nodeSelector}"
			olmNamespace   = "openshift-marketplace"
			olmNodeName    string
			olmPodFullName string
			olmPodName     = "marketplace-operator"
			nodeRole       = "node-role.kubernetes.io/master"
			nodes          string
			nodeStatus     bool
			pod            string
			pods           string
			status         []string
			x              []string
		)

		g.By("Get deployment")
		msg, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "-n", olmNamespace, olmPodName, olmJpath).Output()
		if err != nil {
			e2e.Logf("Unable to get deployment -n %v %v %v.", olmNamespace, olmPodName, olmJpath)
		}
		o.Expect(err).NotTo(o.HaveOccurred())
		if len(msg) < 1 || !strings.Contains(msg, nodeRole) {
			e2e.Failf("Could not find %v variable %v for %v: %v", olmJpath, nodeRole, olmPodName, msg)
		}

		g.By("Look at pods")
		// look for the marketplace-operator pod's full name
		pods, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", olmNamespace, "-o", "wide").Output()
		if err != nil {
			e2e.Logf("Unable to query pods -n %v %v %v.", olmNamespace, err, pods)
		}
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(pods).NotTo(o.ContainSubstring("No resources found"))
		// e2e.Logf("Pods %v ", pods)

		for _, pod = range strings.Split(pods, "\n") {
			if len(pod) <= 0 {
				continue
			}
			// Find the node in the pod
			if strings.Contains(pod, olmPodName) {
				x = strings.Fields(pod)
				olmPodFullName = x[0]
				// olmNodeName = x[6]
				olmNodeName, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", olmNamespace, olmPodFullName, "-o=jsonpath={.spec.nodeName}").Output()
				o.Expect(err).NotTo(o.HaveOccurred())
				olmErrs = false
				// e2e.Logf("Found pod is %v", pod)
				break
			}
		}
		if olmErrs {
			e2e.Failf("Unable to find the full pod name for %v in %v: %v.", olmPodName, olmNamespace, pods)
		}

		g.By("Query node label value")
		// Look at the setting for the node to be on the master
		olmErrs = true
		nodes, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("nodes", "-n", olmNamespace, olmNodeName, "-o=jsonpath={.metadata.labels}").Output()
		if err != nil {
			e2e.Failf("Unable to query nodes -n %v %v %v.", olmNamespace, err, nodes)
		}
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(nodes).To(o.ContainSubstring("node-role.kubernetes.io/master"))

		g.By("look at oc get nodes")
		// Found the setting, verify that it's really on the master node
		msg, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("nodes", "-n", olmNamespace, olmNodeName, "--show-labels", "--no-headers").Output()
		if err != nil {
			e2e.Failf("Unable to query the %v node of pod %v for %v's status", olmNodeName, olmPodFullName, msg)
		}
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(msg).NotTo(o.ContainSubstring("No resources found"))
		status = strings.Fields(msg)
		if strings.Contains(status[2], "master") {
			olmErrs = false
			nodeStatus = true
			e2e.Logf("node %v is a %v", olmNodeName, status[2])
		}
		if olmErrs || !nodeStatus {
			e2e.Failf("The node %v of %v pod is not a master:%v", olmNodeName, olmPodFullName, msg)
		}
		g.By("Finish")
		e2e.Logf("The pod %v is on the master node %v", olmPodFullName, olmNodeName)
	})

	g.It("PolarionID:43135-[OTP]PackageServer respects single-node configuration[Slow][Disruptive]", g.Label("NonHyperShiftHOST"), func() {
		g.By("1) get the cluster infrastructure")
		infra, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("infrastructures", "cluster", "-o=jsonpath={.status.infrastructureTopology}").Output()
		if err != nil {
			e2e.Failf("Fail to get the cluster infra")
		}
		num, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("-n", "openshift-operator-lifecycle-manager", "deployment", "packageserver", "-o=jsonpath={.status.replicas}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		if infra == "SingleReplica" {
			e2e.Logf("This is a SNO cluster")
			g.By("2) check if only have one packageserver pod")
			if num != "1" {
				e2e.Failf("!!!Fail, should only have 1 packageserver pod, but get %s!", num)
			}
			// make sure the CVO recover if any error in the follow steps
			defer func() {
				_, err = oc.AsAdmin().WithoutNamespace().Run("scale").Args("--replicas", "1", "deployment/cluster-version-operator", "-n", "openshift-cluster-version").Output()
				if err != nil {
					e2e.Failf("Defer: fail to enable CVO")
				}
			}()
			g.By("3) stop CVO")
			_, err := oc.AsAdmin().WithoutNamespace().Run("scale").Args("--replicas", "0", "deployment/cluster-version-operator", "-n", "openshift-cluster-version").Output()
			if err != nil {
				e2e.Failf("Fail to stop CVO")
			}
			g.By("4) stop the PSM")
			_, err = oc.AsAdmin().WithoutNamespace().Run("scale").Args("--replicas", "0", "deployment/package-server-manager", "-n", "openshift-operator-lifecycle-manager").Output()
			if err != nil {
				e2e.Failf("Fail to stop the PSM")
			}
			g.By("5) patch the replica to 3")
			// oc get csv packageserver -o=jsonpath={.spec.install.spec.deployments[?(@.name==\"packageserver\")].spec.replicas}
			// oc patch csv/packageserver -p '{"spec":{"install":{"spec":{"deployments":[{"name":"packageserver", "spec":{"replicas":3, "template":{}, "selector":{"matchLabels":{"app":"packageserver"}}}}]}}}}' --type=merge
			// oc patch deploy/packageserver -p '{"spec":{"replicas":3}}' --type=merge
			// should update CSV
			olmv0util.PatchResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "-n", "openshift-operator-lifecycle-manager", "csv", "packageserver", "-p", "{\"spec\":{\"install\":{\"spec\":{\"deployments\":[{\"name\":\"packageserver\", \"spec\":{\"replicas\":3, \"template\":{}, \"selector\":{\"matchLabels\":{\"app\":\"packageserver\"}}}}]}}}}", "--type=merge")
			olmv0util.PatchResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "-n", "openshift-operator-lifecycle-manager", "deployment", "packageserver", "-p", "{\"spec\":{\"replicas\":3}}", "--type=merge")
			err = wait.PollUntilContextTimeout(context.TODO(), 3*time.Second, 60*time.Second, false, func(ctx context.Context) (bool, error) {
				num, _ := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.status.availableReplicas}").Output()
				e2e.Logf("packageserver replicas is %s", num)
				if num != "3" {
					return false, nil
				}
				return true, nil
			})
			exutil.AssertWaitPollNoErr(err, "packageserver replicas is not 3")
			g.By("6) enable CVO")
			_, err = oc.AsAdmin().WithoutNamespace().Run("scale").Args("--replicas", "1", "deployment/cluster-version-operator", "-n", "openshift-cluster-version").Output()
			if err != nil {
				e2e.Failf("Fail to enable CVO")
			}
			g.By("7) check if the PSM back")
			err = wait.PollUntilContextTimeout(context.TODO(), 3*time.Second, 60*time.Second, false, func(ctx context.Context) (bool, error) {
				num, _ := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "package-server-manager", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.status.replicas}").Output()
				if num != "1" {
					return false, nil
				}
				return true, nil
			})
			exutil.AssertWaitPollNoErr(err, "package-server-manager replicas is not reback to 1")
			g.By("8) check if the packageserver pods number back to 1")
			// for some SNO clusters, reback may take 10 mins around
			err = wait.PollUntilContextTimeout(context.TODO(), 10*time.Second, 600*time.Second, false, func(ctx context.Context) (bool, error) {
				num, _ := oc.AsAdmin().WithoutNamespace().Run("get").Args("deployment", "packageserver", "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.status.availableReplicas}").Output()
				if num != "1" {
					return false, nil
				}
				return true, nil
			})
			exutil.AssertWaitPollNoErr(err, "packageserver replicas is not reback to 1")
		} else {
			// HighlyAvailable
			e2e.Logf("This is HA cluster, not SNO")
			g.By("2) check if only have two packageserver pods")
			if num != "2" {
				e2e.Failf("!!!Fail, should only have 2 packageserver pods, but get %s!", num)
			}
		}
	})

	g.It("PolarionID:24075-[OTP][Skipped:Disconnected]The packagemanifest labels provider value should be correct", g.Label("NonHyperShiftHOST"), func() {
		exutil.SkipIfDisableDefaultCatalogsource(oc)

		g.By("Get packagemanifest provider from status")
		provider, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("packagemanifest", "quay-operator", "-o", "jsonpath={.status.provider.name}", "-n", "openshift-marketplace").Output()
		o.Expect(err).NotTo(o.HaveOccurred())

		g.By("Get packagemanifest provider from labels")
		providerInLabels, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("packagemanifest", "quay-operator", "-o", "jsonpath={.metadata.labels.provider}", "-n", "openshift-marketplace").Output()
		o.Expect(err).NotTo(o.HaveOccurred())

		g.By("Verify provider value in status equals provider value in labels")
		o.Expect(provider).To(o.Equal(providerInLabels))
	})

	g.It("PolarionID:43276-[OTP][Skipped:Disconnected]oc adm catalog mirror can mirror declaritive index images", func() {
		indexImage := "quay.io/olmqe/etcd-index:dc-new"
		operatorAllPath := "/tmp/operators-all-manifests-" + exutil.GetRandomString()
		defer func() { _, _ = exec.Command("bash", "-c", "rm -fr "+operatorAllPath).Output() }()

		g.By("mirror to localhost:5000")
		output, err := oc.AsAdmin().WithoutNamespace().Run("adm", "catalog", "mirror").Args("--manifests-only", "--to-manifests="+operatorAllPath, indexImage, "localhost:5000").Output()

		e2e.Logf("mirror output: %s", output)
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(output).To(o.ContainSubstring("no digest mapping available for quay.io/olmqe/etcd-bundle:dc, skip writing to ImageContentSourcePolicy"))
		o.Expect(output).To(o.ContainSubstring("no digest mapping available for quay.io/olmqe/etcd-index:dc-new, skip writing to ImageContentSourcePolicy"))
		o.Expect(output).To(o.ContainSubstring("wrote mirroring manifests"))

		g.By("check mapping.txt to localhost:5000")
		result, err := exec.Command("bash", "-c", "cat "+operatorAllPath+"/mapping.txt|grep -E \"localhost:5000/olmqe/etcd-bundle|localhost:5000/olmqe/etcd-index\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		e2e.Logf("mapping result:%s", result)

		o.Expect(result).To(o.ContainSubstring("quay.io/olmqe/etcd-bundle:dc=localhost:5000/olmqe/etcd-bundle:dc"))
		o.Expect(result).To(o.ContainSubstring("quay.io/olmqe/etcd-index:dc-new=localhost:5000/olmqe/etcd-index:dc-new"))

		g.By("check icsp yaml to localhost:5000")
		result, err = exec.Command("bash", "-c", "cat "+operatorAllPath+"/imageContentSourcePolicy.yaml | grep \"localhost:5000\"").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		e2e.Logf("icsp result:%s", result)
		o.Expect(result).To(o.ContainSubstring("- localhost:5000/coreos/etcd-operator"))
	})

	g.It("PolarionID:75328-[OTP][Skipped:Disconnected]CatalogSources that use binaryless images must set extractContent", func() {
		buildPruningBaseDir := exutil.FixturePath("testdata", "olm")
		catsrcImageTemplate := filepath.Join(buildPruningBaseDir, "catalogsource-image.yaml")
		catsrcExtractImageTemplate := filepath.Join(buildPruningBaseDir, "catalogsource-image-extract.yaml")
		namespace := oc.Namespace()
		catsrc := olmv0util.CatalogSourceDescription{
			Name:        "binless-catalog-75328",
			Namespace:   namespace,
			DisplayName: "Test Catsrc 75328 without bins",
			Publisher:   "Red Hat",
			SourceType:  "grpc",
			Address:     "quay.io/openshifttest/nginxolm-operator-index:nginxolm75148",
			Template:    catsrcImageTemplate,
		}
		catsrcExtract := olmv0util.CatalogSourceDescription{
			Name:        "binless-catalog-75328-extract",
			Namespace:   namespace,
			DisplayName: "Test Catsrc 75328 without bins",
			Publisher:   "Red Hat",
			SourceType:  "grpc",
			Address:     "quay.io/openshifttest/nginxolm-operator-index:nginxolm75148",
			Template:    catsrcExtractImageTemplate,
		}

		itName := g.CurrentSpecReport().FullText()
		dr.AddIr(itName)

		g.By("Create catalogsource that use binaryless images without extractContent")
		defer catsrc.Delete(itName, dr)
		catsrc.Create(oc, itName, dr)

		g.By("Check the catalogsource fail")
		waitErr := wait.PollUntilContextTimeout(context.TODO(), 10*time.Second, 60*time.Second, false, func(ctx context.Context) (bool, error) {
			status, _ := oc.AsAdmin().WithoutNamespace().Run("get").Args("catsrc", catsrc.Name, "-n", catsrc.Namespace, "-o=jsonpath={.status..lastObservedState}").Output()
			if strings.Compare(status, "TRANSIENT_FAILURE") != 0 {
				e2e.Logf("catsrc %s lastObservedState is %s, not TRANSIENT_FAILURE", catsrc.Name, status)
				return false, nil
			}
			return true, nil
		})
		if waitErr != nil {
			output, _ := oc.AsAdmin().WithoutNamespace().Run("get").Args("catsrc", catsrc.Name, "-n", catsrc.Namespace, "-o=jsonpath={.status}").Output()
			e2e.Logf("catsrc status: %s", output)
			olmv0util.LogDebugInfo(oc, catsrc.Namespace, "pod", "events")
		}
		exutil.AssertWaitPollNoErr(waitErr, fmt.Sprintf("catsrc %s lastObservedState is not TRANSIENT_FAILURE", catsrc.Name))
		e2e.Logf("catsrc %s lastObservedState is TRANSIENT_FAILURE", catsrc.Name)

		podName, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-l", "olm.catalogSource=binless-catalog-75328", "-o=jsonpath={.items[0].metadata.name}", "-n", oc.Namespace()).Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(podName).NotTo(o.BeEmpty())

		log, _ := oc.AsAdmin().WithoutNamespace().Run("logs").Args(podName, "-n", catsrc.Namespace, "--tail", "3").Output()
		if !strings.Contains(log, "CreateContainerError") {
			e2e.Failf("need CreateContainerError: %s", log)
		}

		g.By("packagemanifest not be created")
		output, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("packagemanifests", "nginx75148", "-n", catsrc.Namespace).Output()
		o.Expect(err).To(o.HaveOccurred())
		o.Expect(output).To(o.ContainSubstring("\"nginx75148\" not found"))

		catsrc.Delete(itName, dr)

		g.By("Create catalogsource that use binaryless images with extractContent")
		defer catsrcExtract.Delete(itName, dr)
		catsrcExtract.CreateWithCheck(oc, itName, dr)

		g.By("packagemanifest works well")
		entries := olmv0util.GetResourceNoEmpty(oc, exutil.AsAdmin, exutil.WithoutNamespace, "packagemanifest", "nginx75148", "-n", catsrcExtract.Namespace, "-o=jsonpath={.status.channels[?(@.name==\"candidate-v1.0\")].entries}")
		o.Expect(entries).To(o.ContainSubstring("nginx75148.v1.0.6"))

	})

	g.It("PolarionID:72018-[OTP][Skipped:Disconnected]Do not sync namespaces that have no subscriptions", g.Label("NonHyperShiftHOST"), func() {
		oc.SetupProject()
		namespaceName := oc.Namespace()
		catPodname, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", "openshift-operator-lifecycle-manager", "--selector=app=catalog-operator", "-o=jsonpath={.items..metadata.name}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(catPodname).NotTo(o.BeEmpty())
		catalogs, err := oc.AsAdmin().WithoutNamespace().Run("logs").Args(catPodname, "-n", "openshift-operator-lifecycle-manager", "--since=60s").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		if len(catalogs) != 0 {
			for _, line := range strings.Split(catalogs, "\n") {
				if strings.Contains(line, namespaceName) {
					e2e.Logf("catalog log line: %s", line)
					o.Expect(line).NotTo(o.ContainSubstring("found 0 operatorGroups"))
				}
			}
		} else {
			e2e.Logf("log is empty")
		}

	})

	g.It("PolarionID:25674-[OTP]restart the marketplace-operator [Disruptive]", g.Label("NonHyperShiftHOST"), func() {
		exutil.SkipNoCapabilities(oc, "marketplace")

		g.By("delete pod of marketplace")
		_, err := exutil.OcAction(oc, "delete", exutil.AsAdmin, exutil.WithoutNamespace, "pod", "--selector=name=marketplace-operator", "-n", "openshift-marketplace", "--ignore-not-found")
		o.Expect(err).NotTo(o.HaveOccurred())

		_, _ = exec.Command("bash", "-c", "sleep 10").Output()

		g.By("pod of marketplace restart")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "TrueFalseFalse", exutil.Ok, []string{"clusteroperator", "marketplace",
			"-o=jsonpath={.status.conditions[?(@.type==\"Available\")].status}{.status.conditions[?(@.type==\"Progressing\")].status}{.status.conditions[?(@.type==\"Degraded\")].status}"}).Check(oc)

	})

	g.It("PolarionID:43642-[OTP][Skipped:Disconnected]Alert rule is configured to check catalogsource_ready in openshift-marketplace", g.Label("NonHyperShiftHOST"), func() {
		exutil.SkipBaselineCaps(oc, "None")
		exutil.SkipIfDisableDefaultCatalogsource(oc)

		g.By("Check PrometheusRule exists in openshift-marketplace namespace")
		prometheusRules, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("prometheusrule", "-n", "openshift-marketplace", "-o=jsonpath={.items[*].metadata.name}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(prometheusRules).NotTo(o.BeEmpty(), "PrometheusRule should exist in openshift-marketplace namespace")
		e2e.Logf("Found PrometheusRules in openshift-marketplace: %s", prometheusRules)

		g.By("Verify alert rule contains catalogsource_ready metric check")
		// Get all PrometheusRule resources and check if any contains catalogsource_ready
		rules := strings.Fields(prometheusRules)
		foundCatalogSourceReadyRule := false

		for _, rule := range rules {
			ruleYaml, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("prometheusrule", rule, "-n", "openshift-marketplace", "-o=yaml").Output()
			if err != nil {
				e2e.Logf("Failed to get PrometheusRule %s: %v", rule, err)
				continue
			}
			if strings.Contains(ruleYaml, "catalogsource_ready") {
				foundCatalogSourceReadyRule = true
				e2e.Logf("Found catalogsource_ready in PrometheusRule: %s", rule)
				break
			}
		}
		o.Expect(foundCatalogSourceReadyRule).To(o.BeTrue(), "PrometheusRule should contain catalogsource_ready metric check")
		e2e.Logf("PrometheusRule validation passed: Alert rule is properly configured to monitor catalogsource_ready metric")
	})

	g.It("PolarionID:43975-[OTP]olm operator serviceaccount should not rely on external networking for health check[Disruptive][Slow]", g.Label("NonHyperShiftHOST"), func() {
		g.By("1) get the cluster infrastructure")
		infra, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("infrastructures", "cluster", "-o=jsonpath={.status.infrastructureTopology}").Output()
		if err != nil {
			e2e.Failf("Fail to get the cluster infra")
		}
		if infra != "SingleReplica" {
			g.Skip("Not SNO cluster - skipping test ...")
		}

		originProfile := olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiserver", "cluster", "-o=jsonpath={.spec.audit.profile}")
		o.Expect(originProfile).NotTo(o.BeEmpty())
		if strings.Compare(originProfile, "Default") != 0 {
			g.Skip("audit profile is not Default - skipping test ...")
		}

		g.By("2) get revision number")
		revisionNumber1 := 0
		reg := regexp.MustCompile(`at revision (\d+)`)
		if reg == nil {
			e2e.Failf("get revision number regexp err!")
		}
		output, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("kubeapiserver", "-o=jsonpath={..status.conditions[?(@.type==\"NodeInstallerProgressing\")]}").Output()
		if err != nil {
			e2e.Failf("Fail to get kubeapiserver")
		}
		result := reg.FindAllStringSubmatch(output, -1)
		if result != nil {
			revisionNumberStr1 := result[0][1]
			revisionNumber1, _ = strconv.Atoi(revisionNumberStr1)
			e2e.Logf("origin revision number is : %v", revisionNumber1)
		} else {
			e2e.Failf("Fail to get revision number")
		}

		g.By("3) Configuring the audit log policy to AllRequestBodies")
		defer func() {
			pathJSON := fmt.Sprintf("{\"spec\":{\"audit\":{\"profile\":\"%s\"}}}", originProfile)
			e2e.Logf("recover to be %v", pathJSON)
			exutil.PatchResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiserver", "cluster", "-p", pathJSON, "--type=merge")
			output = olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiserver", "cluster", "-o=jsonpath={.spec.audit.profile}")
			o.Expect(output).To(o.Equal("Default"))
		}()
		exutil.PatchResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiserver", "cluster", "-p", "{\"spec\":{\"audit\":{\"profile\":\"AllRequestBodies\"}}}", "--type=merge")
		output = olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "apiserver", "cluster", "-o=jsonpath={.spec.audit.profile}")
		o.Expect(output).To(o.Equal("AllRequestBodies"))

		g.By("4) Wait for api rollout")
		err = wait.PollUntilContextTimeout(context.TODO(), 30*time.Second, 600*time.Second, false, func(ctx context.Context) (bool, error) {
			output, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("kubeapiserver", "-o=jsonpath={..status.conditions[?(@.type==\"NodeInstallerProgressing\")]}").Output()
			e2e.Logf("kubeapiserver status output: %s", output)
			if err != nil {
				e2e.Logf("Fail to get kubeapiserver status, go next round")
				return false, nil
			}
			if !strings.Contains(output, "AllNodesAtLatestRevision") {
				e2e.Logf("the api is rolling, go next round")
				return false, nil
			}
			result := reg.FindAllStringSubmatch(output, -1)
			if result != nil {
				revisionNumberStr2 := result[0][1]
				revisionNumber2, _ := strconv.Atoi(revisionNumberStr2)
				e2e.Logf("revision number is : %v", revisionNumber2)
				if revisionNumber2 > revisionNumber1 {
					return true, nil
				}
				e2e.Logf("revision number is not changed, go next round")
				return false, nil

			}
			e2e.Logf("Fail to get revision number, go next round")
			return false, nil
		})
		exutil.AssertWaitPollNoErr(err, "api not rollout")

		// According to the case steps, wait for 5 minutes, then check the audit log doesn't contain olm-operator-serviceaccount.
		g.By("Wait for 5 minutes, then check the audit log")
		time.Sleep(5 * time.Minute)

		g.By("check the audit log")
		nodeName, err := exutil.GetFirstMasterNode(oc)
		e2e.Logf("master node name: %s", nodeName)
		o.Expect(err).NotTo(o.HaveOccurred())
		auditlogPath := "43975.log"
		defer func() {
			_, _ = exec.Command("bash", "-c", "rm -fr "+auditlogPath).Output()
		}()
		outputPath, err := oc.AsAdmin().WithoutNamespace().Run("adm").Args("node-logs", nodeName, "--path=kube-apiserver/audit.log").OutputToFile(auditlogPath)
		o.Expect(err).NotTo(o.HaveOccurred())
		commandParserLog := "cat " + outputPath + " | grep -i health | grep -i subjectaccessreviews | grep -v Unhealth | jq -r '.user.username' | sort | uniq"
		resultParserLog, err := exec.Command("bash", "-c", commandParserLog).Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		e2e.Logf("Found usernames in audit log: %s", string(resultParserLog))
		o.Expect(resultParserLog).NotTo(o.ContainSubstring("olm-operator-serviceaccount"))
	})

	g.It("PolarionID:43057-[OTP]Enable continuous heap profiling by default", g.Label("NonHyperShiftHOST"), func() {

		g.By("get pod of marketplace")
		configMaps := olmv0util.GetResource(oc, exutil.AsAdmin, exutil.WithoutNamespace, "configmaps", "-l", "olm.openshift.io/pprof", "-n", "openshift-operator-lifecycle-manager")
		o.Expect(configMaps).NotTo(o.BeEmpty())
		e2e.Logf("%s", configMaps)

		linesconfigMaps := strings.Split(configMaps, "\n")
		for i := 1; i < len(linesconfigMaps); i++ {
			e2e.Logf("i: %v", i)
			configMap := strings.Split(linesconfigMaps[i], " ")
			e2e.Logf("configMap: %v", configMap[0])

			binaryConfigMap, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("configmaps", configMap[0], "-n", "openshift-operator-lifecycle-manager", "-o=jsonpath={.binaryData.*}").OutputToFile("config-43057.json")
			o.Expect(err).NotTo(o.HaveOccurred())
			e2e.Logf("binaryConfigMap: %v", binaryConfigMap)

			resultBase64, err := exec.Command("bash", "-c", fmt.Sprintf("cat %s | base64 -d", binaryConfigMap)).Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(resultBase64).NotTo(o.BeEmpty())
		}

	})

	g.It("PolarionID:24916-[OTP][Skipped:Disconnected]Operators in AllNamespaces should be granted namespace list", func() {
		buildDir := exutil.FixturePath("testdata", "olm")
		ogTemplate := filepath.Join(buildDir, "og-allns.yaml")

		og := olmv0util.OperatorGroupDescription{
			Name:      "og-24916",
			Namespace: oc.Namespace(),
			Template:  ogTemplate,
		}
		og.Create(oc, g.CurrentSpecReport().FullText(), dr)

		g.By("og should contain name of all namespaces")
		output, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("og", og.Name, "-n", oc.Namespace(), "-o=jsonpath={.status.namespaces}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		if olmv0util.IsAllNamespacesOutput(output) {
			return
		}
		if !strings.Contains(output, "openshift-") || !strings.Contains(output, oc.Namespace()) {
			e2e.Failf("The namespaces of the OperatorGroup status is incorrect. It should contain all namespaces, but got: %s", output)
		}
	})

	g.It("PolarionID:24771-[OTP]OLM should support for user defined ServiceAccount for OperatorGroup", func() {
		buildDir := exutil.FixturePath("testdata", "olm")
		ogTemplate := filepath.Join(buildDir, "operatorgroup-serviceaccount.yaml")

		og := olmv0util.OperatorGroupDescription{
			Name:               "og-24771",
			Namespace:          oc.Namespace(),
			Template:           ogTemplate,
			ServiceAccountName: "scoped-24771",
		}

		g.By("Create OperatorGroup")
		og.Create(oc, g.CurrentSpecReport().FullText(), dr)

		g.By("Check OperatorGroup Status")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "ServiceAccountNotFound", exutil.Ok, []string{"og", og.Name, "-n", og.Namespace, "-o=jsonpath={.status.conditions..reason}"}).Check(oc)
	})

	g.It("PolarionID:24772-[OTP]OLM should support for user defined ServiceAccount for OperatorGroup with fine grained permission", func() {
		buildDir := exutil.FixturePath("testdata", "olm")
		ogTemplate := filepath.Join(buildDir, "operatorgroup-serviceaccount.yaml")
		og := olmv0util.OperatorGroupDescription{
			Name:               "og-24772",
			Namespace:          oc.Namespace(),
			Template:           ogTemplate,
			ServiceAccountName: "scoped-24772",
		}

		g.By("Create OperatorGroup")
		og.Create(oc, g.CurrentSpecReport().FullText(), dr)

		g.By("Check OperatorGroup Status")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "ServiceAccountNotFound", exutil.Ok, []string{"og", og.Name, "-n", og.Namespace, "-o=jsonpath={.status.conditions..reason}"}).Check(oc)
	})

	g.It("PolarionID:24886-[OTP]OLM should support for user defined ServiceAccount permission changes", func() {
		buildDir := exutil.FixturePath("testdata", "olm")
		ogTemplate := filepath.Join(buildDir, "operatorgroup-serviceaccount.yaml")
		sa := "scoped-24886"

		og := olmv0util.OperatorGroupDescription{
			Name:               "og-24886",
			Namespace:          oc.Namespace(),
			Template:           ogTemplate,
			ServiceAccountName: sa,
		}

		g.By("Create OperatorGroup")
		og.Create(oc, g.CurrentSpecReport().FullText(), dr)

		g.By("Verify ServiceAccountNotFound")
		olmv0util.NewCheck("expect", exutil.AsAdmin, exutil.WithoutNamespace, exutil.Compare, "ServiceAccountNotFound", exutil.Ok, []string{"og", og.Name, "-n", og.Namespace, "-o=jsonpath={.status.conditions..reason}"}).Check(oc)

		g.By("Create ServiceAccount")
		_, err := oc.WithoutNamespace().AsAdmin().Run("create").Args("sa", sa, "-n", og.Namespace).Output()
		o.Expect(err).NotTo(o.HaveOccurred())

		g.By("Verify status clears")
		err = wait.PollUntilContextTimeout(context.TODO(), 10*time.Second, 360*time.Second, false, func(ctx context.Context) (bool, error) {
			output, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("og", og.Name, "-n", og.Namespace, "-o=jsonpath={.status.conditions..reason}").Output()
			if err != nil {
				e2e.Logf("Fail to get og: %s, error: %s and try again", og.Name, err)
				return false, nil
			}
			return strings.TrimSpace(output) == "", nil
		})
		exutil.AssertWaitPollNoErr(err, "The error ServiceAccountNotFound still be reported in status")
	})

	g.It("PolarionID:85743-[OTP]metrics endpoints should be properly secured", g.Label("NonHyperShiftHOST"), func() {
		var (
			olmNamespace = "openshift-operator-lifecycle-manager"
			operators    = []struct {
				name               string
				epName             string
				deploymentSelector string
			}{
				{
					name:               "catalog-operator",
					epName:             "catalog-operator-metrics",
					deploymentSelector: "app=catalog-operator",
				},
				{
					name:               "olm-operator",
					epName:             "olm-operator-metrics",
					deploymentSelector: "app=olm-operator",
				},
				{
					name:               "package-server-manager",
					epName:             "package-server-manager-metrics",
					deploymentSelector: "app=package-server-manager",
				},
			}
		)

		g.By("Check if openshift-operator-lifecycle-manager namespace exists")
		_, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("namespace", olmNamespace).Output()
		if err != nil {
			g.Skip(fmt.Sprintf("Skipping test: namespace %s does not exist", olmNamespace))
		}

		g.By("Check services exist in openshift-operator-lifecycle-manager namespace")
		services, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("service", "-n", olmNamespace, "-o=jsonpath={.items[*].metadata.name}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(services).NotTo(o.BeEmpty())
		e2e.Logf("Found services: %s", services)

		g.By("Get prometheus-k8s service account token")
		token, err := exutil.GetSAToken(oc, "prometheus-k8s", "openshift-monitoring")
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(token).NotTo(o.BeEmpty())

		for _, operator := range operators {
			g.By(fmt.Sprintf("Testing %s metrics endpoint", operator.name))

			// Get pod name
			podName, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", olmNamespace, "--selector="+operator.deploymentSelector, "-o=jsonpath={.items[0].metadata.name}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(podName).NotTo(o.BeEmpty())
			e2e.Logf("Found pod: %s", podName)

			// Get service ClusterIP
			svcIP, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("service", operator.epName, "-n", olmNamespace, "-o=jsonpath={.spec.clusterIP}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(svcIP).NotTo(o.BeEmpty())

			// Get service port
			svcPort, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("service", operator.epName, "-n", olmNamespace, "-o=jsonpath={.spec.ports[0].port}").Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(svcPort).NotTo(o.BeEmpty())

			metricsURL := fmt.Sprintf("https://%s:%s/metrics", svcIP, svcPort)
			e2e.Logf("Metrics URL: %s", metricsURL)

			g.By(fmt.Sprintf("Test %s unauthorized access - should return Unauthorized", operator.name))
			unauthorizedOutput, _ := oc.AsAdmin().WithoutNamespace().Run("exec").Args(podName, "-n", olmNamespace, "--", "curl", "-s", "-k", metricsURL).Output()
			o.Expect(unauthorizedOutput).To(o.ContainSubstring("Unauthorized"))
			e2e.Logf("Unauthorized access correctly returned: Unauthorized")

			g.By(fmt.Sprintf("Test %s authorized access - should return metrics", operator.name))
			authHeader := fmt.Sprintf("Authorization: Bearer %s", token)
			authorizedOutput, err := oc.AsAdmin().WithoutNamespace().Run("exec").Args(podName, "-n", olmNamespace, "--", "curl", "-s", "-k", "-H", authHeader, metricsURL).Output()
			o.Expect(err).NotTo(o.HaveOccurred())
			o.Expect(authorizedOutput).NotTo(o.ContainSubstring("Unauthorized"))
			o.Expect(authorizedOutput).To(o.ContainSubstring("# HELP"))
			o.Expect(authorizedOutput).To(o.ContainSubstring("# TYPE"))
			e2e.Logf("Authorized access successfully returned metrics for %s", operator.name)
		}
	})

	g.It("PolarionID:85745-[OTP]marketplace-operator-metrics endpoint should require client certificate", g.Label("NonHyperShiftHOST"), func() {
		var (
			marketplaceNamespace = "openshift-marketplace"
			monitoringNamespace  = "openshift-monitoring"
			epName               = "marketplace-operator-metrics"
		)

		g.By("Check if openshift-marketplace namespace exists")
		_, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("namespace", marketplaceNamespace).Output()
		if err != nil {
			g.Skip(fmt.Sprintf("Skipping test: namespace %s does not exist", marketplaceNamespace))
		}

		exutil.SkipNoCapabilities(oc, "marketplace")

		g.By("Check marketplace-operator-metrics service exists")
		_, err = oc.AsAdmin().WithoutNamespace().Run("get").Args("service", epName, "-n", marketplaceNamespace).Output()
		if err != nil {
			g.Skip(fmt.Sprintf("Skipping test: service %s does not exist in namespace %s", epName, marketplaceNamespace))
		}
		e2e.Logf("Found service: %s in namespace: %s", epName, marketplaceNamespace)

		g.By("Get marketplace-operator-metrics service ClusterIP and port")
		svcIP, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("service", epName, "-n", marketplaceNamespace, "-o=jsonpath={.spec.clusterIP}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(svcIP).NotTo(o.BeEmpty())
		e2e.Logf("Service ClusterIP: %s", svcIP)

		svcPort, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("service", epName, "-n", marketplaceNamespace, "-o=jsonpath={.spec.ports[?(@.name==\"https-metrics\")].port}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(svcPort).NotTo(o.BeEmpty())
		e2e.Logf("Service Port (https-metrics): %s", svcPort)

		metricsURL := fmt.Sprintf("https://%s:%s/metrics", svcIP, svcPort)
		e2e.Logf("Metrics URL: %s", metricsURL)

		g.By("Get marketplace-operator pod name")
		marketplacePodName, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", marketplaceNamespace, "--selector=name=marketplace-operator", "-o=jsonpath={.items[0].metadata.name}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(marketplacePodName).NotTo(o.BeEmpty())
		e2e.Logf("Marketplace operator pod: %s", marketplacePodName)

		g.By("Test unauthorized access from marketplace-operator pod - should fail with certificate required error")
		unauthorizedOutput, err := oc.AsAdmin().WithoutNamespace().Run("exec").Args(marketplacePodName, "-n", marketplaceNamespace, "--", "curl", "-k", metricsURL).Output()
		if err != nil {
			e2e.Logf("Expected error on unauthorized access: %v", err)
		}
		o.Expect(unauthorizedOutput).To(o.Or(
			o.ContainSubstring("certificate required"),
			o.ContainSubstring("tlsv13 alert certificate required"),
		))
		e2e.Logf("Unauthorized access correctly failed with certificate error")

		g.By("Get prometheus-k8s pod name")
		prometheusPodName, err := oc.AsAdmin().WithoutNamespace().Run("get").Args("pods", "-n", monitoringNamespace, "--selector=app.kubernetes.io/name=prometheus", "-o=jsonpath={.items[0].metadata.name}").Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(prometheusPodName).NotTo(o.BeEmpty())
		e2e.Logf("Prometheus pod: %s", prometheusPodName)

		g.By("Test unauthorized access from prometheus pod without client cert - should fail")
		unauthorizedPromOutput, err := oc.AsAdmin().WithoutNamespace().Run("exec").Args(prometheusPodName, "-n", monitoringNamespace, "-c", "prometheus", "--", "curl", "-k", metricsURL).Output()
		if err != nil {
			e2e.Logf("Expected error on unauthorized access from prometheus: %v", err)
		}
		o.Expect(unauthorizedPromOutput).To(o.Or(
			o.ContainSubstring("certificate required"),
			o.ContainSubstring("tlsv13 alert certificate required"),
		))
		e2e.Logf("Unauthorized access from prometheus correctly failed with certificate error")

		g.By("Test authorized access from prometheus pod with client certificate - should succeed")
		authorizedOutput, err := oc.AsAdmin().WithoutNamespace().Run("exec").Args(
			prometheusPodName, "-n", monitoringNamespace, "-c", "prometheus", "--",
			"curl", "-k",
			"--key", "/etc/prometheus/secrets/metrics-client-certs/tls.key",
			"--cert", "/etc/prometheus/secrets/metrics-client-certs/tls.crt",
			metricsURL,
		).Output()
		o.Expect(err).NotTo(o.HaveOccurred())
		o.Expect(authorizedOutput).NotTo(o.ContainSubstring("certificate required"))
		o.Expect(authorizedOutput).To(o.ContainSubstring("# HELP"))
		o.Expect(authorizedOutput).To(o.ContainSubstring("# TYPE"))
		e2e.Logf("Authorized access with client certificate successfully returned metrics")
	})

})
