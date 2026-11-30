package controller

import (
	"fmt"
	v1Apps "k8s.io/api/apps/v1"
	v1Core "k8s.io/api/core/v1"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"
)

const (
	errorGettingKubernetesNodesMessage          = "error getting the nodes: %v"
	errorGettingPeerDeploymentsMessage          = "error getting the peer deployments for node with name %v"
	errorGettingLedgerFromPeerDeploymentMessage = "error getting ledger from peer deployment %v"
	errorNoLedgerFoundFromPeerDeploymentMessage = "no ledger found from peer deployment %v"
	errorGettingOrdererDeploymentsMessage       = "error getting the orderer deployments for node with name %v"
	perComponentDeploymentQuery                 = "type-component=%s,machine=%v"
)

func NetworkVisualizationController(
	connectionInterface kubernetesConnection.KubernetesConnection,
) (
	networkVisualizationFinalObject *templates.NetworkVisualizationResponseNonGraphql,
	err error,
) {
	nodes, err := getAllNodesWithinKubernetesCluster(connectionInterface)
	if err != nil {
		return nil, err
	}

	networkHyperLedgerComponentsVisualization, err := getOrderersAndPeersInformationFromEachNode(nodes, connectionInterface)
	if err != nil {
		return nil, err
	}

	networkVisualizationFinalObject = &templates.NetworkVisualizationResponseNonGraphql{
		Response: networkHyperLedgerComponentsVisualization,
	}

	return networkVisualizationFinalObject, nil
}

func getOrderersAndPeersInformationFromEachNode(nodes *v1Core.NodeList, connectionInterface kubernetesConnection.KubernetesConnection) ([]templates.SingleVisualization, error) {
	networkHyperLedgerComponentsVisualization := make([]templates.SingleVisualization, 0)

	nodesSlice := nodes.Items
	for i := 0; i < len(nodesSlice); i++ {
		node := nodesSlice[i]

		peersFromNodeInformation, err := getPeersInformationFromNode(node, connectionInterface)
		if err != nil {
			return nil, err
		}

		orderersFromNodeInformation, err := getOrderersInformationFromNode(node, connectionInterface)
		if err != nil {
			return nil, err
		}

		nodeComponentsVisualization := &templates.SingleVisualization{
			MachineName: node.Name,
			Index:       i,
			Orderers:    orderersFromNodeInformation,
			Peers:       peersFromNodeInformation,
		}
		networkHyperLedgerComponentsVisualization = append(networkHyperLedgerComponentsVisualization, *nodeComponentsVisualization)
	}

	return networkHyperLedgerComponentsVisualization, nil
}

func getOrderersInformationFromNode(node v1Core.Node, connectionInterface kubernetesConnection.KubernetesConnection) ([]templates.SingleOrderer, error) {
	ordererDeployments, err := getOrdererDeploymentsFromNode(node, connectionInterface)
	if err != nil {
		return nil, err
	}

	return getOrderersInformationFromOrdererDeployments(ordererDeployments)
}

func getOrderersInformationFromOrdererDeployments(ordererDeployments *v1Apps.DeploymentList) ([]templates.SingleOrderer, error) {
	ordererDeploymentsSlice := ordererDeployments.Items

	orderersFromNodeInformation := make([]templates.SingleOrderer, 0)
	for i := 0; i < len(ordererDeploymentsSlice); i++ {
		ordererDeployment := ordererDeploymentsSlice[i]
		ordererFromNodeInformation := &templates.SingleOrderer{
			OrdererName: ordererDeployment.Name,
		}
		orderersFromNodeInformation = append(orderersFromNodeInformation, *ordererFromNodeInformation)
	}

	return orderersFromNodeInformation, nil
}

func getOrdererDeploymentsFromNode(node v1Core.Node, connectionInterface kubernetesConnection.KubernetesConnection) (*v1Apps.DeploymentList, error) {
	ordererDeployments, err := connectionInterface.GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "orderer", node.Name), 0, 10000)
	if err != nil {
		return nil, fmt.Errorf(errorGettingOrdererDeploymentsMessage, node.Name)
	}
	return ordererDeployments, nil
}

func getPeersInformationFromNode(node v1Core.Node, connectionInterface kubernetesConnection.KubernetesConnection) ([]templates.SinglePeer, error) {
	peerDeployments, err := getPeerDeploymentsFromNode(node, connectionInterface)
	if err != nil {
		return nil, err
	}
	return getPeersInformationFromPeerDeployments(peerDeployments, connectionInterface)
}

func getPeersInformationFromPeerDeployments(peerDeployments *v1Apps.DeploymentList, connectionInterface kubernetesConnection.KubernetesConnection) ([]templates.SinglePeer, error) {
	peerDeploymentsSlice := peerDeployments.Items

	peersFromNodeInformation := make([]templates.SinglePeer, 0)
	for i := 0; i < len(peerDeploymentsSlice); i++ {
		peerDeployment := peerDeploymentsSlice[i]

		peerInformation := &templates.SinglePeer{}

		peerLedger, err := getLedgerDeploymentFromPeerDeployment(peerDeployment, connectionInterface)
		if err != nil {
			return nil, err
		}

		peerInformation.PeerName = peerDeployment.Name
		peerInformation.CouchName = peerLedger.Name

		peersFromNodeInformation = append(peersFromNodeInformation, *peerInformation)
	}

	return peersFromNodeInformation, nil
}

func getLedgerDeploymentFromPeerDeployment(peerDeployment v1Apps.Deployment, connectionInterface kubernetesConnection.KubernetesConnection) (*v1Apps.Deployment, error) {
	ledgerList, err := connectionInterface.GetDeployments(fmt.Sprintf("name-component=%v", peerDeployment.Labels["ledger"]), 0, 10000)
	if err != nil {
		return nil, fmt.Errorf(errorGettingLedgerFromPeerDeploymentMessage, peerDeployment.Name)
	}
	if len(ledgerList.Items) == 0 {
		return nil, fmt.Errorf(errorNoLedgerFoundFromPeerDeploymentMessage, peerDeployment.Name)
	}
	return &ledgerList.Items[0], nil
}

func getPeerDeploymentsFromNode(node v1Core.Node, connectionInterface kubernetesConnection.KubernetesConnection) (*v1Apps.DeploymentList, error) {
	nodeName := node.Name
	peers, err := connectionInterface.GetDeployments(fmt.Sprintf(perComponentDeploymentQuery, "peer", nodeName), 0, 10000)
	if err != nil {
		return nil, fmt.Errorf(errorGettingPeerDeploymentsMessage, nodeName)
	}
	return peers, nil
}

func getAllNodesWithinKubernetesCluster(connectionInterface kubernetesConnection.KubernetesConnection) (*v1Core.NodeList, error) {
	nodes, err := connectionInterface.GetNodes()
	if err != nil {
		return nil, fmt.Errorf(errorGettingKubernetesNodesMessage, err)
	}
	return nodes, nil
}
