package controller

import (
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"
)

func Test_givenErrorOnListStrings_whenListBlocks_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	ordererMethodsInterface := mocks.NewMockOrdererMethods(mockController)

	ordererMethodsInterface.EXPECT().ListBlocks(client).Return(nil, fmt.Errorf("error"))

	response, err := controller.ListBlocksOrdererController(
		ordererMethodsInterface,
		client,
	)
	assert.Nil(t, response)
	assert.NotNil(t, err)
}

func Test_givenSuccessOnListStrings_whenListBlocks_thenReturnConfirmation(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	ordererMethodsInterface := mocks.NewMockOrdererMethods(mockController)

	ordererMethodsInterface.EXPECT().ListBlocks(client).Return([]string{"block1", "block2"}, nil)

	response, err := controller.ListBlocksOrdererController(
		ordererMethodsInterface,
		client,
	)
	assert.Nil(t, err)
	assert.NotNil(t, response)
}
