package templates

import "github.com/graphql-go/graphql"

var ListComponentsResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "List_components",
		Fields: graphql.Fields{
			"services": &graphql.Field{
				Type: graphql.NewList(graphql.String),
			},
		},
	},
)

type ListComponentsResponseNonGraphql struct {
	Services []string `json:"services"`
}

var NumberOfSomething = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Number_of_something",
		Fields: graphql.Fields{
			"result": &graphql.Field{
				Type: graphql.Int,
			},
		},
	},
)

type NumberOfSomethingNonGraphql struct {
	Result int `json:"result"`
}

var NetworkVisualizationResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Network_visualization_response",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: graphql.NewList(
					graphql.NewObject(
						graphql.ObjectConfig{
							Name: "Machine_resources",
							Fields: graphql.Fields{
								"machine_name": &graphql.Field{
									Type: graphql.String,
								},
								"index": &graphql.Field{
									Type: graphql.Int,
								},
								"peers": &graphql.Field{
									Type: graphql.NewList(
										graphql.NewObject(
											graphql.ObjectConfig{
												Name: "Peer",
												Fields: graphql.Fields{
													"peer_name": &graphql.Field{
														Type: graphql.String,
													},
													"couch_name": &graphql.Field{
														Type: graphql.String,
													},
												},
											},
										),
									),
								},
								"orderers": &graphql.Field{
									Type: graphql.NewList(
										graphql.NewObject(
											graphql.ObjectConfig{
												Name: "Orderer",
												Fields: graphql.Fields{
													"orderer_name": &graphql.Field{
														Type: graphql.String,
													},
												},
											},
										),
									),
								},
							},
						},
					),
				),
			},
		},
	},
)

type NetworkVisualizationResponseNonGraphql struct {
	Response []SingleVisualization `json:"response"`
}
type SingleVisualization struct {
	MachineName string          `json:"machine_name"`
	Index       int             `json:"index"`
	Orderers    []SingleOrderer `json:"orderers"`
	Peers       []SinglePeer    `json:"peers"`
}
type SingleOrderer struct {
	OrdererName string `json:"orderer_name"`
}
type SinglePeer struct {
	PeerName  string `json:"peer_name"`
	CouchName string `json:"couch_name"`
}

var ResourcesResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Resources_response",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: graphql.NewList(
					graphql.NewObject(
						graphql.ObjectConfig{
							Name: "Resource",
							Fields: graphql.Fields{
								"service_type": &graphql.Field{
									Type: graphql.String,
								},
								"service_name": &graphql.Field{
									Type: graphql.String,
								},
								"selector": &graphql.Field{
									Type: graphql.String,
								},
								"ip_address": &graphql.Field{
									Type: graphql.String,
								},
							},
						},
					),
				),
			},
		},
	},
)

type ResourcesResponseNonGraphql struct {
	Response []SingleResource `json:"response"`
}
type SingleResource struct {
	ServiceType string `json:"service_type"`
	ServiceName string `json:"service_name"`
	Selector    string `json:"selector"`
	IpAddress   string `json:"ip_address"`
}

var ConfirmationResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Confirmation",
		Fields: graphql.Fields{
			"message": &graphql.Field{
				Type: graphql.String,
			},
			"status": &graphql.Field{
				Type: graphql.Int,
			},
		},
	},
)

type ConfirmationResponseNonGraphql struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

var ListBlocksOrdererResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "List_blocks_orderer",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: graphql.NewList(graphql.String),
			},
		},
	},
)

type ListBlocksOrdererResponseNonGraphql struct {
	Response []string `json:"response"`
}

var RemoveBlocksOrdererResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Remove_blocks_orderer",
		Fields: graphql.Fields{
			"confirmation": &graphql.Field{
				Type: ConfirmationResponse,
			},
		},
	},
)

type RemoveBlocksOrdererResponseNonGraphql struct {
	Confirmation ConfirmationResponseNonGraphql `json:"confirmation"`
}

var SendBlocksOrdererResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Send_blocks_orderer",
		Fields: graphql.Fields{
			"confirmation": &graphql.Field{
				Type: ConfirmationResponse,
			},
		},
	},
)

type SendBlocksOrdererResponseNonGraphql struct {
	Confirmation ConfirmationResponseNonGraphql `json:"confirmation"`
}

var GetBlocksOrdererResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Get_blocks_orderer",
		Fields: graphql.Fields{
			"file": &graphql.Field{
				Type: graphql.String,
			},
			"file_name": &graphql.Field{
				Type: graphql.String,
			},
		},
	},
)

type GetBlocksOrdererResponseNonGraphql struct {
	File     string `json:"file"`
	FileName string `json:"file_name"`
}

var ExecAdminCommandOrdererResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Exec_admin_command_orderer",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: graphql.String,
			},
		},
	},
)

type ExecAdminCommandOrdererResponseNonGraphql struct {
	Response string `json:"response"`
}

var CreateBlocksOrdererResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Create_blocks_orderer",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: ConfirmationResponse,
			},
		},
	},
)

type CreateBlocksOrdererResponseNonGraphql struct {
	Response ConfirmationResponseNonGraphql `json:"response"`
}

var SendChaincodePeerResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Send_chaincode_peer",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: ConfirmationResponse,
			},
		},
	},
)

type SendChaincodePeerResponseNonGraphql struct {
	Response ConfirmationResponseNonGraphql `json:"response"`
}

var ListChaincodesPeerResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "List_chaincodes_peer",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: graphql.NewList(graphql.String),
			},
		},
	},
)

type ListChaincodesPeerResponseNonGraphql struct {
	Response []string `json:"response"`
}

var RemoveChaincodesPeerResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Remove_chaincodes_peer",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: ConfirmationResponse,
			},
		},
	},
)

type RemoveChaincodesPeerResponseNonGraphql struct {
	Response ConfirmationResponseNonGraphql `json:"response"`
}

var ExecAdminCommandPeerResponse = graphql.NewObject(
	graphql.ObjectConfig{
		Name: "Exec_admin_command_peer",
		Fields: graphql.Fields{
			"response": &graphql.Field{
				Type: ConfirmationResponse,
			},
		},
	},
)

type ExecAdminCommandPeerResponseNonGraphql struct {
	Response ConfirmationResponseNonGraphql `json:"response"`
}
