package kubernetesConnection

import (
	"context"
	"fmt"
	"multi-client/kubernetesConnection"
	"multi-client/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/apps/v1"
	coreV1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const errorFetchingNodesMessage = "error when trying to fetch the nodes"

const componentType = "peer"

const size = 10

const errorGettingServicesMessage = "error getting services:"

const errorGettingDeploymentsMessage = "error getting deployments:"

const continueTokenOne = "token-one"

func Test_givenErrorGettingNodes_whenGetNodes_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesCoreV1Mock := mocks.NewMockCoreV1Interface(mockController)

	kubernetesNodeMock := mocks.NewMockNodeInterface(mockController)

	kubernetesNodeMock.EXPECT().List(context.TODO(), metav1.ListOptions{}).Return(nil, fmt.Errorf(""))

	kubernetesCoreV1Mock.EXPECT().Nodes().Return(kubernetesNodeMock)

	kubernetesExternalMock.EXPECT().CoreV1().Return(kubernetesCoreV1Mock)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	res, err := kubernetesConnectionImpl.GetNodes()
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorFetchingNodesMessage)
}

func Test_givenNothing_whenGetNodes_returnCorrectAnswer(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesCoreV1Mock := mocks.NewMockCoreV1Interface(mockController)

	kubernetesNodeMock := mocks.NewMockNodeInterface(mockController)

	kubernetesNodeMock.EXPECT().List(context.TODO(), metav1.ListOptions{}).Return(&coreV1.NodeList{}, nil)

	kubernetesCoreV1Mock.EXPECT().Nodes().Return(kubernetesNodeMock)

	kubernetesExternalMock.EXPECT().CoreV1().Return(kubernetesCoreV1Mock)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	res, err := kubernetesConnectionImpl.GetNodes()
	assert.Nil(t, err)
	assert.NotNil(t, res)
}

func Test_givenInvalidPage_whenGetServices_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	res, err := kubernetesConnectionImpl.GetServices(componentType, -1, 1)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "invalid page")
}

func Test_givenInvalidSize_whenGetServices_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	res, err := kubernetesConnectionImpl.GetServices(componentType, 0, -1)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "invalid page")
}

func Test_givenErrorGettingServices_whenGetServices_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesCoreV1Mock := mocks.NewMockCoreV1Interface(mockController)

	kubernetesServiceInterfaceMock := mocks.NewMockServiceInterface(mockController)

	listOptionsFirstCall := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      "",
	}

	kubernetesExternalMock.EXPECT().CoreV1().Return(kubernetesCoreV1Mock)

	kubernetesCoreV1Mock.EXPECT().Services("").Return(kubernetesServiceInterfaceMock)

	kubernetesServiceInterfaceMock.EXPECT().List(context.TODO(), listOptionsFirstCall).Return(nil, fmt.Errorf(""))

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	res, err := kubernetesConnectionImpl.GetServices(componentType, 0, 1)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGettingServicesMessage)
}

func Test_givenNoErrorAndOneItemPageZero_whenGetServices_thenCorrectResult(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesCoreV1Mock := mocks.NewMockCoreV1Interface(mockController)

	kubernetesServiceInterfaceMock := mocks.NewMockServiceInterface(mockController)

	listOptionsFirstCall := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      "",
	}

	kubernetesExternalMock.EXPECT().CoreV1().Return(kubernetesCoreV1Mock)

	kubernetesCoreV1Mock.EXPECT().Services("").Return(kubernetesServiceInterfaceMock)

	kubernetesServiceInterfaceMock.EXPECT().List(context.TODO(), listOptionsFirstCall).Return(
		&coreV1.ServiceList{
			Items: []coreV1.Service{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: "some-service",
					},
				},
			},
			ListMeta: metav1.ListMeta{
				Continue: continueTokenOne,
			},
		}, nil).Times(1)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	res, err := kubernetesConnectionImpl.GetServices(componentType, 0, 1)
	assert.NotNil(t, res)
	assert.Nil(t, err)
}

