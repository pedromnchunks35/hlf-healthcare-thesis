package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"

	"github.com/graphql-go/graphql"
)

var SendBlocksOrdererResponse = &graphql.Field{
	Type: templates.SendBlocksOrdererResponse,
	Args: graphql.FieldConfigArgument{
		"block_name": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		blockName, serviceName, err := utils.SendBlocksOrdererValidation(&p)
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

		return controller.SendBlocksOrdererController(
			blockName,
			serviceName,
			ordererMethodsInterface,
			kubernetesConnection.MainKubernetesObj,
			client,
		)
	},
}
