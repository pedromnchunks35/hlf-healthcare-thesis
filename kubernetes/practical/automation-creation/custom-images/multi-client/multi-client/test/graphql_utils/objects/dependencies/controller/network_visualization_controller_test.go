package controller

import (
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	v1Apps "k8s.io/api/apps/v1"
	v1Core "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"
)

const (
	errorGettingKubernetesNodesMessage          = "error getting the nodes:"
	errorGettingPeerDeploymentsMessage          = "error getting the peer deployments for node with name"
	errorGettingLedgerFromPeerDeploymentMessage = "error getting ledger from peer deployment"
	errorNoLedgerFoundFromPeerDeploymentMessage = "no ledger found from peer deployment"
	errorGettingOrdererDeploymentsMessage       = "error getting the orderer deployments for node with name"
	perComponentDeploymentQuery                 = "type-component=%s,machine=%v"
	nodeName                                    = "node1"
	peerDeploymentName                          = "peer-deployment"
	labelsLedgerKey                             = "ledger"
	labelsLedgerValue                           = "ledger1"
	ordererDeploymentName                       = "orderer-deployment"
	ledgerDeploymentName                        = "ledger-deployment"
)

func Test_givenErrorInGettingAllNodesWithinKubernetesCluster_thenShouldReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	mockKubernetesClient.EXPECT().GetNodes().Return(nil, fmt.Errorf("error"))

	networkVisualization, err := controller.NetworkVisualizationController(mockKubernetesClient)
	assert.Nil(t, networkVisualization)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGettingKubernetesNodesMessage)
}

func Test_givenErrorInGettingPeerDeploymentsFromNode_thenShouldReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	node := v1Core.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: "node1",
		},
	}
	nodesList := v1Core.NodeList{
		Items: []v1Core.Node{
			node,
		},
	}
	mockKubernetesClient.EXPECT().GetNodes().Return(&nodesList, nil)

	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "peer", node.Name), 0, 10000).Return(nil, fmt.Errorf("error"))
	networkVisualization, err := controller.NetworkVisualizationController(mockKubernetesClient)
	assert.Nil(t, networkVisualization)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGettingPeerDeploymentsMessage)
}

func Test_givenErrorInGettingLedgerFromPeerDeployment_thenShouldReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	node := v1Core.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: nodeName,
		},
	}
	nodesList := v1Core.NodeList{
		Items: []v1Core.Node{
			node,
		},
	}
	mockKubernetesClient.EXPECT().GetNodes().Return(&nodesList, nil)

	peerDeployment := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: peerDeploymentName,
			Labels: map[string]string{
				labelsLedgerKey: labelsLedgerValue,
			},
		},
	}
	peerDeploymentList := v1Apps.DeploymentList{
		Items: []v1Apps.Deployment{
			peerDeployment,
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "peer", nodeName), 0, 10000).Return(&peerDeploymentList, nil)

	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf("name-component=%v", peerDeployment.Labels["ledger"]), 0, 10000).Return(nil, fmt.Errorf("error"))

	networkVisualization, err := controller.NetworkVisualizationController(mockKubernetesClient)
	assert.Nil(t, networkVisualization)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGettingLedgerFromPeerDeploymentMessage)
}

func Test_givenPeerDeploymentWithoutLedger_thenShouldReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	node := v1Core.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: nodeName,
		},
	}
	nodesList := v1Core.NodeList{
		Items: []v1Core.Node{
			node,
		},
	}
	mockKubernetesClient.EXPECT().GetNodes().Return(&nodesList, nil)

	peerDeployment := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: peerDeploymentName,
			Labels: map[string]string{
				labelsLedgerKey: labelsLedgerValue,
			},
		},
	}
	peerDeploymentList := v1Apps.DeploymentList{
		Items: []v1Apps.Deployment{
			peerDeployment,
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "peer", nodeName), 0, 10000).Return(&peerDeploymentList, nil)

	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf("name-component=%v", peerDeployment.Labels["ledger"]), 0, 10000).Return(&v1Apps.DeploymentList{}, nil)

	networkVisualization, err := controller.NetworkVisualizationController(mockKubernetesClient)
	assert.Nil(t, networkVisualization)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorNoLedgerFoundFromPeerDeploymentMessage)
}

