package utils

import (
	"encoding/base64"
	"fmt"
	"github.com/graphql-go/graphql"
)

func CreateBlocksOrdererValidation(p *graphql.ResolveParams) (
	fileName string,
	channelName string,
	serviceName string,
	byteArray []byte,
	err error) {
	base64String, ok := p.Args["file"].(string)
	if !ok {
		return "", "", "", nil, fmt.Errorf("error getting the string base64 from file")
	}

	fileName, ok = p.Args["file_name"].(string)
	if !ok {
		return "", "", "", nil, fmt.Errorf("error converting the file name to string")
	}

	channelName, ok = p.Args["channel_name"].(string)
	if !ok {
		return "", "", "", nil, fmt.Errorf("error converting the channel name to string")
	}

	serviceName, ok = p.Args["service_name"].(string)
	if !ok {
		return "", "", "", nil, fmt.Errorf("error converting the service name to string")
	}

	byteArray, err = base64.StdEncoding.DecodeString(base64String)
	if err != nil {
		return "", "", "", nil, fmt.Errorf("decoding of the base64 went wrong %v", err)
	}

	return fileName, channelName, serviceName, byteArray, nil
}

func ExecAdminCommandOrdererValidation(p *graphql.ResolveParams) (
	serviceName string,
	arguments []interface{},
	err error,
) {
	serviceName, ok := p.Args["service_name"].(string)
	if !ok {
		return "", nil, fmt.Errorf("error converting service_name to string")
	}

	arguments, ok = p.Args["arguments"].([]interface{})
	if !ok {
		return "", nil, fmt.Errorf("block_names argument is not a []string")
	}
	return serviceName, arguments, err
}

func ExecAdminCommandPeerValidation(p *graphql.ResolveParams) (
	serviceName string,
	arguments []interface{},
	err error,
) {
	serviceName, ok := p.Args["service_name"].(string)
	if !ok {
		return "", nil, fmt.Errorf("error converting the service name to string")
	}

	arguments, ok = p.Args["arguments"].([]interface{})
	if !ok {
		return "", nil, fmt.Errorf("block_names argument is not a []string")
	}

	return serviceName, arguments, nil
}

func GetBlocksOrdererValidation(p *graphql.ResolveParams) (
	blockName string,
	serviceName string,
	err error,
) {
	blockName, ok := p.Args["block_name"].(string)
	if !ok {
		return "", "", fmt.Errorf("error converting the block name to string")
	}

	serviceName, ok = p.Args["service_name"].(string)
	if !ok {
		return "", "", fmt.Errorf("error converting the service name to string")
	}

	return blockName, serviceName, nil
}

func ListBlocksOrdererValidation(p *graphql.ResolveParams) (serviceName string, err error) {
	serviceName, ok := p.Args["service_name"].(string)
	if !ok {
		return "", fmt.Errorf("error converting the service name to string")
	}

	return serviceName, err
}

func ListChaincodesPeerValidation(p *graphql.ResolveParams) (serviceName string, err error) {
	serviceName, ok := p.Args["service_name"].(string)
	if !ok {
		return "", fmt.Errorf("error converting the service name to string")
	}
	return serviceName, err
}

func ListComponentsValidation(p *graphql.ResolveParams) (
	componentType string,
	page int,
	size int,
	err error,
) {
	componentType, ok := p.Args["component_type"].(string)
	if !ok {
		return "", 0, 0, fmt.Errorf("please provide a valid component type")
	}

	page, ok = p.Args["page"].(int)
	if !ok {
		return "", 0, 0, fmt.Errorf("please provide a valid component page")
	}

	size, ok = p.Args["size"].(int)
	if !ok {
		return "", 0, 0, fmt.Errorf("please provide a valid component size")
	}
	return componentType, page, size, nil
}

func RemoveBlocksOrdererValidation(p *graphql.ResolveParams) (
	serviceName string,
	blockNamesFinal []string,
	err error,
) {
	blockNamesInterface, ok := p.Args["block_names"]
	if !ok {
		return "", nil, fmt.Errorf("block_names argument not found")
	}

	blockNames, ok := blockNamesInterface.([]interface{})
	if !ok {
		return "", nil, fmt.Errorf("block_names argument is not a []string")
	}

	for _, name := range blockNames {
		nameStr, ok := name.(string)
		if !ok {
			return "", nil, fmt.Errorf("block name is not a string")
		}
		blockNamesFinal = append(blockNamesFinal, nameStr)
	}

	serviceName, ok = p.Args["service_name"].(string)
	if !ok {
		return "", nil, fmt.Errorf("error converting the service name to string")
	}

	return serviceName, blockNamesFinal, nil
}

func RemoveChaincodesPeerValidation(p *graphql.ResolveParams) (
	serviceName string,
	chaincodeNamesFinal []string,
	err error,
) {
	serviceName, ok := p.Args["service_name"].(string)
	if !ok {
		return "", nil, fmt.Errorf("error converting the service name to string")
	}

	chaincodeNames, ok := p.Args["chaincodes_name"].([]interface{})
	if !ok {
		return "", nil, fmt.Errorf("block_names argument is not a []string")
	}

	for _, name := range chaincodeNames {
		nameStr, ok := name.(string)
		if !ok {
			return "", nil, fmt.Errorf("block name is not a string")
		}
		chaincodeNamesFinal = append(chaincodeNamesFinal, nameStr)
	}
	return serviceName, chaincodeNamesFinal, nil
}

func ResourcesValidation(p *graphql.ResolveParams) (
	page int,
	size int,
	err error,
) {
	page, ok := p.Args["page"].(int)
	if !ok {
		return 0, 0, fmt.Errorf("please provide a valid component page")
	}

	size, ok = p.Args["size"].(int)
	if !ok {
		return 0, 0, fmt.Errorf("please provide a valid component size")
	}

	return page, size, nil
}

func SendBlocksOrdererValidation(p *graphql.ResolveParams) (
	blockName string,
	serviceName string,
	err error,
) {
	blockName, ok := p.Args["block_name"].(string)
	if !ok {
		return "", "", fmt.Errorf("error converting the block name to string")
	}

	serviceName, ok = p.Args["service_name"].(string)
	if !ok {
		return "", "", fmt.Errorf("error converting the service name to string")
	}

	return blockName, serviceName, nil
}

func SendChaincodePeerValidation(p *graphql.ResolveParams) (
	base64String string,
	fileName string,
	serviceName string,
	err error,
) {
	base64String, ok := p.Args["file"].(string)
	if !ok {
		return "", "", "", fmt.Errorf("error converting the file name to string")
	}

	fileName, ok = p.Args["file_name"].(string)
	if !ok {
		return "", "", "", fmt.Errorf("error converting the file name to string")
	}

	serviceName, ok = p.Args["service_name"].(string)
	if !ok {
		return "", "", "", fmt.Errorf("error converting the service name to string")
	}

	return base64String, fileName, serviceName, nil
}
