package controller

import (
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"
)

func Test_givenErrorInListChaincodePeers_whenListChaincodes_thenReturnConfirmation(t *testing.T) {
	mocksController := gomock.NewController(t)
	defer mocksController.Finish()
	client := mocks.NewMockPeerServiceClient(mocksController)
	peerMethodsInterface := mocks.NewMockPeerMethods(mocksController)

	peerMethodsInterface.EXPECT().ListChaincodes(client).Return(nil, fmt.Errorf("error"))

	response, err := controller.ListChaincodesPeerController(
		peerMethodsInterface,
		client,
	)
	assert.Nil(t, response)
	assert.NotNil(t, err)
}

func Test_givenSuccessInListChaincodePeers_whenListChaincodes_thenReturnConfirmation(t *testing.T) {
	mocksController := gomock.NewController(t)
	defer mocksController.Finish()
	client := mocks.NewMockPeerServiceClient(mocksController)
	peerMethodsInterface := mocks.NewMockPeerMethods(mocksController)

	peerMethodsInterface.EXPECT().ListChaincodes(client).Return([]string{"cc1", "cc2"}, nil)

	response, err := controller.ListChaincodesPeerController(
		peerMethodsInterface,
		client,
	)
	assert.Nil(t, err)
	assert.NotNil(t, response)
}
