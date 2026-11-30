package main

import (
	"fmt"
	"multi-client/graphql_utils"
	"multi-client/kubernetesConnection"
	"os"
)

func main() {
	err := kubernetesConnection.MainKubernetesObj.CreateConnection()
	if err != nil {
		fmt.Printf("Error creating a connection in the main object %v", err)
		os.Exit(1)
	}
	graphql_utils.StartGraphqlServer()
}
