package ordererMethods

import (
	"context"
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"io"
	"multi-client/mocks"
	"multi-client/ordererMethods"
	pfOrderer "multi-client/protofiles_orderer"
	"testing"
)

const ipAddress = "127.0.0.1"

const successMessage = "Success"
const statusSuccess = 1

const fileName = "fileName"
const channelName = "channelName"

var file = [39]byte{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	21, 22, 23, 24, 25, 26, 27, 28, 29, 30,
	31, 32, 33, 34, 35, 36, 37, 38, 39,
}

var badAdminCommand = []string{
	"bad", "command",
}
var goodAdminCommand = []string{
	"good", "command",
}

const blockName = "blockName"

var serviceIps = []string{
	"127.0.0.1",
}

var ordererMethodsImpl = ordererMethods.OrdererMethodsImpl{}

func Test_givenNormalIp_whenCreateClient_shouldNotReturnError(t *testing.T) {
	client, err := ordererMethodsImpl.CreateClient(ipAddress)
	assert.Nil(t, err)
	assert.NotNil(t, client)
}

func mockEmptyFile(ctrl *gomock.Controller) (*mocks.MockOrdererGrpcServerClient, *mocks.MockOrdererGrpcServer_CreateBlockClient) {
	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockStream := mocks.NewMockOrdererGrpcServer_CreateBlockClient(ctrl)

	mockOrdererClient.EXPECT().CreateBlock(gomock.Any()).Return(mockStream, nil)

	mockStream.EXPECT().Send(gomock.Any()).Times(0)
	return mockOrdererClient, mockStream
}

func Test_givenGrpcBlockCreationWithError_whenCreateBlock_shouldReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().CreateBlock(gomock.Any()).Return(nil, fmt.Errorf(""))

	block, err := ordererMethodsImpl.CreateBlock([]byte{}, "", "", mockOrdererClient)
	assert.Nil(t, block)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error creating the stream")
}

func Test_givenNoGrpcErrorButNoData_whenCreateBlock_SendShouldNotBeCalled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient, mockStream := mockEmptyFile(ctrl)

	confirmation := &pfOrderer.Confirmation{
		Status:  statusSuccess,
		Message: successMessage,
	}
	mockStream.EXPECT().CloseAndRecv().Return(confirmation, nil)

	confirmation, err := ordererMethodsImpl.CreateBlock([]byte{}, "", "", mockOrdererClient)
	assert.Nil(t, err)
	assert.Equal(t, confirmation.Status, int32(statusSuccess))
	assert.Equal(t, confirmation.Message, successMessage)
}

func Test_givenCloseAndRecvError_whenCreateBlock_shouldReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient, mockStream := mockEmptyFile(ctrl)

	mockStream.EXPECT().CloseAndRecv().Return(nil, fmt.Errorf(""))

	confirmation, err := ordererMethodsImpl.CreateBlock([]byte{}, "", "", mockOrdererClient)
	assert.Nil(t, confirmation)
	assert.NotNil(t, err)
}

func Test_givenBytes_whenCreateBlock_SendShouldBeCalledWithCorrectMetadata(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockStream := mocks.NewMockOrdererGrpcServer_CreateBlockClient(ctrl)

	mockOrdererClient.EXPECT().CreateBlock(gomock.Any()).Return(mockStream, nil)

	firstBlockDetail := &pfOrderer.BlockDetails{
		ChunkNumber: 1,
		ChannelName: channelName,
		FileName:    fileName,
		Data:        file[:35],
	}

	secondBlockDetail := &pfOrderer.BlockDetails{
		ChunkNumber: 2,
		ChannelName: channelName,
		FileName:    fileName,
		Data:        file[35:],
	}

	mockStream.EXPECT().Send(firstBlockDetail).Times(1)
	mockStream.EXPECT().Send(secondBlockDetail).Times(1)

	confirmation := &pfOrderer.Confirmation{
		Status:  statusSuccess,
		Message: successMessage,
	}
	mockStream.EXPECT().CloseAndRecv().Return(confirmation, nil)

	confirmation, err := ordererMethodsImpl.CreateBlock(file[:], fileName, channelName, mockOrdererClient)
	assert.Nil(t, err)
	assert.Equal(t, confirmation.Status, int32(statusSuccess))
	assert.Equal(t, confirmation.Message, successMessage)
}

