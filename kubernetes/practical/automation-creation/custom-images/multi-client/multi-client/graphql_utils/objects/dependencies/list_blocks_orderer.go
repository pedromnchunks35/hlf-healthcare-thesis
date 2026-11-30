package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"

	"github.com/graphql-go/graphql"
)

var ListBlocksOrdererResolver = &graphql.Field{
	Type: templates.ListBlocksOrdererResponse,
	Args: graphql.FieldConfigArgument{
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		serviceName, err := utils.ListBlocksOrdererValidation(&p)
		if err != nil {
			return nil, err
		}

		ordererMethodsInterface := &ordererMethods.OrdererMethodsImpl{}

		conn, err := ordererMethodsInterface.CreateClient(serviceName)
		if err != nil {
			return nil, err
		}
		defer conn.Close()

		client := protoOrderer.NewOrdererGrpcServerClient(conn)

		return controller.ListBlocksOrdererController(
			ordererMethodsInterface,
			client,
		)
	},
}
