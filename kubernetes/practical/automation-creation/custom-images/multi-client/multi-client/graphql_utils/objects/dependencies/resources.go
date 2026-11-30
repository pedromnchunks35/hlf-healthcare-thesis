package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"

	"github.com/graphql-go/graphql"
)

var ResourcesResolver = &graphql.Field{
	Type: templates.ResourcesResponse,
	Args: graphql.FieldConfigArgument{
		"size": &graphql.ArgumentConfig{
			Type: graphql.Int,
		},
		"page": &graphql.ArgumentConfig{
			Type: graphql.Int,
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		page, size, err := utils.ResourcesValidation(&p)
		if err != nil {
			return nil, err
		}

		return controller.ResourcesController(page, size, kubernetesConnection.MainKubernetesObj)
	},
}