func Test_givenErrorInSend_whenCreateBlock_shouldReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockStream := mocks.NewMockOrdererGrpcServer_CreateBlockClient(ctrl)

	mockOrdererClient.EXPECT().CreateBlock(gomock.Any()).Return(mockStream, nil)

	firstBlockDetail := &pfOrderer.BlockDetails{
		ChunkNumber: 1,
		ChannelName: channelName,
		FileName:    fileName,
		Data:        file[:35],
	}

	secondBlockDetail := &pfOrderer.BlockDetails{
		ChunkNumber: 2,
		ChannelName: channelName,
		FileName:    fileName,
		Data:        file[35:],
	}

	mockStream.EXPECT().Send(firstBlockDetail).Times(1)
	mockStream.EXPECT().Send(secondBlockDetail).Times(1).Return(fmt.Errorf(""))

	confirmation, err := ordererMethodsImpl.CreateBlock(file[:], fileName, channelName, mockOrdererClient)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error sending the content")
	assert.Nil(t, confirmation)
}

func Test_givenBadAdminCommand_whenExecAdminCommand_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)

	mockOrdererClient.EXPECT().ExecAdminCommand(context.Background(), &pfOrderer.ArgsList{Arg: badAdminCommand}).Return(nil, fmt.Errorf(""))

	confirmation, err := ordererMethodsImpl.ExecAdminCommand(badAdminCommand, mockOrdererClient)
	assert.Equal(t, confirmation, "")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error executing the command")
}

func Test_givenGoodAdminCommand_whenExecAdminCommand_thenReturnConfirmation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	confirmation := &pfOrderer.Confirmation{
		Status:  statusSuccess,
		Message: successMessage,
	}
	mockOrdererClient.EXPECT().ExecAdminCommand(context.Background(), &pfOrderer.ArgsList{Arg: goodAdminCommand}).Return(confirmation, nil)

	realConfirmation, err := ordererMethodsImpl.ExecAdminCommand(goodAdminCommand, mockOrdererClient)
	assert.Nil(t, err)
	assert.Equal(t, confirmation.Message, realConfirmation)
}

func Test_givenErrorGettingTheBlock_whenGetBlock_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().GetBlock(context.Background(), &pfOrderer.BlockName{Name: blockName}).Return(nil, fmt.Errorf(""))

	file, fileName, err := ordererMethodsImpl.GetBlock(blockName, mockOrdererClient)
	assert.Nil(t, file)
	assert.Equal(t, fileName, "")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error initiating the stream")
}

func Test_givenErrorGettingFirstChunk_whenGetBlock_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockStream := mocks.NewMockOrdererGrpcServer_GetBlockClient(ctrl)

	mockOrdererClient.EXPECT().GetBlock(context.Background(), &pfOrderer.BlockName{Name: blockName}).Return(mockStream, nil)

	mockStream.EXPECT().Recv().Return(nil, fmt.Errorf(""))

	file, fileName, err := ordererMethodsImpl.GetBlock(blockName, mockOrdererClient)
	assert.Nil(t, file)
	assert.Equal(t, fileName, "")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error getting first message")
}

func Test_givenFirstChunkEmpty_whenGetBlock_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockStream := mocks.NewMockOrdererGrpcServer_GetBlockClient(ctrl)

	mockOrdererClient.EXPECT().GetBlock(context.Background(), &pfOrderer.BlockName{Name: blockName}).Return(mockStream, nil)

	mockStream.EXPECT().Recv().Return(&pfOrderer.Block{Data: []byte{}}, nil)

	file, fileName, err := ordererMethodsImpl.GetBlock(blockName, mockOrdererClient)
	assert.Nil(t, file)
	assert.Equal(t, fileName, "")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "the data should not be empty in the first message")
}

