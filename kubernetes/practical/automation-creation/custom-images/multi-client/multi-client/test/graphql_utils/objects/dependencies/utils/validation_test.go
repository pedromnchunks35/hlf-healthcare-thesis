package utils

import (
	"multi-client/graphql_utils/objects/dependencies/utils"
	"testing"

	"github.com/graphql-go/graphql"
	"github.com/stretchr/testify/assert"
)

const base64 = "dGVzdF9mb3JfbWU="
const base64String = "test_for_me"

const fileName = "fileName"

const channelName = "channelName"

const serviceName = "serviceName"

var arguments = []interface{}{"arg1", "arg2"}

const blockName = "blockName"

const componentType = "componentType"

const size = 10
const page = 1

var blockNames = []interface{}{blockName}

const chaincodeName = "chaincodeName"

var chaincodeNames = []interface{}{chaincodeName}

func Test_givenNoFileArgWhenCreateBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, _, _, err := utils.CreateBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error getting the string base64 from file", err.Error())
}

func Test_givenNoFileNameArgWhenCreateBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file": "string",
		},
	}
	_, _, _, _, err := utils.CreateBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the file name to string", err.Error())
}

func Test_givenNoChannelNameArgWhenCreateBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file":      base64,
			"file_name": fileName,
		},
	}
	_, _, _, _, err := utils.CreateBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the channel name to string", err.Error())
}

func Test_givenNoServiceNameArgWhenCreateBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file":         base64,
			"file_name":    fileName,
			"channel_name": channelName,
		},
	}
	_, _, _, _, err := utils.CreateBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenBadBase64AndEveryField_WhenCreateBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file":         "string",
			"file_name":    fileName,
			"channel_name": channelName,
			"service_name": serviceName,
		},
	}
	_, _, _, _, err := utils.CreateBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "decoding of the base64 went wrong")
}

func Test_givenEveryFieldAndValidBase64_WhenCreateBlocksOrdererValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file":         base64,
			"file_name":    fileName,
			"channel_name": channelName,
			"service_name": serviceName,
		},
	}
	fileNameResult, channelNameResult, serviceNameResult, byteArr, err := utils.CreateBlocksOrdererValidation(p)
	assert.Equal(t, fileName, fileNameResult)
	assert.Equal(t, channelName, channelNameResult)
	assert.Equal(t, serviceName, serviceNameResult)
	assert.Nil(t, err)
	assert.Equal(t, base64String, string(byteArr))
}

func Test_givenNoServiceName_whenExecAdminCommandOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, err := utils.ExecAdminCommandOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting service_name to string", err.Error())
}

func Test_givenNoArguments_whenExecAdminCommandOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
		},
	}
	_, _, err := utils.ExecAdminCommandOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "block_names argument is not a []string", err.Error())
}

func Test_givenEveryField_whenExecAdminCommandOrdererValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
			"arguments":    arguments,
		},
	}
	serviceNameResult, argumentsResult, err := utils.ExecAdminCommandOrdererValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, serviceName, serviceNameResult)
	assert.Equal(t, argumentsResult, arguments)
}

func Test_givenNoServiceName_whenExecAdminCommandPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, err := utils.ExecAdminCommandPeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenNoArguments_whenExecAdminCommandPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
		},
	}
	_, _, err := utils.ExecAdminCommandPeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "block_names argument is not a []string", err.Error())
}

func Test_givenEveryField_whenExecAdminCommandPeerValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
			"arguments":    arguments,
		},
	}
	serviceNameResult, argumentsResult, err := utils.ExecAdminCommandPeerValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, serviceName, serviceNameResult)
	assert.Equal(t, argumentsResult, arguments)
}

func Test_givenNoBlockName_whenGetBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, err := utils.GetBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the block name to string", err.Error())
}

func Test_givenNoServiceName_whenGetBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"block_name": blockName,
		},
	}
	_, _, err := utils.GetBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenEveryField_whenGetBlocksOrdererValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"block_name":   blockName,
			"service_name": serviceName,
		},
	}
	blockNameResult, serviceNameResult, err := utils.GetBlocksOrdererValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, blockName, blockNameResult)
	assert.Equal(t, serviceName, serviceNameResult)
}

func Test_givenNoServiceName_whenListBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, err := utils.ListBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenEveryField_whenListBlocksOrdererValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
		},
	}
	serviceNameResult, err := utils.ListBlocksOrdererValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, serviceName, serviceNameResult)
}

func Test_givenNoServiceName_whenListChaincodesPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, err := utils.ListChaincodesPeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenEveryField_whenListChaincodesPeerValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
		},
	}
	serviceNameResult, err := utils.ListChaincodesPeerValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, serviceName, serviceNameResult)
}

