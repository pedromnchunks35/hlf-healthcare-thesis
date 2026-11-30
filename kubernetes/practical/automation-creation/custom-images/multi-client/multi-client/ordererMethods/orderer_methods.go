package ordererMethods

import (
	"google.golang.org/grpc"
	pfOrderer "multi-client/protofiles_orderer"
)

type OrdererMethods interface {
	CreateClient(ipAddress string) (*grpc.ClientConn, error)
	CreateBlock(file []byte, fileName string, channelName string, ordererClient pfOrderer.OrdererGrpcServerClient) (*pfOrderer.Confirmation, error)
	ExecAdminCommand(args []string, ordererClient pfOrderer.OrdererGrpcServerClient) (string, error)
	GetBlock(blockName string, ordererClient pfOrderer.OrdererGrpcServerClient) (file []byte, fileName string, err error)
	ListBlocks(ordererClient pfOrderer.OrdererGrpcServerClient) ([]string, error)
	RemoveBlocks(blockNames []string, ordererClient pfOrderer.OrdererGrpcServerClient) (*pfOrderer.Confirmation, error)
	SendBlock(blockName string, serviceIps []string, ordererClient pfOrderer.OrdererGrpcServerClient) (*pfOrderer.Confirmation, error)
}
