package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/peerMethods"
	protoPeer "multi-client/protofiles_peer"

	"github.com/graphql-go/graphql"
)

var ListChaincodesPeerResolver = &graphql.Field{
	Type: templates.ListChaincodesPeerResponse,
	Args: graphql.FieldConfigArgument{
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		serviceName, err := utils.ListChaincodesPeerValidation(&p)
		if err != nil {
			return nil, err
		}

		peerMethodsInterface := &peerMethods.PeerMethodsImpl{}
		conn, err := peerMethodsInterface.CreateClient(serviceName)
		if err != nil {
			return nil, err
		}
		defer conn.Close()

		client := protoPeer.NewPeerServiceClient(conn)

		return controller.ListChaincodesPeerController(
			peerMethodsInterface,
			client,
		)
	},
}
