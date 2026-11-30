package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"

	"github.com/graphql-go/graphql"
)

var NumberOfNodesAliveResolver = &graphql.Field{
	Type: templates.NumberOfSomething,
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		return controller.NumberOfNodesAliveController(kubernetesConnection.MainKubernetesObj)
	},
}
