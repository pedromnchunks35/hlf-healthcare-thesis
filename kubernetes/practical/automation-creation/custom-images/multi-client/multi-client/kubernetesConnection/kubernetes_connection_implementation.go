package kubernetesConnection

import (
	"context"
	"fmt"

	v1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

const errorFetchingNodesMessage = "error when trying to fetch the nodes %v"

const errorGettingServicesMessage = "error getting services: %v"

const errorGettingDeploymentsMessage = "error getting deployments: %v"

const invalidPageMessage = "invalid page (%d) or size (%d)"

type KubernetesConnectionImpl struct {
	Client kubernetes.Interface
}

func (kubernetesConnection *KubernetesConnectionImpl) CreateConnection() error {
	config, err := rest.InClusterConfig()
	if err != nil {
		return fmt.Errorf("error getting the inside cluster config %v", err)
	}

	clientSet, err := kubernetes.NewForConfig(config)
	if err != nil {
		return fmt.Errorf("error creating the clientSet")
	}

	kubernetesConnection.Client = clientSet
	return nil
}

func (kubernetesConnection *KubernetesConnectionImpl) GetServices(componentType string, page int, size int) (*corev1.ServiceList, error) {
	return getServicesPaginated(componentType, page, size, kubernetesConnection)
}

func (kubernetesConnection *KubernetesConnectionImpl) GetDeployments(componentType string, page int, size int) (*v1.DeploymentList, error) {
	return getDeploymentsPaginated(componentType, page, size, kubernetesConnection)
}

func (kubernetesConnection *KubernetesConnectionImpl) GetNodes() (*corev1.NodeList, error) {
	nodes, err := kubernetesConnection.Client.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf(errorFetchingNodesMessage, err)
	}

	return nodes, nil
}

func getDeploymentsPaginated(componentType string, page int, size int, kubeConn *KubernetesConnectionImpl) (*v1.DeploymentList, error) {
	if page < 0 || size <= 0 {
		return nil, fmt.Errorf(invalidPageMessage, page, size)
	}
	continueToken := ""
	var deployments *v1.DeploymentList
	var err error

	for i := 0; i <= page; i++ {
		listOptions := metav1.ListOptions{
			LabelSelector: componentType,
			Limit:         int64(size),
			Continue:      continueToken,
		}
		deployments, err = kubeConn.Client.AppsV1().Deployments("").List(context.Background(), listOptions)
		if err != nil {
			return nil, fmt.Errorf(errorGettingDeploymentsMessage, err)
		}

		continueToken = deployments.Continue
		if continueToken == "" && i < page {
			return &v1.DeploymentList{}, nil
		}
	}

	if deployments == nil {
		return &v1.DeploymentList{}, nil
	}

	return deployments, nil
}

func getServicesPaginated(componentType string, page int, size int, kubeConn *KubernetesConnectionImpl) (*corev1.ServiceList, error) {
	if page < 0 || size <= 0 {
		return nil, fmt.Errorf(invalidPageMessage, page, size)
	}

	continueToken := ""
	var services *corev1.ServiceList
	var err error

	for i := 0; i <= page; i++ {
		listOptions := metav1.ListOptions{
			LabelSelector: componentType,
			Limit:         int64(size),
			Continue:      continueToken,
		}

		services, err = kubeConn.Client.CoreV1().Services("").List(context.TODO(), listOptions)
		if err != nil {
			return nil, fmt.Errorf(errorGettingServicesMessage, err)
		}

		// Advance continue token
		continueToken = services.Continue

		// If we run out of pages before reaching the target
		if continueToken == "" && i < page {
			return &corev1.ServiceList{}, nil
		}
	}

	if services == nil {
		return &corev1.ServiceList{}, nil
	}

	// Return only the target page (last one fetched)
	return services, nil
}
