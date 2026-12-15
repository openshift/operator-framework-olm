package overrides

import (
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/operator-framework/api/pkg/operators/v1alpha1"
	listersv1alpha1 "github.com/operator-framework/operator-lifecycle-manager/pkg/api/client/listers/operators/v1alpha1"
	"github.com/operator-framework/operator-lifecycle-manager/pkg/lib/operatorlister"
)

func TestGetConfigOverrides(t *testing.T) {
	const namespace = "openshift-gitops"
	const oldCSV = "gitops.v1.20"
	const newCSV = "gitops.v1.21"

	primaryConfig := subscriptionConfig("from-primary")
	replacesConfig := subscriptionConfig("from-replaces")

	for _, tc := range []struct {
		name         string
		owner        string
		subs         []*v1alpha1.Subscription
		csvs         []*v1alpha1.ClusterServiceVersion
		wantEnv      string
		wantWarnings []string
	}{
		{
			name:  "installedCSV match applies spec.config without a warning",
			owner: oldCSV,
			subs: []*v1alpha1.Subscription{
				subscription("other", "other-ns", newCSV, replacesConfig),
				subscription("gitops", namespace, oldCSV, primaryConfig),
				subscription("successor", namespace, newCSV, replacesConfig),
			},
			csvs: []*v1alpha1.ClusterServiceVersion{
				csv(newCSV, namespace, oldCSV),
			},
			wantEnv: "from-primary",
		},
		{
			name:  "spec.replaces match applies spec.config when installedCSV has moved",
			owner: oldCSV,
			subs: []*v1alpha1.Subscription{
				subscription("gitops", namespace, newCSV, replacesConfig),
			},
			csvs: []*v1alpha1.ClusterServiceVersion{
				csv(newCSV, namespace, oldCSV),
			},
			wantEnv: "from-replaces",
			wantWarnings: []string{
				"subscription openshift-gitops/gitops owns csv=gitops.v1.20 because installedCSV=gitops.v1.21 replaces it; applying spec.config",
			},
		},
		{
			name:  "multiple spec.replaces matches do not apply a subscription config",
			owner: oldCSV,
			subs: []*v1alpha1.Subscription{
				subscription("gitops", namespace, newCSV, replacesConfig),
				subscription("other-gitops", namespace, "gitops.v1.21-fork", subscriptionConfig("from-other")),
			},
			csvs: []*v1alpha1.ClusterServiceVersion{
				csv(newCSV, namespace, oldCSV),
				csv("gitops.v1.21-fork", namespace, oldCSV),
			},
			wantWarnings: []string{
				"csv=openshift-gitops/gitops.v1.20 is replaced by 2 installed CSVs; not applying spec.config from an ambiguous subscription",
			},
		},
		{
			name:  "installed CSV that replaces a different name applies nothing",
			owner: oldCSV,
			subs: []*v1alpha1.Subscription{
				subscription("gitops", namespace, newCSV, replacesConfig),
			},
			csvs: []*v1alpha1.ClusterServiceVersion{
				csv(newCSV, namespace, "gitops.v1.19"),
			},
		},
		{
			name:  "missing installed CSV applies nothing",
			owner: oldCSV,
			subs: []*v1alpha1.Subscription{
				subscription("gitops", namespace, newCSV, replacesConfig),
			},
		},
		{
			name:  "spec.replaces match with empty spec.config applies nothing and does not warn",
			owner: oldCSV,
			subs: []*v1alpha1.Subscription{
				subscription("gitops", namespace, newCSV, nil),
			},
			csvs: []*v1alpha1.ClusterServiceVersion{
				csv(newCSV, namespace, oldCSV),
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logger, hook := test.NewNullLogger()
			logger.SetLevel(logrus.DebugLevel)
			cfg := &operatorConfig{
				lister: &fakeOperatorLister{subs: tc.subs, csvs: tc.csvs},
				logger: logger,
			}

			env, envFrom, volumes, mounts, tolerations, resources, nodeSelector, affinity, annotations, err := cfg.GetConfigOverrides(csv(tc.owner, namespace, ""))
			require.NoError(t, err)

			if tc.wantEnv == "" {
				require.Nil(t, env)
				require.Nil(t, envFrom)
				require.Nil(t, volumes)
				require.Nil(t, mounts)
				require.Nil(t, tolerations)
				require.Nil(t, resources)
				require.Nil(t, nodeSelector)
				require.Nil(t, affinity)
				require.Nil(t, annotations)
			} else {
				require.Equal(t, []corev1.EnvVar{{Name: "FOO", Value: tc.wantEnv}}, env)
				require.Equal(t, []corev1.Toleration{{
					Key:      "dedicated",
					Operator: corev1.TolerationOpEqual,
					Value:    "gitops",
					Effect:   corev1.TaintEffectNoSchedule,
				}}, tolerations)
				require.Equal(t, &corev1.ResourceRequirements{
					Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("100m")},
				}, resources)
				require.Equal(t, map[string]string{"disk": "ssd"}, nodeSelector)
				require.Equal(t, map[string]string{"kept": "true"}, annotations)
			}

			var warnings []string
			for _, entry := range hook.AllEntries() {
				if entry.Level == logrus.WarnLevel {
					warnings = append(warnings, entry.Message)
				}
			}
			require.Equal(t, tc.wantWarnings, warnings)
		})
	}
}

