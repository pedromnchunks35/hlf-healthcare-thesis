package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"

	"github.com/graphql-go/graphql"
)

var NetworkVisualizationResolver = &graphql.Field{
	Type: templates.NetworkVisualizationResponse,
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		return controller.NetworkVisualizationController(kubernetesConnection.MainKubernetesObj)
	},
}
