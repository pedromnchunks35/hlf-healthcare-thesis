package kubernetesConnection

import (
	v1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

type KubernetesConnection interface {
	CreateConnection() error
	GetServices(componentType string, page int, size int) (*corev1.ServiceList, error)
	GetDeployments(componentType string, page int, size int) (*v1.DeploymentList, error)
	GetNodes() (*corev1.NodeList, error)
}
