package controller

import (
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"
)

func Test_givenNonStringArguments_whenExecAdminCommandPeerController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	client := mocks.NewMockPeerServiceClient(mockController)
	peerMethodsInterface := mocks.NewMockPeerMethods(mockController)

	res, err := controller.ExecAdminCommandPeerController(
		[]interface{}{1},
		peerMethodsInterface,
		client,
	)

	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "block name is not a string")
}

func Test_givenErrorExecAdminCommand_whenExecAdminCommandPeerController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	client := mocks.NewMockPeerServiceClient(mockController)
	peerMethodsInterface := mocks.NewMockPeerMethods(mockController)

	peerMethodsInterface.EXPECT().ExecPeerCommand(
		[]string{"blockName"},
		client).Return("", fmt.Errorf("error"))

	res, err := controller.ExecAdminCommandPeerController(
		[]interface{}{"blockName"},
		peerMethodsInterface,
		client,
	)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test_givenSuccessExecAdminCommand_whenExecAdminCommandPeerController_thenReturnConfirmation(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	client := mocks.NewMockPeerServiceClient(mockController)
	peerMethodsInterface := mocks.NewMockPeerMethods(mockController)

	peerMethodsInterface.EXPECT().ExecPeerCommand(
		[]string{"blockName"},
		client).Return("", nil)

	res, err := controller.ExecAdminCommandPeerController(
		[]interface{}{"blockName"},
		peerMethodsInterface,
		client,
	)

	assert.Nil(t, err)
	assert.NotNil(t, res)
}
