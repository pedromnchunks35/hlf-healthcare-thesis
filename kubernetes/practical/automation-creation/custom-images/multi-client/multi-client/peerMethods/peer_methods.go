package peerMethods

import (
	"google.golang.org/grpc"
	pfPeer "multi-client/protofiles_peer"
)

type PeerMethods interface {
	CreateClient(ipAddress string) (*grpc.ClientConn, error)
	SendChaincode(file []byte, fileName string, peerClient pfPeer.PeerServiceClient) (*pfPeer.Confirmation, error)
	ListChaincodes(peerClient pfPeer.PeerServiceClient) ([]string, error)
	RemoveChaincodes(chaincodeName []string, peerClient pfPeer.PeerServiceClient) (*pfPeer.Confirmation, error)
	ExecPeerCommand(args []string, peerClient pfPeer.PeerServiceClient) (string, error)
}
