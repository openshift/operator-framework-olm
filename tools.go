//go:build tools
// +build tools

package tools

import (
	// Generate embedded files.
	_ "github.com/go-bindata/go-bindata/v3/go-bindata"
	_ "github.com/golang/mock/mockgen"
	_ "github.com/googleapis/gnostic"
	_ "github.com/grpc-ecosystem/grpc-health-probe"
	_ "github.com/maxbrunsfeld/counterfeiter/v6"
	_ "github.com/onsi/ginkgo/v2/ginkgo"
	_ "github.com/operator-framework/api/crds" // operators.coreos.com CRD manifests
	_ "google.golang.org/grpc/cmd/protoc-gen-go-grpc"
	_ "google.golang.org/protobuf/cmd/protoc-gen-go"
	_ "k8s.io/code-generator"
	_ "k8s.io/kube-openapi/cmd/openapi-gen"
)
