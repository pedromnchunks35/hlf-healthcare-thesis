package controller

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"multi-client/graphql_utils/templates"
	protoOrderer "multi-client/protofiles_orderer"
)

func GetBlocksOrdererController(
	blockName string,
	client protoOrderer.OrdererGrpcServerClient,
) (
	response *templates.GetBlocksOrdererResponseNonGraphql,
	err error,
) {
	stream, err := (client).GetBlock(context.Background(), &protoOrderer.BlockName{Name: blockName})
	if err != nil {
		return nil, err
	}

	firstMessage, err := stream.Recv()
	if err != nil {
		return nil, fmt.Errorf("error retrieving the first message %v", err)
	}
	fileBytes := []byte{}
	fileBytes = append(fileBytes, firstMessage.Data...)

	for {
		message, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error receiving chunk %v", err)
		}
		fileBytes = append(fileBytes, message.Data...)
	}

	response = &templates.GetBlocksOrdererResponseNonGraphql{}
	base64String := base64.StdEncoding.EncodeToString(fileBytes)
	response.File = base64String
	response.FileName = firstMessage.FileName
	return response, nil
}