func subscription(name, namespace, installedCSV string, config *v1alpha1.SubscriptionConfig) *v1alpha1.Subscription {
	return &v1alpha1.Subscription{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec:       &v1alpha1.SubscriptionSpec{Config: config},
		Status:     v1alpha1.SubscriptionStatus{InstalledCSV: installedCSV},
	}
}

func csv(name, namespace, replaces string) *v1alpha1.ClusterServiceVersion {
	return &v1alpha1.ClusterServiceVersion{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec:       v1alpha1.ClusterServiceVersionSpec{Replaces: replaces},
	}
}

func subscriptionConfig(envValue string) *v1alpha1.SubscriptionConfig {
	return &v1alpha1.SubscriptionConfig{
		Env: []corev1.EnvVar{{Name: "FOO", Value: envValue}},
		Tolerations: []corev1.Toleration{{
			Key:      "dedicated",
			Operator: corev1.TolerationOpEqual,
			Value:    "gitops",
			Effect:   corev1.TaintEffectNoSchedule,
		}},
		Resources: &corev1.ResourceRequirements{
			Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("100m")},
		},
		NodeSelector: map[string]string{"disk": "ssd"},
		Annotations:  map[string]string{"kept": "true"},
	}
}

type fakeOperatorLister struct {
	operatorlister.OperatorLister
	subs []*v1alpha1.Subscription
	csvs []*v1alpha1.ClusterServiceVersion
}

func (f *fakeOperatorLister) OperatorsV1alpha1() operatorlister.OperatorsV1alpha1Lister {
	return &fakeOperatorsV1alpha1Lister{subs: f.subs, csvs: f.csvs}
}

type fakeOperatorsV1alpha1Lister struct {
	operatorlister.OperatorsV1alpha1Lister
	subs []*v1alpha1.Subscription
	csvs []*v1alpha1.ClusterServiceVersion
}

func (f *fakeOperatorsV1alpha1Lister) SubscriptionLister() listersv1alpha1.SubscriptionLister {
	return fakeSubscriptionLister(f.subs)
}

func (f *fakeOperatorsV1alpha1Lister) ClusterServiceVersionLister() listersv1alpha1.ClusterServiceVersionLister {
	return fakeCSVLister(f.csvs)
}

type fakeSubscriptionLister []*v1alpha1.Subscription

func (l fakeSubscriptionLister) List(selector labels.Selector) ([]*v1alpha1.Subscription, error) {
	return fakeSubscriptionNamespaceLister(l).List(selector)
}

func (l fakeSubscriptionLister) Subscriptions(namespace string) listersv1alpha1.SubscriptionNamespaceLister {
	var filtered []*v1alpha1.Subscription
	for _, sub := range l {
		if sub.Namespace == namespace {
			filtered = append(filtered, sub)
		}
	}
	return fakeSubscriptionNamespaceLister(filtered)
}

type fakeSubscriptionNamespaceLister []*v1alpha1.Subscription

func (l fakeSubscriptionNamespaceLister) List(selector labels.Selector) ([]*v1alpha1.Subscription, error) {
	var result []*v1alpha1.Subscription
	for _, sub := range l {
		if selector.Matches(labels.Set(sub.Labels)) {
			result = append(result, sub)
		}
	}
	return result, nil
}

func (l fakeSubscriptionNamespaceLister) Get(name string) (*v1alpha1.Subscription, error) {
	for _, sub := range l {
		if sub.Name == name {
			return sub, nil
		}
	}
	return nil, errors.NewNotFound(v1alpha1.Resource("subscription"), name)
}

type fakeCSVLister []*v1alpha1.ClusterServiceVersion

func (l fakeCSVLister) List(selector labels.Selector) ([]*v1alpha1.ClusterServiceVersion, error) {
	return fakeCSVNamespaceLister(l).List(selector)
}

func (l fakeCSVLister) ClusterServiceVersions(namespace string) listersv1alpha1.ClusterServiceVersionNamespaceLister {
	var filtered []*v1alpha1.ClusterServiceVersion
	for _, csv := range l {
		if csv.Namespace == namespace {
			filtered = append(filtered, csv)
		}
	}
	return fakeCSVNamespaceLister(filtered)
}

type fakeCSVNamespaceLister []*v1alpha1.ClusterServiceVersion

func (l fakeCSVNamespaceLister) List(selector labels.Selector) ([]*v1alpha1.ClusterServiceVersion, error) {
	var result []*v1alpha1.ClusterServiceVersion
	for _, csv := range l {
		if selector.Matches(labels.Set(csv.Labels)) {
			result = append(result, csv)
		}
	}
	return result, nil
}

func (l fakeCSVNamespaceLister) Get(name string) (*v1alpha1.ClusterServiceVersion, error) {
	for _, csv := range l {
		if csv.Name == name {
			return csv, nil
		}
	}
	return nil, errors.NewNotFound(v1alpha1.Resource("clusterserviceversion"), name)
}

var (
	_ listersv1alpha1.SubscriptionLister                   = fakeSubscriptionLister{}
	_ listersv1alpha1.SubscriptionNamespaceLister          = fakeSubscriptionNamespaceLister{}
	_ listersv1alpha1.ClusterServiceVersionLister          = fakeCSVLister{}
	_ listersv1alpha1.ClusterServiceVersionNamespaceLister = fakeCSVNamespaceLister{}
)
