package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"

	"github.com/graphql-go/graphql"
)

var ExecAdminCommandOrderer = &graphql.Field{
	Type: templates.ExecAdminCommandOrdererResponse,
	Args: graphql.FieldConfigArgument{
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.NewNonNull(graphql.String),
		},
		"arguments": &graphql.ArgumentConfig{
			Type: graphql.NewNonNull(graphql.NewList(graphql.String)),
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		serviceName, arguments, err := utils.ExecAdminCommandOrdererValidation(&p)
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

		return controller.ExecAdminCommandOrdererController(
			arguments,
			client,
			ordererMethodsInterface,
		)
	},
}