func Test_givenErrorInGettingOrdererDeploymentsFromNode_thenShouldReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	node := v1Core.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: nodeName,
		},
	}
	nodesList := v1Core.NodeList{
		Items: []v1Core.Node{
			node,
		},
	}
	mockKubernetesClient.EXPECT().GetNodes().Return(&nodesList, nil)

	peerDeployment := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: peerDeploymentName,
			Labels: map[string]string{
				labelsLedgerKey: labelsLedgerValue,
			},
		},
	}
	peerDeploymentList := v1Apps.DeploymentList{
		Items: []v1Apps.Deployment{
			peerDeployment,
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "peer", nodeName), 0, 10000).Return(&peerDeploymentList, nil)

	ledgerDeployment := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: ledgerDeploymentName,
		},
	}
	ledgerDeploymentList := v1Apps.DeploymentList{
		Items: []v1Apps.Deployment{
			ledgerDeployment,
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf("name-component=%v", peerDeployment.Labels["ledger"]), 0, 10000).Return(&ledgerDeploymentList, nil)

	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "orderer", nodeName), 0, 10000).Return(nil, fmt.Errorf("error"))

	networkVisualization, err := controller.NetworkVisualizationController(mockKubernetesClient)
	assert.Nil(t, networkVisualization)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGettingOrdererDeploymentsMessage)
}

func Test_givenNoErrorAndMultiplePeersAndOrderers_thenShouldReturnNetworkVisualization(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	node := v1Core.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: nodeName,
		},
	}
	nodesList := v1Core.NodeList{
		Items: []v1Core.Node{
			node,
		},
	}
	mockKubernetesClient.EXPECT().GetNodes().Return(&nodesList, nil)

	peerDeployment := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: peerDeploymentName,
			Labels: map[string]string{
				labelsLedgerKey: labelsLedgerValue,
			},
		},
	}

	peerDeployment2 := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: peerDeploymentName,
			Labels: map[string]string{
				labelsLedgerKey: labelsLedgerValue,
			},
		},
	}

	peerDeployment3 := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: peerDeploymentName,
			Labels: map[string]string{
				labelsLedgerKey: labelsLedgerValue,
			},
		},
	}
	peerDeploymentList := v1Apps.DeploymentList{
		Items: []v1Apps.Deployment{
			peerDeployment,
			peerDeployment2,
			peerDeployment3,
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "peer", nodeName), 0, 10000).Return(&peerDeploymentList, nil)

	ledgerDeployment := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: ledgerDeploymentName,
		},
	}
	ledgerDeploymentList := v1Apps.DeploymentList{
		Items: []v1Apps.Deployment{
			ledgerDeployment,
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf("name-component=%v", peerDeployment.Labels["ledger"]), 0, 10000).Return(&ledgerDeploymentList, nil).Times(3)

	ordererDeployment := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: ordererDeploymentName,
		},
	}
	ordererDeployment2 := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: ordererDeploymentName,
		},
	}
	ordererDeployment3 := v1Apps.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: ordererDeploymentName,
		},
	}
	ordererDeploymentList := v1Apps.DeploymentList{
		Items: []v1Apps.Deployment{
			ordererDeployment,
			ordererDeployment2,
			ordererDeployment3,
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "orderer", nodeName), 0, 10000).Return(&ordererDeploymentList, nil)

	networkVisualization, err := controller.NetworkVisualizationController(mockKubernetesClient)
	assert.NotNil(t, networkVisualization)
	assert.Nil(t, err)

	response := networkVisualization.Response
	assert.Len(t, response, 1)

	visualization := response[0]
	assert.Lenf(t, visualization.Peers, 3, "expected 3 peer nodes")
	assert.Lenf(t, visualization.Orderers, 3, "expected 3 orderer nodes")

	assert.Equal(t, visualization.MachineName, nodeName)
	assert.Equal(t, visualization.Index, 0)
}
