package dependencies

import (
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/graphql_utils/objects/dependencies/utils"
	"multi-client/graphql_utils/templates"
	"multi-client/peerMethods"
	protoPeer "multi-client/protofiles_peer"

	"github.com/graphql-go/graphql"
)

var SendChaincodePeerResolver = &graphql.Field{
	Type: templates.SendChaincodePeerResponse,
	Args: graphql.FieldConfigArgument{
		"file": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
		"file_name": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
		"service_name": &graphql.ArgumentConfig{
			Type: graphql.String,
		},
	},
	Resolve: func(p graphql.ResolveParams) (interface{}, error) {
		base64String, fileName, serviceName, err := utils.SendChaincodePeerValidation(&p)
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

		return controller.SendChaincodePeerController(
			base64String,
			fileName,
			peerMethodsInterface,
			&client,
		)
	},
}
