package controller

import (
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"
)

func Test_givenNonStringArguments_whenExecAdminCommandOrdererController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	ordererMethodsInterface := mocks.NewMockOrdererMethods(mockController)

	res, err := controller.ExecAdminCommandOrdererController(
		[]interface{}{1},
		client,
		ordererMethodsInterface,
	)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "block name is not a string")
}

func Test_givenErrorExecAdminCommand_whenExecAdminCommandOrdererController_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	ordererMethodsInterface := mocks.NewMockOrdererMethods(mockController)

	ordererMethodsInterface.EXPECT().ExecAdminCommand(
		[]string{"blockName"},
		client).Return("", fmt.Errorf("error"))

	res, err := controller.ExecAdminCommandOrdererController(
		[]interface{}{"blockName"},
		client,
		ordererMethodsInterface,
	)
	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test_givenSuccessExecAdminCommand_whenExecAdminCommandOrdererController_thenReturnConfirmation(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	client := mocks.NewMockOrdererGrpcServerClient(mockController)
	ordererMethodsInterface := mocks.NewMockOrdererMethods(mockController)

	ordererMethodsInterface.EXPECT().ExecAdminCommand(
		[]string{"blockName"},
		client).Return("Success", nil)

	res, err := controller.ExecAdminCommandOrdererController(
		[]interface{}{"blockName"},
		client,
		ordererMethodsInterface,
	)
	assert.Nil(t, err)
	assert.NotNil(t, res)
}
