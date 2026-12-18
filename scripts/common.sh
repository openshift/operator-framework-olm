#! /bin/bash

export KNOWN_GENERATED_PATHS=(':!vendor' ':!openshift/vendor' ':!openshift/pkg/manifests' ':!microshift-manifests' ':!manifests' ':!go.sum' ':!go.mod' ':!openshift/go.sum' ':!openshift/go.mod')
# TODO(tflannag): This is hacky but works in the current setup.
export ROOT_GENERATED_PATHS=( "vendor" "openshift/vendor" "openshift/pkg/manifests" "microshift-manifests" "manifests" "go.mod" "go.sum" "openshift/go.mod" "openshift/go.sum" )
export UPSTREAM_REMOTES=("api" "operator-registry" "operator-lifecycle-manager")
