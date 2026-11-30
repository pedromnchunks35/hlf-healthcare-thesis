package peerMethods

import (
	"context"
	"fmt"
	pfPeer "multi-client/protofiles_peer"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PeerMethodsImpl struct {
}

func (p *PeerMethodsImpl) CreateClient(ipAddress string) (*grpc.ClientConn, error) {
	opts := []grpc.DialOption{}
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	conn, err := grpc.Dial(fmt.Sprintf("%v:82", ipAddress), opts...)
	if err != nil {
		return nil, err
	}

	return conn, err
}

func (p *PeerMethodsImpl) SendChaincode(file []byte, fileName string, peerClient pfPeer.PeerServiceClient) (*pfPeer.Confirmation, error) {
	stream, err := peerClient.ReceiveChaincode(context.Background())
	if err != nil {
		return nil, fmt.Errorf("error calling the ReceiveChaincode method from the server %v", err)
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
		chaincode := &pfPeer.Chaincode{}
		chaincode.ChunkNumber = int32(i)
		chaincode.ChunkSize = int32(chunkSize)
		chaincode.Data = file[currentPosition:tempPosition]
		chaincode.FileName = fileName
		err = stream.Send(chaincode)
		if err != nil {
			return nil, fmt.Errorf("error sending one of the chunks %v", err)
		}
		currentPosition = tempPosition
		i++
	}

	res, err := stream.CloseAndRecv()
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (p *PeerMethodsImpl) ListChaincodes(peerClient pfPeer.PeerServiceClient) ([]string, error) {
	res, err := peerClient.ListChaincodes(context.Background(), &pfPeer.EmptyField{})
	if err != nil {
		return nil, fmt.Errorf("error making the list chaincodes call %v", err)
	}

	return res.Names, err
}

func (p *PeerMethodsImpl) RemoveChaincodes(chaincodeName []string, peerClient pfPeer.PeerServiceClient) (*pfPeer.Confirmation, error) {
	res, err := peerClient.RemoveChaincodes(context.Background(), &pfPeer.ChaincodeNamesList{Names: chaincodeName})
	if err != nil {
		return nil, fmt.Errorf("error removing chaincodes %v", err)
	}

	return res, err
}

func (p *PeerMethodsImpl) ExecPeerCommand(args []string, peerClient pfPeer.PeerServiceClient) (string, error) {
	res, err := peerClient.ExecPeerCommand(context.Background(), &pfPeer.ArgsList{Args: args})
	if err != nil {
		return "", fmt.Errorf("error when executing the peer command %v", err)
	}

	return res.Message, err
}
