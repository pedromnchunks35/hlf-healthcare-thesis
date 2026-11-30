package controller

import (
	"fmt"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"

	protoPeer "multi-client/protofiles_peer"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

var chaincodeNamesFinal = []string{"some-chaincode"}

func Test_givenErrorRemovingChaincodes_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	peerInterfaceMock := mocks.NewMockPeerMethods(mockController)

	clientMock := mocks.NewMockPeerServiceClient(mockController)

	peerInterfaceMock.EXPECT().RemoveChaincodes(chaincodeNamesFinal, clientMock).Return(nil, fmt.Errorf(""))

	res, err := controller.RemoveChaincodesPeerController(
		chaincodeNamesFinal,
		peerInterfaceMock,
		clientMock,
	)

	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test_givenNoErrorRemovingChaincodes_thenReturnResult(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	peerInterfaceMock := mocks.NewMockPeerMethods(mockController)

	clientMock := mocks.NewMockPeerServiceClient(mockController)

	peerInterfaceMock.EXPECT().RemoveChaincodes(chaincodeNamesFinal, clientMock).Return(
		&protoPeer.Confirmation{
			Message: "SUCCESS",
			Status:  int32(1),
		},
		nil,
	)

	res, err := controller.RemoveChaincodesPeerController(chaincodeNamesFinal, peerInterfaceMock, clientMock)
	assert.Nil(t, err)
	assert.NotNil(t, res)
}
