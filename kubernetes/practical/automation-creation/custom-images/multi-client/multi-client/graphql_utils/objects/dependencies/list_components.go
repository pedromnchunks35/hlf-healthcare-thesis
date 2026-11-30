package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"

	"github.com/graphql-go/graphql"
)

var ListComponentsResolver = &graphql.Field{
	Type: templates.ListComponentsResponse,
	Args: graphql.FieldConfigArgument{
		"component_type": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
		"page": &graphql.ArgumentConfig{
			Type: graphql.Int,
		},
		"size": &graphql.ArgumentConfig{
			Type: graphql.Int,
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		componentType, page, size, err := utils.ListComponentsValidation(&p)
		if err != nil {
			return nil, err
		}

		return controller.ListComponentsController(componentType, page, size, kubernetesConnection.MainKubernetesObj)
	},
}
