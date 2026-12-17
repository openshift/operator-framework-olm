package overrides

import (
	"fmt"

	"github.com/operator-framework/api/pkg/operators/v1alpha1"
	"github.com/operator-framework/operator-lifecycle-manager/pkg/lib/operatorlister"
	"github.com/operator-framework/operator-lifecycle-manager/pkg/lib/ownerutil"
	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
)

type operatorConfig struct {
	lister operatorlister.OperatorLister
	logger *logrus.Logger
}

func (o *operatorConfig) GetConfigOverrides(ownerCSV ownerutil.Owner) (envVarOverrides []corev1.EnvVar, envFromOverrides []corev1.EnvFromSource, volumeOverrides []corev1.Volume, volumeMountOverrides []corev1.VolumeMount, tolerationOverrides []corev1.Toleration, resourcesOverride *corev1.ResourceRequirements, nodeSelectorOverride map[string]string, affinity *corev1.Affinity, annotations map[string]string, err error) {
	list, listErr := o.lister.OperatorsV1alpha1().SubscriptionLister().Subscriptions(ownerCSV.GetNamespace()).List(labels.Everything())
	if listErr != nil {
		err = fmt.Errorf("failed to list subscription namespace=%s - %v", ownerCSV.GetNamespace(), listErr)
		return
	}

	owner := findOwner(list, ownerCSV)
	// InstalledCSV may already name the new CSV. If exactly one such CSV
	// replaces ownerCSV, that Subscription still owns the Deployment.
	resolvedByReplaces := false
	if owner == nil {
		matches := findOwnersByReplaces(list, ownerCSV, o.lister)
		switch len(matches) {
		case 1:
			owner = matches[0]
			resolvedByReplaces = true
		default:
			if len(matches) > 1 {
				o.logger.Warnf("csv=%s/%s is replaced by %d installed CSVs; not applying spec.config from an ambiguous subscription", ownerCSV.GetNamespace(), ownerCSV.GetName(), len(matches))
			}
		}
	}

	if owner == nil {
		o.logger.Debugf("failed to get the owner subscription csv=%s", ownerCSV.GetName())
		return
	}

	if owner.Spec.Config == nil {
		// No overrides
		return
	}

	if resolvedByReplaces {
		o.logger.Warnf("subscription %s/%s owns csv=%s because installedCSV=%s replaces it; applying spec.config", owner.GetNamespace(), owner.GetName(), ownerCSV.GetName(), owner.Status.InstalledCSV)
	}

	envVarOverrides = owner.Spec.Config.Env
	envFromOverrides = owner.Spec.Config.EnvFrom
	volumeOverrides = owner.Spec.Config.Volumes
	volumeMountOverrides = owner.Spec.Config.VolumeMounts
	tolerationOverrides = owner.Spec.Config.Tolerations
	resourcesOverride = owner.Spec.Config.Resources
	nodeSelectorOverride = owner.Spec.Config.NodeSelector
	affinity = owner.Spec.Config.Affinity
	annotations = owner.Spec.Config.Annotations

	return
}

func findOwner(list []*v1alpha1.Subscription, ownerCSV ownerutil.Owner) *v1alpha1.Subscription {
	for i := range list {
		sub := list[i]
		if sub.Status.InstalledCSV == ownerCSV.GetName() {
			return sub
		}
	}

	return nil
}

// findOwnersByReplaces returns every Subscription whose installed CSV replaces
// ownerCSV in one step: spec.replaces equals ownerCSV's name.
func findOwnersByReplaces(list []*v1alpha1.Subscription, ownerCSV ownerutil.Owner, lister operatorlister.OperatorLister) []*v1alpha1.Subscription {
	csvLister := lister.OperatorsV1alpha1().ClusterServiceVersionLister()
	var matches []*v1alpha1.Subscription
	for i := range list {
		sub := list[i]
		if sub.Status.InstalledCSV == "" {
			continue
		}
		installedCSV, err := csvLister.ClusterServiceVersions(ownerCSV.GetNamespace()).Get(sub.Status.InstalledCSV)
		if err != nil {
			continue
		}
		if installedCSV.Spec.Replaces == ownerCSV.GetName() {
			matches = append(matches, sub)
		}
	}
	return matches
}
