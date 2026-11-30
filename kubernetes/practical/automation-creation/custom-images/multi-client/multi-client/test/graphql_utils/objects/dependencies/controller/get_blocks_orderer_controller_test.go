package controller

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"io"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	protoOrderer "multi-client/protofiles_orderer"
	"testing"
)

var blockData = []byte("blockData")

var secondBlockData = []byte(" secondBlockData")

const blockName = "blockName"

func Test_givenErrorGettingStream_whenGetBlocksOrdererController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)

	client.EXPECT().GetBlock(
		context.Background(),
		&protoOrderer.BlockName{Name: blockName},
	).Return(nil, fmt.Errorf("error"))

	response, err := controller.GetBlocksOrdererController(
		blockName,
		client,
	)

	assert.Nil(t, response)
	assert.NotNil(t, err)
}

func Test_givenValidStreamButFirstRetrieveError_whenGetBlocksOrdererController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	stream := mocks.NewMockOrdererGrpcServer_GetBlockClient(mockController)

	client.EXPECT().GetBlock(
		context.Background(),
		&protoOrderer.BlockName{Name: blockName},
	).Return(stream, nil)

	stream.EXPECT().Recv().Return(nil, fmt.Errorf("error"))

	response, err := controller.GetBlocksOrdererController(
		blockName,
		client,
	)
	assert.Nil(t, response)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error retrieving the first message")
}

func Test_givenSecondRecvErrorDifferentThanEOF_whenGetBlocksOrdererController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	stream := mocks.NewMockOrdererGrpcServer_GetBlockClient(mockController)

	client.EXPECT().GetBlock(
		context.Background(),
		&protoOrderer.BlockName{Name: blockName},
	).Return(stream, nil)

	block := &protoOrderer.Block{
		FileName: blockName,
		Data:     blockData,
	}
	stream.EXPECT().Recv().Return(block, nil)

	stream.EXPECT().Recv().Return(nil, fmt.Errorf("error"))

	response, err := controller.GetBlocksOrdererController(
		blockName,
		client,
	)
	assert.Nil(t, response)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error receiving chunk")
}

func Test_givenValidStream_whenGetBlocksOrdererController_thenReturnConfirmation(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	stream := mocks.NewMockOrdererGrpcServer_GetBlockClient(mockController)

	client.EXPECT().GetBlock(
		context.Background(),
		&protoOrderer.BlockName{Name: blockName},
	).Return(stream, nil)

	block := &protoOrderer.Block{
		FileName: blockName,
		Data:     blockData,
	}
	stream.EXPECT().Recv().Return(block, nil)

	secondBlock := &protoOrderer.Block{
		FileName: blockName,
		Data:     secondBlockData,
	}
	stream.EXPECT().Recv().Return(secondBlock, nil)

	stream.EXPECT().Recv().Return(nil, io.EOF)

	response, err := controller.GetBlocksOrdererController(
		blockName,
		client,
	)
	assert.Nil(t, err)
	assert.NotNil(t, response)

	fileBytes := make([]byte, 0)
	fileBytes = append(fileBytes, blockData...)
	fileBytes = append(fileBytes, secondBlockData...)
	base64 := base64.StdEncoding.EncodeToString(fileBytes)

	assert.Equal(t, base64, response.File)
}
