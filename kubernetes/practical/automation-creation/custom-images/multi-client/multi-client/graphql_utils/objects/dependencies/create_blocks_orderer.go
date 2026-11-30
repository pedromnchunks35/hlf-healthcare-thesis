package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"

	"github.com/graphql-go/graphql"
)

var CreateBlocksOrdererResolver = &graphql.Field{
	Type: templates.CreateBlocksOrdererResponse,
	Args: graphql.FieldConfigArgument{
		"file": &graphql.ArgumentConfig{
			Type: graphql.NewNonNull(graphql.String),
		},
		"file_name": &graphql.ArgumentConfig{
			Type: graphql.NewNonNull(graphql.String),
		},
		"channel_name": &graphql.ArgumentConfig{
			Type: graphql.NewNonNull(graphql.String),
		},
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		fileName, channelName, serviceName, byteArray, err := utils.CreateBlocksOrdererValidation(&p)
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

		return controller.CreateBlocksOrdererController(
			fileName,
			channelName,
			byteArray,
			client,
			ordererMethodsInterface,
		)
	},
}
