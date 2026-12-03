package controllers

import (
	"context"
	"testing"

	semver "github.com/blang/semver/v4"
	configv1 "github.com/openshift/api/config/v1"
	"github.com/openshift/operator-framework-olm/openshift/pkg/manifests"
	"github.com/operator-framework/api/pkg/lib/version"
	olmv1alpha1 "github.com/operator-framework/api/pkg/operators/v1alpha1"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/pointer"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

func TestReconcileAppliesTLSCurvePreferences(t *testing.T) {
	command := reconcilePackageServerCommandForTLSGroups(t, []configv1.TLSGroup{configv1.TLSGroupSecP384r1, configv1.TLSGroupSecP256r1})
	for i, arg := range command {
		if arg == "--tls-curve-preferences" {
			require.Less(t, i+1, len(command))
			require.Equal(t, "24,23", command[i+1])
			return
		}
	}
	t.Fatal("package-server command is missing --tls-curve-preferences")
}

func TestReconcileOmitsEmptyTLSCurvePreferences(t *testing.T) {
	command := reconcilePackageServerCommandForTLSGroups(t, nil)
	require.NotContains(t, command, "--tls-curve-preferences")
}

func reconcilePackageServerCommandForTLSGroups(t *testing.T, groups []configv1.TLSGroup) []string {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, configv1.AddToScheme(scheme))
	require.NoError(t, olmv1alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, rbacv1.AddToScheme(scheme))

	client := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		&corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Name: "olm-operator-serviceaccount", Namespace: namespace}},
		&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "system:controller:operator-lifecycle-manager"}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "olm-operator-binding-openshift-operator-lifecycle-manager"}},
		&configv1.Infrastructure{ObjectMeta: metav1.ObjectMeta{Name: infrastructureName}},
		&configv1.APIServer{
			ObjectMeta: metav1.ObjectMeta{Name: "cluster"},
			Spec: configv1.APIServerSpec{TLSSecurityProfile: &configv1.TLSSecurityProfile{
				Type: configv1.TLSProfileCustomType,
				Custom: &configv1.CustomTLSProfile{TLSProfileSpec: configv1.TLSProfileSpec{
					Ciphers:       []string{"ECDHE-RSA-AES128-GCM-SHA256"},
					MinTLSVersion: configv1.VersionTLS12,
					Groups:        groups,
				}},
			}},
		},
	).Build()
	reconciler := &PackageServerCSVReconciler{Client: client, Log: logger, Name: name, Namespace: namespace, Image: image}

	_, err := reconciler.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Name: name, Namespace: namespace}})
	require.NoError(t, err)

	csv := &olmv1alpha1.ClusterServiceVersion{}
	require.NoError(t, client.Get(context.Background(), types.NamespacedName{Name: name, Namespace: namespace}, csv))
	return csv.Spec.InstallStrategy.StrategySpec.DeploymentSpecs[0].Spec.Template.Spec.Containers[0].Command
}

var (
	logger    = zap.New()
	name      = "packageserver"
	namespace = "openshift-operator-lifecycle-manager"
	image     = getImageFromManifest()
	interval  = "5m"
)

func TestHighlyAvailableFromInstructure(t *testing.T) {
	const (
		singleReplicaHA  = false
		defaultReplicaHA = true
	)
	tt := []struct {
		name  string
		want  bool
		infra *configv1.Infrastructure
	}{
		{
			name: "SingleReplicaTopologyMode/non-HA",
			want: singleReplicaHA,
			infra: &configv1.Infrastructure{
				Status: configv1.InfrastructureStatus{
					ControlPlaneTopology: configv1.SingleReplicaTopologyMode,
				},
			},
		},
		{
			name: "HighlyAvailableTopologyMode/HA",
			want: defaultReplicaHA,
			infra: &configv1.Infrastructure{
				Status: configv1.InfrastructureStatus{
					ControlPlaneTopology: configv1.HighlyAvailableTopologyMode,
				},
			},
		},
		{
			name: "EmptyTopologyMode/HA",
			want: defaultReplicaHA,
			infra: &configv1.Infrastructure{
				Status: configv1.InfrastructureStatus{
					ControlPlaneTopology: "",
				},
			},
		},
	}

	for _, tc := range tt {
		got := getTopologyModeFromInfra(tc.infra)
		require.EqualValues(t, tc.want, got)
	}
}

func intOrStr(val int) *intstr.IntOrString {
	tmp := intstr.FromInt(val)
	return &tmp
}

type testCSVOption func(*olmv1alpha1.ClusterServiceVersion)

func withVersion(v semver.Version) func(*olmv1alpha1.ClusterServiceVersion) {
	return func(csv *olmv1alpha1.ClusterServiceVersion) {
		csv.Spec.Version = version.OperatorVersion{v}
	}
}

