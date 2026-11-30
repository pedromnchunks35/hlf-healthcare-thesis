package controller

import (
	"fmt"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	protoOrderer "multi-client/protofiles_orderer"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const serviceName = "orderer-one"

const serviceNameTwo = "orderer-two"

func Test_givenErrorGettingServices_whenSendBlocksOrdererController_thenException(t *testing.T) {
	mockController := gomock.NewController(t)

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices("orderer", 0, 1000).Return(nil, fmt.Errorf(""))

	res, err := controller.SendBlocksOrdererController(blockName, serviceName, nil, kubernetesMock, nil)
	assert.Nil(t, res)
	assert.NotNil(t, err)
}

func Test_givenErrorSendingBlock_whenSendBlocksOrdererController_thenException(t *testing.T) {
	mockController := gomock.NewController(t)

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices("orderer", 0, 1000).Return(
		&corev1.ServiceList{
			Items: []corev1.Service{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: serviceName,
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: serviceNameTwo,
					},
				},
			},
		},
		nil,
	)

	clientMock := mocks.NewMockOrdererGrpcServerClient(mockController)

	ordererMethodsMock := mocks.NewMockOrdererMethods(mockController)
	ordererMethodsMock.EXPECT().SendBlock(blockName, []string{serviceNameTwo}, clientMock).Return(nil, fmt.Errorf(""))

	res, err := controller.SendBlocksOrdererController(blockName, serviceName, ordererMethodsMock, kubernetesMock, clientMock)
	assert.NotNil(t, err)
	assert.Nil(t, res)
}

func Test_givenNoError_whenSendBlocksOrdererController_thenCorrectObject(t *testing.T) {
	mockController := gomock.NewController(t)

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices("orderer", 0, 1000).Return(
		&corev1.ServiceList{
			Items: []corev1.Service{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: serviceName,
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: serviceNameTwo,
					},
				},
			},
		},
		nil,
	)

	clientMock := mocks.NewMockOrdererGrpcServerClient(mockController)

	ordererMethodsMock := mocks.NewMockOrdererMethods(mockController)
	ordererMethodsMock.EXPECT().SendBlock(blockName, []string{serviceNameTwo}, clientMock).Return(
		&protoOrderer.Confirmation{
			Status:  1,
			Message: "SUCCESS",
		},
		nil,
	)

	res, err := controller.SendBlocksOrdererController(blockName, serviceName, ordererMethodsMock, kubernetesMock, clientMock)
	assert.NotNil(t, res)
	assert.Nil(t, err)
	assert.Equal(t, res.Confirmation.Message, "SUCCESS")
	assert.Equal(t, res.Confirmation.Status, int(1))
}
