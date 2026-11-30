package objects

import (
	"multi-client/graphql_utils/objects/dependencies"

	"github.com/graphql-go/graphql"
)

var Query = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			//? Orderer resolvers
			"List_blocks_orderer": dependencies.ListBlocksOrdererResolver,
			"Get_blocks_orderer":  dependencies.GetBlocksOrdererResolver,
			//? Peer resolvers
			"List_chaincodes_peer": dependencies.ListChaincodesPeerResolver,
			//? General components resolvers
			"List_components": dependencies.ListComponentsResolver,
			//? COUNT NUMBER OF NODES
			"Number_of_nodes": dependencies.NumberOfNodesResolver,
			//? COUNT NUMBER OF NODES ALIVE
			"Number_of_nodes_alive": dependencies.NumberOfNodesAliveResolver,
			//? NUMBER OF DEAD NODES
			"Number_of_nodes_dead": dependencies.NumberOfNodesDeadResolver,
			//? RESOURCES SERVICES
			"Resources": dependencies.ResourcesResolver,
			//? NETWORK VISUALIZATION
			"Network_visualization": dependencies.NetworkVisualizationResolver,
		},
	},
)

var Mutation = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			//? Orderer resolvers
			"Remove_blocks_orderer":   dependencies.RemoveBlocksOrdererResolver,
			"Create_blocks_orderer":   dependencies.CreateBlocksOrdererResolver,
			"ExecAdminCommandOrderer": dependencies.ExecAdminCommandOrderer,
			"Send_blocks_orderer":     dependencies.SendBlocksOrdererResponse,
			//? Peer resolvers
			"Send_chaincode_peer":     dependencies.SendChaincodePeerResolver,
			"Remove_chaincodes_peer":  dependencies.RemoveChaincodesPeerResolver,
			"Exec_admin_command_peer": dependencies.ExecAdminCommandPeerResolver,
		},
	},
)