func withDescription(description string) func(*olmv1alpha1.ClusterServiceVersion) {
	return func(csv *olmv1alpha1.ClusterServiceVersion) {
		csv.Spec.Description = description
	}
}

func withAffinity(affinity *corev1.Affinity) func(*olmv1alpha1.ClusterServiceVersion) {
	return func(csv *olmv1alpha1.ClusterServiceVersion) {
		csv.Spec.InstallStrategy.StrategySpec.DeploymentSpecs[0].Spec.Template.Spec.Affinity = affinity
	}
}

func withoutSeccompProfile() testCSVOption {
	return func(csv *olmv1alpha1.ClusterServiceVersion) {
		podSpec := &csv.Spec.InstallStrategy.StrategySpec.DeploymentSpecs[0].Spec.Template.Spec
		if podSpec.SecurityContext != nil {
			podSpec.SecurityContext.SeccompProfile = nil
		}
	}
}

func withNilPodSecurityContext() testCSVOption {
	return func(csv *olmv1alpha1.ClusterServiceVersion) {
		csv.Spec.InstallStrategy.StrategySpec.DeploymentSpecs[0].Spec.Template.Spec.SecurityContext = nil
	}
}
func withRollingUpdateStrategy(strategy *appsv1.RollingUpdateDeployment) func(*olmv1alpha1.ClusterServiceVersion) {
	return func(csv *olmv1alpha1.ClusterServiceVersion) {
		csv.Spec.InstallStrategy.StrategySpec.DeploymentSpecs[0].Spec.Strategy.RollingUpdate = strategy
	}
}

func withReplicas(replicas *int32) func(*olmv1alpha1.ClusterServiceVersion) {
	return func(csv *olmv1alpha1.ClusterServiceVersion) {
		csv.Spec.InstallStrategy.StrategySpec.DeploymentSpecs[0].Spec.Replicas = replicas
	}
}

func newTestCSV(
	options ...testCSVOption,
) *olmv1alpha1.ClusterServiceVersion {
	csv, err := manifests.NewPackageServerCSV(
		manifests.WithName(name),
		manifests.WithNamespace(namespace),
		manifests.WithRunFlags([]string{"--interval", interval}),
	)
	if err != nil {
		return nil
	}

	for _, o := range options {
		o(csv)
	}

	return csv
}

func newPodAffinity(antiAffinity *corev1.PodAntiAffinity) *corev1.Affinity {
	return &corev1.Affinity{
		PodAntiAffinity: antiAffinity,
	}
}

func getImageFromManifest() string {
	csv, err := manifests.NewPackageServerCSV(
		manifests.WithName(name),
		manifests.WithNamespace(namespace),
		manifests.WithRunFlags([]string{"--interval", interval}),
	)
	if err != nil {
		return ""
	}
	return csv.Spec.InstallStrategy.StrategySpec.DeploymentSpecs[0].Spec.Template.Spec.Containers[0].Image
}