func Test_givenErrorSecondChunk_whenGetBlock_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockStream := mocks.NewMockOrdererGrpcServer_GetBlockClient(ctrl)

	mockOrdererClient.EXPECT().GetBlock(context.Background(), &pfOrderer.BlockName{Name: blockName}).Return(mockStream, nil)

	mockStream.EXPECT().Recv().Return(&pfOrderer.Block{Data: file[:]}, nil).Times(1)
	mockStream.EXPECT().Recv().Return(nil, fmt.Errorf("")).Times(1)

	file, fileName, err := ordererMethodsImpl.GetBlock(blockName, mockOrdererClient)
	assert.Nil(t, file)
	assert.Equal(t, fileName, "")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error retrieving the message")
}

func Test_givenGoodBlock_whenGetBlock_thenReturnFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockStream := mocks.NewMockOrdererGrpcServer_GetBlockClient(ctrl)

	mockOrdererClient.EXPECT().GetBlock(context.Background(), &pfOrderer.BlockName{Name: blockName}).Return(mockStream, nil)

	mockStream.EXPECT().Recv().Return(&pfOrderer.Block{Data: file[:35], FileName: fileName}, nil).Times(1)
	mockStream.EXPECT().Recv().Return(&pfOrderer.Block{Data: file[35:]}, nil).Times(1)
	mockStream.EXPECT().Recv().Return(&pfOrderer.Block{Data: []byte{}}, io.EOF).Times(1)

	fileResult, fileNameResult, err := ordererMethodsImpl.GetBlock(blockName, mockOrdererClient)
	assert.Nil(t, err)
	assert.Equal(t, fileNameResult, fileName)
	assert.Equal(t, file[:], fileResult)
}

func Test_givenErrorListingBlocks_whenListBlocks_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().ListBlocks(context.Background(), gomock.Any()).Return(nil, fmt.Errorf(""))

	res, err := ordererMethodsImpl.ListBlocks(mockOrdererClient)
	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test_givenListOfBlocks_whenListBlocks_thenReturnListOfBlocks(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().ListBlocks(context.Background(), gomock.Any()).Return(&pfOrderer.BlockMetadataList{
		BlockName: []string{blockName},
	}, nil)

	res, err := ordererMethodsImpl.ListBlocks(mockOrdererClient)
	assert.Len(t, res, 1)
	assert.Equal(t, res[0], blockName)
	assert.Nil(t, err)
	assert.NotNil(t, res)
}

func Test_givenErrorWhenRemoveBlocks_whenRemoveBlocks_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().RemoveBlocks(context.Background(), gomock.Any()).Return(nil, fmt.Errorf(""))

	res, err := ordererMethodsImpl.RemoveBlocks([]string{blockName}, mockOrdererClient)
	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test_givenNoError_whenRemoveBlocks_thenReturnConfirmation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().RemoveBlocks(context.Background(), gomock.Any()).Return(&pfOrderer.Confirmation{
		Message: successMessage,
		Status:  statusSuccess,
	}, nil)

	res, err := ordererMethodsImpl.RemoveBlocks([]string{blockName}, mockOrdererClient)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, res.Message, successMessage)
	assert.Equal(t, res.Status, int32(statusSuccess))
}

func Test_givenErrorSendingBlocks_whenSendBlock_thenReturnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().SendBlock(context.Background(), &pfOrderer.OrderersIpList{BlockName: blockName, Ip: serviceIps}).Return(nil, fmt.Errorf(""))

	res, err := ordererMethodsImpl.SendBlock(blockName, serviceIps, mockOrdererClient)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "trying to send a block error")
}

func Test_givenNoErrorSendingBlocks_whenSendBlock_thenReturnConfirmation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockOrdererClient := mocks.NewMockOrdererGrpcServerClient(ctrl)
	mockOrdererClient.EXPECT().SendBlock(context.Background(), &pfOrderer.OrderersIpList{BlockName: blockName, Ip: serviceIps}).Return(&pfOrderer.Confirmation{
		Message: successMessage,
		Status:  statusSuccess,
	}, nil)

	res, err := ordererMethodsImpl.SendBlock(blockName, serviceIps, mockOrdererClient)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, res.Message, successMessage)
	assert.Equal(t, res.Status, int32(statusSuccess))
}
