package peerMethods

import (
	"context"
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"multi-client/mocks"
	"multi-client/peerMethods"
	pfPeer "multi-client/protofiles_peer"
	"testing"
)

const ipAddress = "localhost"

const fileName = "fileName"

var file = [39]byte{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	21, 22, 23, 24, 25, 26, 27, 28, 29, 30,
	31, 32, 33, 34, 35, 36, 37, 38, 39,
}

const successMessage = "Success"
const statusSuccess = 1

const chaincodeName = "chaincodeName"

var badArgs = []string{
	"badArg1",
	"badArg2",
}

var peerMethodsImpl = peerMethods.PeerMethodsImpl{}

func Test_givenIpAddress_whenCreatingClient_thenClientIsCreated(t *testing.T) {
	client, err := peerMethodsImpl.CreateClient(ipAddress)
	assert.Nil(t, err)
	assert.NotNil(t, client)
}

func Test_givenReceiveChaincodeError_whenReceiveChaincode_thenErrorIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockClient.EXPECT().ReceiveChaincode(context.Background()).Return(nil, fmt.Errorf(""))

	chaincode, err := peerMethodsImpl.SendChaincode([]byte{}, fileName, mockClient)
	assert.NotNil(t, err)
	assert.Nil(t, chaincode)
	assert.Contains(t, err.Error(), "error calling the ReceiveChaincode method from the server")
}

func Test_givenNoData_whenReceiveChaincode_thenCloseAndRevInvoked(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockStream := mocks.NewMockPeerService_ReceiveChaincodeClient(controller)

	mockClient.EXPECT().ReceiveChaincode(context.Background()).Return(mockStream, nil)

	mockStream.EXPECT().CloseAndRecv().Return(&pfPeer.Confirmation{
		Status:  statusSuccess,
		Message: successMessage,
	}, nil).Times(1)

	peerMethodsImpl.SendChaincode([]byte{}, fileName, mockClient)
}

func Test_givenNoDataWithError_whenReceiveChaincode_thenErrorIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockStream := mocks.NewMockPeerService_ReceiveChaincodeClient(controller)

	mockClient.EXPECT().ReceiveChaincode(context.Background()).Return(mockStream, nil)

	mockStream.EXPECT().CloseAndRecv().Return(nil, fmt.Errorf(""))

	_, err := peerMethodsImpl.SendChaincode([]byte{}, fileName, mockClient)
	assert.NotNil(t, err)
}

func Test_givenDataButErrorSending_whenReceiveChaincode_thenSendInvoked(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockStream := mocks.NewMockPeerService_ReceiveChaincodeClient(controller)

	mockClient.EXPECT().ReceiveChaincode(context.Background()).Return(mockStream, nil)

	mockStream.EXPECT().Send(gomock.Any()).Return(fmt.Errorf(""))

	_, err := peerMethodsImpl.SendChaincode(file[:], fileName, mockClient)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error sending one of the chunks")
}

func Test_givenData_whenReceiveChaincode_thenSendInvoked(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockStream := mocks.NewMockPeerService_ReceiveChaincodeClient(controller)

	mockClient.EXPECT().ReceiveChaincode(context.Background()).Return(mockStream, nil)

	firstChunk := &pfPeer.Chaincode{
		FileName:    fileName,
		Data:        file[:35],
		ChunkNumber: int32(1),
		ChunkSize:   int32(35),
	}

	secondChunk := &pfPeer.Chaincode{
		FileName:    fileName,
		Data:        file[35:],
		ChunkNumber: int32(2),
		ChunkSize:   int32(35),
	}

	mockStream.EXPECT().Send(firstChunk).Times(1)
	mockStream.EXPECT().Send(secondChunk).Times(1)

	mockStream.EXPECT().CloseAndRecv().Return(&pfPeer.Confirmation{
		Status:  statusSuccess,
		Message: successMessage,
	}, nil).Times(1)

	_, err := peerMethodsImpl.SendChaincode(file[:], fileName, mockClient)
	assert.Nil(t, err)
}

func Test_givenErrorListingChaincodes_whenListChaincodes_thenErrorIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockClient.EXPECT().ListChaincodes(context.Background(), gomock.Any()).Return(nil, fmt.Errorf(""))

	_, err := peerMethodsImpl.ListChaincodes(mockClient)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error making the list chaincodes call")
}

func Test_givenNoError_whenListingChaincodes_thenListIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockClient.EXPECT().ListChaincodes(context.Background(), gomock.Any()).Return(&pfPeer.ChaincodeNamesList{
		Names: []string{chaincodeName},
	}, nil)

	res, err := peerMethodsImpl.ListChaincodes(mockClient)
	assert.Nil(t, err)
	assert.Len(t, res, 1)
	assert.Equal(t, chaincodeName, res[0])
}

func Test_givenErrorRemovingChaincodes_whenRemoveChaincodes_thenErrorIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockClient.EXPECT().RemoveChaincodes(context.Background(), gomock.Any()).Return(nil, fmt.Errorf(""))

	_, err := peerMethodsImpl.RemoveChaincodes([]string{chaincodeName}, mockClient)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error removing chaincodes")
}

func Test_givenNoErrorRemovingChaincodes_whenRemoveChaincodes_thenConfirmationIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockClient.EXPECT().RemoveChaincodes(context.Background(), gomock.Any()).Return(&pfPeer.Confirmation{
		Status:  statusSuccess,
		Message: successMessage,
	}, nil)

	res, err := peerMethodsImpl.RemoveChaincodes([]string{chaincodeName}, mockClient)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, res.Message, successMessage)
	assert.Equal(t, res.Status, int32(statusSuccess))
}

func Test_givenErrorExecPeerCommand_whenExecPeerCommand_thenErrorIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockClient.EXPECT().ExecPeerCommand(context.Background(), gomock.Any()).Return(nil, fmt.Errorf(""))

	_, err := peerMethodsImpl.ExecPeerCommand(badArgs, mockClient)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error when executing the peer command")
}

func Test_givenNoErrorExecPeerCommand_whenExecPeerCommand_thenMessageIsReturned(t *testing.T) {
	controller := gomock.NewController(t)
	defer controller.Finish()

	mockClient := mocks.NewMockPeerServiceClient(controller)
	mockClient.EXPECT().ExecPeerCommand(context.Background(), gomock.Any()).Return(&pfPeer.Confirmation{
		Status:  statusSuccess,
		Message: successMessage,
	}, nil)

	res, err := peerMethodsImpl.ExecPeerCommand(badArgs, mockClient)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, res, successMessage)
}