func TestEnsureCSV(t *testing.T) {
	defaultAffinity := newPodAffinity(&corev1.PodAntiAffinity{
		RequiredDuringSchedulingIgnoredDuringExecution: []corev1.PodAffinityTerm{
			{
				TopologyKey: "kubernetes.io/hostname",
				LabelSelector: &metav1.LabelSelector{
					MatchLabels: map[string]string{
						"app": "packageserver",
					},
				},
			},
		},
	})
	defaultRollout := &appsv1.RollingUpdateDeployment{
		MaxUnavailable: intOrStr(defaultRolloutCount),
		MaxSurge:       intOrStr(defaultRolloutCount),
	}
	emptyRollout := &appsv1.RollingUpdateDeployment{}

	defaultReplicas := pointer.Int32(defaultReplicaCount)
	singleReplicas := pointer.Int32(singleReplicaCount)
	image := getImageFromManifest()

	type wanted struct {
		expectedBool bool
		expectedErr  error
	}

	tt := []struct {
		name            string
		inputCSV        *olmv1alpha1.ClusterServiceVersion
		expectedCSV     *olmv1alpha1.ClusterServiceVersion
		highlyAvailable bool
		want            wanted
	}{
		{
			name:            "Modified/HighlyAvailable/CorrectReplicasIncorrectRolling",
			want:            wanted{true, nil},
			highlyAvailable: true,
			inputCSV:        newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(defaultAffinity)),
			expectedCSV:     newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
		},
		{
			name:            "Modified/HighlyAvailable/IncorrectReplicasCorrectRolling",
			want:            wanted{true, nil},
			highlyAvailable: true,
			inputCSV:        newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
			expectedCSV:     newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
		},
		{
			name:            "Modified/HighlyAvailable/IncorrectPodAntiAffinity",
			want:            wanted{true, nil},
			highlyAvailable: true,
			inputCSV: newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(newPodAffinity(&corev1.PodAntiAffinity{
				PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{
					{
						Weight: 1,
					},
				},
			}))),
			expectedCSV: newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
		},
		{
			name:            "NotModified/HighlyAvailable",
			want:            wanted{false, nil},
			highlyAvailable: true,
			inputCSV:        newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
			expectedCSV:     newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
		},

		{
			name:            "Modified/SingleReplica/CorrectReplicasIncorrectRolling",
			want:            wanted{true, nil},
			highlyAvailable: false,
			inputCSV:        newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(&corev1.Affinity{})),
			expectedCSV:     newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
		},
		{
			name:            "Modified/SingleReplica/IncorrectReplicasCorrectRolling",
			want:            wanted{true, nil},
			highlyAvailable: false,
			inputCSV:        newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
			expectedCSV:     newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
		},
		{
			name:            "Modified/SingleReplica/IncorrectPodAntiAffinity",
			want:            wanted{true, nil},
			highlyAvailable: false,
			inputCSV:        newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(defaultAffinity)),
			expectedCSV:     newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
		},
		{
			name:            "Modified/SingleReplica/IncorrectVersion",
			want:            wanted{true, nil},
			highlyAvailable: false,
			inputCSV:        newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{}), withVersion(semver.Version{Major: 0, Minor: 0, Patch: 0})),
			expectedCSV:     newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
		},
		{
			name:            "Modified/SingleReplica/IncorrectDescription",
			want:            wanted{true, nil},
			highlyAvailable: false,
			inputCSV:        newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{}), withDescription("foo")),
			expectedCSV:     newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
		},
		{
			name:            "NotModified/SingleReplica",
			want:            wanted{false, nil},
			highlyAvailable: false,
			inputCSV:        newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
			expectedCSV:     newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
		},
		{
			name:            "Modified/HighlyAvailable/MissingSeccompProfile",
			want:            wanted{true, nil},
			highlyAvailable: true,
			inputCSV:        newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity), withoutSeccompProfile()),
			expectedCSV:     newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
		},
		{
			name:            "Modified/SingleReplica/MissingSeccompProfile",
			want:            wanted{true, nil},
			highlyAvailable: false,
			inputCSV:        newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{}), withoutSeccompProfile()),
			expectedCSV:     newTestCSV(withReplicas(singleReplicas), withRollingUpdateStrategy(emptyRollout), withAffinity(&corev1.Affinity{})),
		},
		{
			name:            "Modified/HighlyAvailable/NilPodSecurityContext",
			want:            wanted{true, nil},
			highlyAvailable: true,
			inputCSV:        newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity), withNilPodSecurityContext()),
			expectedCSV:     newTestCSV(withReplicas(defaultReplicas), withRollingUpdateStrategy(defaultRollout), withAffinity(defaultAffinity)),
		},
	}

	for _, tc := range tt {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			gotBool, gotErr := ensureCSV(logger, image, []string{"--interval", interval}, tc.inputCSV, tc.highlyAvailable)
			require.EqualValues(t, tc.want.expectedBool, gotBool)
			require.EqualValues(t, tc.want.expectedErr, gotErr)
			require.EqualValues(t, tc.inputCSV.Spec, tc.expectedCSV.Spec)
		})
	}
}

func TestReplicaChanges(t *testing.T) {
	tt := []struct {
		name             string
		ha               bool
		expectedReplicas int32
	}{
		{
			name:             "HighlyAvailable/DefaultReplicas",
			ha:               true,
			expectedReplicas: defaultReplicaCount,
		},
		{
			name:             "NonHighlyAvailable/SingleReplica",
			ha:               false,
			expectedReplicas: singleReplicaCount,
		},
	}

	for _, tc := range tt {
		val := getReplicas(tc.ha)
		require.EqualValues(t, tc.expectedReplicas, val)
	}
}

func TestRolloutStrategy(t *testing.T) {
	tt := []struct {
		name            string
		ha              bool
		expectedRollout *appsv1.RollingUpdateDeployment
	}{
		{
			name: "HighlyAvailable/DefaultRollingUpdate",
			ha:   true,
			expectedRollout: &appsv1.RollingUpdateDeployment{
				MaxUnavailable: intOrStr(1),
				MaxSurge:       intOrStr(1),
			},
		},
		{
			name:            "NonHighlyAvailable/EmptyRollingUpdate",
			ha:              false,
			expectedRollout: &appsv1.RollingUpdateDeployment{},
		},
	}

	for _, tc := range tt {
		actual := getRolloutStrategy(tc.ha)
		require.EqualValues(t, actual, tc.expectedRollout)
	}
}