func Test_givenNoComponentType_whenListComponentsValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, _, err := utils.ListComponentsValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "please provide a valid component type", err.Error())
}

func Test_givenNoPage_whenListComponentsValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"component_type": componentType,
		},
	}
	_, _, _, err := utils.ListComponentsValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "please provide a valid component page", err.Error())
}

func Test_givenNoSize_whenListComponentsValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"component_type": componentType,
			"page":           page,
		},
	}
	_, _, _, err := utils.ListComponentsValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "please provide a valid component size", err.Error())
}

func Test_givenEveryField_whenListComponentsValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"component_type": componentType,
			"page":           page,
			"size":           size,
		},
	}
	componentTypeResult, pageResult, sizeResult, err := utils.ListComponentsValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, componentType, componentTypeResult)
	assert.Equal(t, page, pageResult)
	assert.Equal(t, size, sizeResult)
}

func Test_givenNoBlockName_whenRemoveBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, err := utils.RemoveBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "block_names argument not found", err.Error())
}

func Test_givenNoServiceName_whenRemoveBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"block_names": "",
		},
	}
	_, _, err := utils.RemoveBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "block_names argument is not a []string", err.Error())
}

func Test_givenEveryField_whenRemoveBlocksOrdererValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
			"block_names":  blockNames,
		},
	}
	serviceNameResult, blockNamesResult, err := utils.RemoveBlocksOrdererValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, serviceName, serviceNameResult)
	assert.Equal(t, blockName, blockNamesResult[0])
}

func Test_givenNoServiceName_whenRemoveChaincodesPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, err := utils.RemoveChaincodesPeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenNoChaincodeName_whenRemoveChaincodesPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name": serviceName,
		},
	}
	_, _, err := utils.RemoveChaincodesPeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "block_names argument is not a []string", err.Error())
}

func Test_givenEveryField_whenRemoveChaincodesPeerValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"service_name":    serviceName,
			"chaincodes_name": chaincodeNames,
		},
	}
	serviceNameResult, chaincodeNamesResult, err := utils.RemoveChaincodesPeerValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, serviceName, serviceNameResult)
	assert.Equal(t, chaincodeName, chaincodeNamesResult[0])
}

func Test_givenNoPage_whenResourcesValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, err := utils.ResourcesValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "please provide a valid component page", err.Error())
}

func Test_givenNoSize_whenResourcesValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"page": page,
		},
	}
	_, _, err := utils.ResourcesValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "please provide a valid component size", err.Error())
}

func Test_givenEveryField_whenResourcesValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"page": page,
			"size": size,
		},
	}
	pageResult, sizeResult, err := utils.ResourcesValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, page, pageResult)
	assert.Equal(t, size, sizeResult)
}

func Test_givenNoBlockName_whenSendBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, err := utils.SendBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the block name to string", err.Error())
}

func Test_givenNoServiceName_whenSendBlocksOrdererValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"block_name": blockName,
		},
	}
	_, _, err := utils.SendBlocksOrdererValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenEveryField_whenSendBlocksOrdererValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"block_name":   blockName,
			"service_name": serviceName,
		},
	}
	blockNameResult, serviceNameResult, err := utils.SendBlocksOrdererValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, blockName, blockNameResult)
	assert.Equal(t, serviceName, serviceNameResult)
}

func Test_givenNoBase64_whenSendChaincodesPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{},
	}
	_, _, _, err := utils.SendChaincodePeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the file name to string", err.Error())
}

func Test_givenNoFileName_whenSendChaincodesPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file": base64String,
		},
	}
	_, _, _, err := utils.SendChaincodePeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the file name to string", err.Error())
}

func Test_givenNoServiceName_whenSendChaincodesPeerValidation_thenReturnError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file":      base64String,
			"file_name": fileName,
		},
	}
	_, _, _, err := utils.SendChaincodePeerValidation(p)
	assert.NotNil(t, err)
	assert.Equal(t, "error converting the service name to string", err.Error())
}

func Test_givenEveryField_whenSendChaincodesPeerValidation_thenReturnNoError(t *testing.T) {
	p := &graphql.ResolveParams{
		Args: map[string]interface{}{
			"file":         base64String,
			"file_name":    fileName,
			"service_name": serviceName,
		},
	}
	base64StringResult, fileNameResult, serviceNameResult, err := utils.SendChaincodePeerValidation(p)
	assert.Nil(t, err)
	assert.Equal(t, base64String, base64StringResult)
	assert.Equal(t, fileName, fileNameResult)
	assert.Equal(t, serviceName, serviceNameResult)
}
