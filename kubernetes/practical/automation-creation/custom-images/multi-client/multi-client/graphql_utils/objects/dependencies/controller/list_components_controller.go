package controller

import (
	"fmt"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"
)

func ListComponentsController(
	componentType string,
	page int,
	size int,
	connectionInterface kubernetesConnection.KubernetesConnection,
) (
	response *templates.ListComponentsResponseNonGraphql,
	err error,
) {
	services, err := connectionInterface.GetServices(fmt.Sprintf("type-component=%s", componentType), page, size)
	if err != nil {
		return nil, fmt.Errorf("error getting the services %v", err)
	}

	ips := []string{}
	for i := 0; i < len(services.Items); i++ {
		ips = append(ips, services.Items[i].Name)
	}
	return &templates.ListComponentsResponseNonGraphql{Services: ips}, nil
}
