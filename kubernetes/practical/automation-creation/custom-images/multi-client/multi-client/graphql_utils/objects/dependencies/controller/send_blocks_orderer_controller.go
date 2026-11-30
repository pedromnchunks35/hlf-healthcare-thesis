package controller

import (
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

func SendBlocksOrdererController(
	blockName string,
	serviceName string,
	ordererMethodsInterface ordererMethods.OrdererMethods,
	connectionInterface kubernetesConnection.KubernetesConnection,
	client protoOrderer.OrdererGrpcServerClient,
) (
	response *templates.SendBlocksOrdererResponseNonGraphql,
	err error,
) {
	services, err := connectionInterface.GetServices("orderer", 0, 1000)
	if err != nil {
		return nil, err
	}

	serviceNames := getServiceNamesFromServices(services, serviceName)

	confirmation, err := ordererMethodsInterface.SendBlock(blockName, serviceNames, client)
	if err != nil {
		return nil, err
	}

	response = &templates.SendBlocksOrdererResponseNonGraphql{}
	response.Confirmation.Message = confirmation.Message
	response.Confirmation.Status = int(confirmation.Status)
	return response, nil
}

func getServiceNamesFromServices(servicesList *corev1.ServiceList, serviceName string) []string {
	serviceNames := []string{}
	for i := 0; i < len(servicesList.Items); i++ {
		item := servicesList.Items[i].Name
		if strings.Contains(item, "orderer") && item != serviceName {
			serviceNames = append(serviceNames, item)
		}
	}
	return serviceNames
}
