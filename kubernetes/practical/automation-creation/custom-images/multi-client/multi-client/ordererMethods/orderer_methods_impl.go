package ordererMethods

import (
	"context"
	"fmt"
	"io"
	pfOrderer "multi-client/protofiles_orderer"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrdererMethodsImpl struct{}

func (o *OrdererMethodsImpl) CreateClient(ipAddress string) (*grpc.ClientConn, error) {
	opts := []grpc.DialOption{}
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	conn, err := grpc.Dial(fmt.Sprintf("%v:82", ipAddress), opts...)
	if err != nil {
		return nil, err
	}

	return conn, err
}

func (o *OrdererMethodsImpl) CreateBlock(file []byte, fileName string, channelName string, ordererClient pfOrderer.OrdererGrpcServerClient) (*pfOrderer.Confirmation, error) {
	stream, err := ordererClient.CreateBlock(context.Background())
	if err != nil {
		return nil, fmt.Errorf("error creating the stream %v", err)
	}

	tempPosition := 0
	currentPosition := 0
	i := 1
	chunkSize := 35
	for {
		if tempPosition == len(file) {
			break
		}
		tempPosition += chunkSize
		if tempPosition > len(file) {
			tempPosition = len(file)
		}
		blockDetails := &pfOrderer.BlockDetails{}
		blockDetails.ChannelName = channelName
		blockDetails.ChunkNumber = int32(i)
		blockDetails.Data = file[currentPosition:tempPosition]
		blockDetails.FileName = fileName
		currentPosition = tempPosition
		i++
		err = stream.Send(blockDetails)
		if err != nil {
			return nil, fmt.Errorf("error sending the content %v", err)
		}
	}

	res, err := stream.CloseAndRecv()
	if err != nil {
		return nil, err
	}
	return res, err
}

func (o *OrdererMethodsImpl) ExecAdminCommand(args []string, ordererClient pfOrderer.OrdererGrpcServerClient) (string, error) {
	confirmation, err := ordererClient.ExecAdminCommand(context.Background(), &pfOrderer.ArgsList{Arg: args})
	if err != nil {
		return "", fmt.Errorf("error executing the command %v", err)
	}

	return confirmation.Message, err
}

func (o *OrdererMethodsImpl) GetBlock(blockName string, ordererClient pfOrderer.OrdererGrpcServerClient) (file []byte, fileName string, err error) {
	stream, err := ordererClient.GetBlock(context.Background(), &pfOrderer.BlockName{Name: blockName})
	if err != nil {
		return nil, "", fmt.Errorf("error initiating the stream %v", err)
	}

	firstMessage, err := stream.Recv()
	if err != nil {
		return nil, "", fmt.Errorf("error getting first message %v", err)
	}

	if len(firstMessage.Data) == 0 {
		return nil, "", fmt.Errorf("the data should not be empty in the first message")
	}

	file = append(file, firstMessage.Data...)
	for {
		newMessage, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("error retrieving the message %v", err)
		}
		file = append(file, newMessage.Data...)
	}
	return file, firstMessage.FileName, nil
}

func (o *OrdererMethodsImpl) ListBlocks(ordererClient pfOrderer.OrdererGrpcServerClient) ([]string, error) {
	res, err := ordererClient.ListBlocks(context.Background(), &pfOrderer.EmptyField{})
	if err != nil {
		return nil, err
	}
	return res.BlockName, err
}

func (o *OrdererMethodsImpl) RemoveBlocks(blockNames []string, ordererClient pfOrderer.OrdererGrpcServerClient) (*pfOrderer.Confirmation, error) {
	return ordererClient.RemoveBlocks(context.Background(), &pfOrderer.BlockMetadataList{BlockName: blockNames})
}

func (o *OrdererMethodsImpl) SendBlock(blockName string, serviceIps []string, ordererClient pfOrderer.OrdererGrpcServerClient) (*pfOrderer.Confirmation, error) {
	confirmation, err := ordererClient.SendBlock(context.Background(), &pfOrderer.OrderersIpList{BlockName: blockName, Ip: serviceIps})
	if err != nil {
		return nil, fmt.Errorf("trying to send a block error: %v", err)
	}

	return confirmation, err
}
