package controller

import (
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"multi-client/protofiles_orderer"
	"testing"
)

const fileName = "fileName"
const channelName = "channelName"

var byteArray = []byte("byteArray")

func Test_givenSuccessBlockCreation_whenCreateBlocksOrdererController_thenReturnConfirmation(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	ordererMethodsInterface := mocks.NewMockOrdererMethods(mockController)

	ordererMethodsInterface.EXPECT().CreateBlock(
		byteArray,
		fileName,
		channelName,
		client).Return(&protofiles_orderer.Confirmation{Message: "Success", Status: 1}, nil)

	res, err := controller.CreateBlocksOrdererController(
		fileName,
		channelName,
		byteArray,
		client,
		ordererMethodsInterface)

	assert.Nil(t, err)
	assert.NotNil(t, res)
}

func Test_givenErrorBlockCreation_whenCreateBlocksOrdererController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	ordererMethodsInterface := mocks.NewMockOrdererMethods(mockController)

	ordererMethodsInterface.EXPECT().CreateBlock(
		byteArray,
		fileName,
		channelName,
		client).Return(nil, fmt.Errorf("error"))

	res, err := controller.CreateBlocksOrdererController(
		fileName,
		channelName,
		byteArray,
		client,
		ordererMethodsInterface)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}
