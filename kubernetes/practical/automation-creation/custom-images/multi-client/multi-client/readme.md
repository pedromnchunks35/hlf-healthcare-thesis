# INFO
- To make development more faster we will be using air for hot reloading in golang,devspace and other tools
- Build command "go build -ldflags "-X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=warn" -o myapp ."
- The best approach to use air inside of the cluster is dont use proxy commands and actually install air with go inside of the cluster like `go install github.com/air-verse/air@latest`
- Then we create a air file with `air init`
- We apply the configs that are inside of the .air.toml that we have in our directory
# Notes
- We configed a new role for accessing nodes
- We added notations in every single component to map the machine to the component and to map the peer to its ledger
# Mocks
```
mockgen -source=./protofiles_orderer/definition_orderer_grpc.pb.go -destination=./mocks/definition_orderer_grpc_mock.go -package=mocks
mockgen -source=./protofiles_peer/definition_peer_grpc.pb.go -destination=./mocks/definition_peer_grpc_mock.go -package=mocks
mockgen -source=./ordererMethods/orderer_methods.go -destination=./mocks/orderer_methods_mock.go -package=mocks
mockgen -source=./peerMethods/peer_methods.go -destination=./mocks/peer_methods_mock.go -package=mocks
mockgen -destination=./mocks/kubernetes_connection_external_mock.go -package=mocks k8s.io/client-go/kubernetes Interface
mockgen -destination=./mocks/kubernetes_connection_external_core_v1_mock.go -package=mocks k8s.io/client-go/kubernetes/typed/core/v1 CoreV1Interface
mockgen -destination=./mocks/kubernetes_connection_external_nodes_mock.go -package=mocks k8s.io/client-go/kubernetes/typed/core/v1 NodeInterface
mockgen -destination=./mocks/kubernetes_connection_external_services_getter_mock.go -package=mocks k8s.io/client-go/kubernetes/typed/core/v1 ServicesGetter 
mockgen -destination=./mocks/kubernetes_connection_external_services_interface_mock.go -package=mocks k8s.io/client-go/kubernetes/typed/core/v1 ServiceInterface
mockgen -destination=./mocks/kubernetes_connection_external_appsv1_mock.go -package=mocks  k8s.io/client-go/kubernetes/typed/apps/v1 AppsV1Interface
mockgen -destination=./mocks/kubernetes_connection_external_deployments_deployments_getter_mock.go -package=mocks k8s.io/client-go/kubernetes/typed/apps/v1 DeploymentsGetter
mockgen -destination=./mocks/kubernetes_connection_external_deployments_deployments_interface_mock.go -package=mocks k8s.io/client-go/kubernetes/typed/apps/v1 DeploymentInterface

```
# How to ignore name conflicts
- Pass this in the go tool arguments that you can find in the profile of the run in intelij
- You can add it both in test or in the app run
```
-ldflags="-X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=warn"
```
# Vscode fix for go detection
https://github.com/golang/vscode-go/issues/971#issuecomment-927666108
- in the settings vscode folder we set go.goroot and the go.gopath
- Also we should download gopls and dlv as well for go:
```
go install golang.org/x/tools/gopls@latest
go install github.com/go-delve/delve/cmd/dlv@latest
```
- Unfortunelly running tests works with:
```
{
   "go.buildFlags": [
  "-ldflags=-X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=warn"
]
}
```
- but debug only works with the following, not working for the run:
```
{
   "go.buildFlags": [
  "-ldflags='-X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=warn'"
]
}
```