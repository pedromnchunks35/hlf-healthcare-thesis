package controller

import (
	"fmt"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"
)

const errorQueryingServicesMessage = "something went wrong querying the services: %v"

func ResourcesController(
	page int,
	size int,
	connectionInterface kubernetesConnection.KubernetesConnection,
) (
	response *templates.ResourcesResponseNonGraphql,
	err error,
) {
	resourceArr := []templates.SingleResource{}

	services, err := connectionInterface.GetServices("", page, size)
	if err != nil {
		return nil, fmt.Errorf(errorQueryingServicesMessage, err)
	}

	for i := 0; i < len(services.Items); i++ {
		item := services.Items[i]
		singleResource := &templates.SingleResource{
			ServiceType: string(item.Spec.Type),
			ServiceName: string(item.Name),
			Selector:    string(item.Spec.Selector["service"]),
			IpAddress:   string(item.Spec.ClusterIP),
		}
		resourceArr = append(resourceArr, *singleResource)
	}

	response = &templates.ResourcesResponseNonGraphql{
		Response: resourceArr,
	}
	return response, nil
}
