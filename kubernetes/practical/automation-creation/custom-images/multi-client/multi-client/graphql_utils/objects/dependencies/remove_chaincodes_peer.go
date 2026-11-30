package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/peerMethods"
	protoPeer "multi-client/protofiles_peer"

	"github.com/graphql-go/graphql"
)

var RemoveChaincodesPeerResolver = &graphql.Field{
	Type: templates.RemoveChaincodesPeerResponse,
	Args: graphql.FieldConfigArgument{
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
		"chaincodes_name": &graphql.ArgumentConfig{
			Type: graphql.NewList(graphql.String),
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		serviceName, chaincodeNamesFinal, err := utils.RemoveChaincodesPeerValidation(&p)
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

		return controller.RemoveChaincodesPeerController(
			chaincodeNamesFinal,
			peerMethodsInterface,
			client,
		)
	},
}
