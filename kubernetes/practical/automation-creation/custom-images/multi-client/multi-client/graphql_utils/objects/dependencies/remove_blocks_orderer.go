package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"

	"github.com/graphql-go/graphql"
)

var RemoveBlocksOrdererResolver = &graphql.Field{
	Type: templates.RemoveBlocksOrdererResponse,
	Args: graphql.FieldConfigArgument{
		"block_names": &graphql.ArgumentConfig{
			Type: graphql.NewList(graphql.String),
		},
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		serviceName, blockNamesFinal, err := utils.RemoveBlocksOrdererValidation(&p)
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

		return controller.RemoveBlocksOrdererController(
			blockNamesFinal,
			ordererMethodsInterface,
			client,
		)
	},
}