func Test_givenNoErrorAndOneItemPageTwo_whenGetServices_thenCorrectResult(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesCoreV1Mock := mocks.NewMockCoreV1Interface(mockController)

	kubernetesServiceInterfaceMock := mocks.NewMockServiceInterface(mockController)

	listOptionsFirstCall := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      "",
	}

	kubernetesExternalMock.EXPECT().CoreV1().Return(kubernetesCoreV1Mock).Times(2)

	kubernetesCoreV1Mock.EXPECT().Services("").Return(kubernetesServiceInterfaceMock).Times(2)

	kubernetesServiceInterfaceMock.EXPECT().List(context.TODO(), listOptionsFirstCall).Return(
		&coreV1.ServiceList{
			Items: []coreV1.Service{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: "some-service",
					},
				},
			},
			ListMeta: metav1.ListMeta{
				Continue: continueTokenOne,
			},
		}, nil).Times(1)

	listOptionsSecondCall := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      continueTokenOne,
	}

	kubernetesServiceInterfaceMock.EXPECT().List(context.TODO(), listOptionsSecondCall).Return(
		&coreV1.ServiceList{
			Items: []coreV1.Service{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: "some-service-2",
					},
				},
			},
			ListMeta: metav1.ListMeta{
				Continue: continueTokenOne,
			},
		}, nil).Times(1)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	res, err := kubernetesConnectionImpl.GetServices(componentType, 1, 1)
	assert.NotNil(t, res)
	assert.Nil(t, err)
}

func Test_givenInvalidPage_whenGetDeployments_thenThrowexception(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	deployments, err := kubernetesConnectionImpl.GetDeployments(componentType, -1, 0)
	assert.Nil(t, deployments)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "invalid page")
}

func Test_givenInvalidSize_whenGetDeployments_thenThrowException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	deployments, err := kubernetesConnectionImpl.GetDeployments(componentType, 0, -1)
	assert.Nil(t, deployments)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "invalid page")
}

func Test_givenErrorGettingDeployments_whenGetDeployments_thenThrowException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	appsV1InterfaceMock := mocks.NewMockAppsV1Interface(mockController)

	deploymentInterface := mocks.NewMockDeploymentInterface(mockController)

	kubernetesExternalMock.EXPECT().AppsV1().Return(appsV1InterfaceMock)

	appsV1InterfaceMock.EXPECT().Deployments("").Return(deploymentInterface)

	firstCallListOptions := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      "",
	}

	deploymentInterface.EXPECT().List(context.Background(), firstCallListOptions).Return(nil, fmt.Errorf(""))

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	deployments, err := kubernetesConnectionImpl.GetDeployments(componentType, 0, 1)
	assert.Nil(t, deployments)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGettingDeploymentsMessage)
}

func Test_givenDeploymentsFirstPageSizeOne_whenGetDeployments_thenReturn(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	appsV1InterfaceMock := mocks.NewMockAppsV1Interface(mockController)

	deploymentInterface := mocks.NewMockDeploymentInterface(mockController)

	kubernetesExternalMock.EXPECT().AppsV1().Return(appsV1InterfaceMock)

	appsV1InterfaceMock.EXPECT().Deployments("").Return(deploymentInterface)

	firstCallListOptions := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      "",
	}

	firstResult := &v1.DeploymentList{}

	deploymentInterface.EXPECT().List(context.Background(), firstCallListOptions).Return(firstResult, nil)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	deployments, err := kubernetesConnectionImpl.GetDeployments(componentType, 0, 1)
	assert.Nil(t, err)
	assert.NotNil(t, deployments)
	assert.Equal(t, deployments, firstResult)
}

func Test_givenDeploymentsSecondPageSizeOne_whenGetDeployments_thenReturn(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesExternalMock := mocks.NewMockInterface(mockController)

	appsV1InterfaceMock := mocks.NewMockAppsV1Interface(mockController)

	deploymentInterface := mocks.NewMockDeploymentInterface(mockController)

	kubernetesExternalMock.EXPECT().AppsV1().Return(appsV1InterfaceMock).Times(2)

	appsV1InterfaceMock.EXPECT().Deployments("").Return(deploymentInterface).Times(2)

	firstCallListOptions := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      "",
	}

	firstResult := &v1.DeploymentList{
		ListMeta: metav1.ListMeta{
			Continue: continueTokenOne,
		},
	}

	deploymentInterface.EXPECT().List(context.Background(), firstCallListOptions).Return(firstResult, nil).Times(1)

	secondCallListOptions := metav1.ListOptions{
		LabelSelector: componentType,
		Limit:         int64(1),
		Continue:      continueTokenOne,
	}

	secondResult := &v1.DeploymentList{
		Items: []v1.Deployment{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "some-name",
				},
			},
		},
	}

	deploymentInterface.EXPECT().List(context.Background(), secondCallListOptions).Return(secondResult, nil).Times(1)

	kubernetesConnectionImpl := &kubernetesConnection.KubernetesConnectionImpl{
		Client: kubernetesExternalMock,
	}

	deployments, err := kubernetesConnectionImpl.GetDeployments(componentType, 1, 1)
	assert.Nil(t, err)
	assert.NotNil(t, deployments)
	assert.Equal(t, deployments, secondResult)
}
