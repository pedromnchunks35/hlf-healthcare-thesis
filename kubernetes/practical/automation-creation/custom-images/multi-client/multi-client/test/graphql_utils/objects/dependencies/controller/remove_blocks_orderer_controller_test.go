package controller

import (
	"fmt"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"

	protoOrderer "multi-client/protofiles_orderer"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

var blockNames = []string{"block-name"}

func Test_givenErrorRemovingBlock_whenRemoveBlocksOrdererController_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	ordererMethodsInterfaceMock := mocks.NewMockOrdererMethods(mockController)
	ordererClientMock := mocks.NewMockOrdererGrpcServerClient(mockController)

	ordererMethodsInterfaceMock.EXPECT().RemoveBlocks(blockNames, ordererClientMock).Return(nil, fmt.Errorf(""))

	res, err := controller.RemoveBlocksOrdererController(blockNames, ordererMethodsInterfaceMock, ordererClientMock)
	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test_givenNoErrorRemovingBlock_whenRemoveBlocksOrdererController_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	ordererMethodsInterfaceMock := mocks.NewMockOrdererMethods(mockController)
	ordererClientMock := mocks.NewMockOrdererGrpcServerClient(mockController)

	ordererMethodsInterfaceMock.EXPECT().RemoveBlocks(blockNames, ordererClientMock).Return(&protoOrderer.Confirmation{
		Message: "SUCCESS",
		Status:  1,
	}, nil)

	res, err := controller.RemoveBlocksOrdererController(blockNames, ordererMethodsInterfaceMock, ordererClientMock)
	assert.NotNil(t, res)
	assert.Equal(t, res.Confirmation.Message, "SUCCESS")
	assert.Equal(t, res.Confirmation.Status, 1)
	assert.Nil(t, err)
}
