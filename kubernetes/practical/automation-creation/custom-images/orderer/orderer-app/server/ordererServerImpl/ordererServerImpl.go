package ordererServerImpl

import (
	"context"
	"fmt"
	"io"
	ps "orderer-grpc-server/protofiles"
	"os"
	"os/exec"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrdererSv struct {
	*ps.UnimplementedOrdererGrpcServerServer
}

func (or *OrdererSv) GetBlock(_block_name *ps.BlockName, _stream ps.OrdererGrpcServer_GetBlockServer) error {
	fabricCfgPath := os.Getenv("FABRIC_CFG_PATH")
	fileBytes, err := os.ReadFile(fmt.Sprintf("%v/../blocks/%v", fabricCfgPath, _block_name.Name))
	if err != nil {
		return fmt.Errorf("A error occured while trying to read the file %v", err)
	}
	tempPosition := 0
	currentPosition := 0
	i := 1
	chunkSize := 35
	for {
		if tempPosition == len(fileBytes) {
			break
		}
		tempPosition = currentPosition + chunkSize
		if tempPosition > len(fileBytes) {
			tempPosition = len(fileBytes)
		}
		chunk := fileBytes[currentPosition:tempPosition]
		currentPosition = tempPosition
		i++
		blockToSend := &ps.Block{}
		blockToSend.ChunkNumber = int32(i)
		blockToSend.ChunkSize = int32(len(chunk))
		blockToSend.Data = chunk
		blockToSend.FileName = _block_name.Name
		blockToSend.Status = 1
		err = _stream.Send(blockToSend)
		if err != nil {
			return fmt.Errorf("something went wrong sending the block %v", err)
		}
	}
	return nil
}

func (or *OrdererSv) CreateBlock(_stream ps.OrdererGrpcServer_CreateBlockServer) error {
	result := []byte{}
	first_message, err := _stream.Recv()
	if err != nil {
		return fmt.Errorf("Error getting the message from client %v", err)
	}
	if len(first_message.Data) == 0 {
		return fmt.Errorf("File cannot be length 0")
	}
	result = append(result, first_message.Data...)
	for {
		msg, err := _stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("Error retrieving a message %v", err)
		}
		result = append(result, msg.Data...)
	}
	fabricCfgPath := os.Getenv("FABRIC_CFG_PATH")
	err = os.WriteFile(fmt.Sprintf("%v/%v", fabricCfgPath, first_message.FileName), result, 0644)
	if err != nil {
		return fmt.Errorf("Error writing a file %v", err)
	}
	cmd := exec.Command("configtxgen", "-profile", "Channel", "--outputBlock", fmt.Sprintf("../blocks/genesis_block_%v.pb", first_message.ChannelName), "-channelID", first_message.ChannelName)
	cmd.Dir = fabricCfgPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Error in the execution of the command %v \n %v", err, string(output))
	}
	outputString := string(output)
	confirmation := &ps.Confirmation{}
	confirmation.Message = fmt.Sprintf("Success: \n %v", outputString)
	confirmation.Status = 1
	_stream.SendAndClose(confirmation)
	return nil
}

func (or *OrdererSv) ReceiveBlock(_stream ps.OrdererGrpcServer_ReceiveBlockServer) error {
	first_message, err := _stream.Recv()
	if err != nil {
		return fmt.Errorf("Something went wrong reading the first message", err)
	}
	if len(first_message.Data) == 0 {
		return fmt.Errorf("The file is empty")
	}
	result := []byte{}
	result = append(result, first_message.Data...)
	for {
		msg, err := _stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("Error reading messages %v", err)
		}
		result = append(result, msg.Data...)
	}
	fabricCfgPath := os.Getenv("FABRIC_CFG_PATH")
	err = os.WriteFile(fmt.Sprintf("%v/../blocks/%v", fabricCfgPath, first_message.FileName), result, 0664)
	if err != nil {
		return fmt.Errorf("Error writing down the file %v", err)
	}
	confirmation := &ps.Confirmation{}
	confirmation.Message = "Success"
	confirmation.Status = 1
	err = _stream.SendAndClose(confirmation)
	if err != nil {
		return fmt.Errorf("Error sending confirmation %v", err)
	}
	return nil
}

func (or *OrdererSv) ListBlocks(_ctx context.Context, _empty_field *ps.EmptyField) (*ps.BlockMetadataList, error) {
	fabricCfgPath := os.Getenv("FABRIC_CFG_PATH")
	dir, err := os.Open(fmt.Sprintf("%v/../blocks/", fabricCfgPath))
	if err != nil {
		return nil, fmt.Errorf("Error opening the directory %v", err)
	}
	entries, err := dir.ReadDir(0)
	if err != nil {
		return nil, fmt.Errorf("Cannot read the directory %v", err)
	}
	result := &ps.BlockMetadataList{}
	result.BlockName = []string{}
	for _, entry := range entries {
		result.BlockName = append(result.BlockName, entry.Name())
	}
	return result, nil
}

func (or *OrdererSv) RemoveBlocks(_ctx context.Context, _metadata *ps.BlockMetadataList) (*ps.Confirmation, error) {
	fabricCfgPath := os.Getenv("FABRIC_CFG_PATH")
	for _, entry := range _metadata.BlockName {
		err := os.Remove(fmt.Sprintf("%v/../blocks/%v", fabricCfgPath, entry))
		if err != nil {
			return nil, fmt.Errorf("Error removing block %v", err)
		}
	}
	confirmation := &ps.Confirmation{}
	confirmation.Message = "Success"
	confirmation.Status = 1
	return confirmation, nil
}

func (or *OrdererSv) ExecAdminCommand(_ctx context.Context, _args *ps.ArgsList) (*ps.Confirmation, error) {
	fabricCfgPath := os.Getenv("FABRIC_CFG_PATH")
	cmd := exec.Command("osnadmin", _args.Arg...)
	cmd.Dir = fabricCfgPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("Error trying to execute the output %v\n %v", err, string(output))
	}
	confirmation := &ps.Confirmation{}
	confirmation.Message = string(output)
	confirmation.Status = 1
	return confirmation, nil
}

func (or *OrdererSv) SendBlock(_ctx context.Context, _ips *ps.OrderersIpList) (*ps.Confirmation, error) {
	fabricCfgPath := os.Getenv("FABRIC_CFG_PATH")
	file, err := os.ReadFile(fmt.Sprintf("%v/../blocks/%v", fabricCfgPath, _ips.BlockName))
	if err != nil {
		return nil, fmt.Errorf("Error reading the file %v", err)
	}
	successfullCalls := make(map[string]bool)
	errorsString := ""
	for i := 0; i < len(_ips.Ip); i++ {
		opts := []grpc.DialOption{}
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
		conn, err := grpc.Dial(fmt.Sprintf("%v:82", _ips.Ip[i]), opts...)
		if err != nil {
			return nil, fmt.Errorf("Error creating a connection for the client %v with error %v", _ips.Ip[i], err)
		}
		client := ps.NewOrdererGrpcServerClient(conn)
		stream, err := client.ReceiveBlock(context.Background())
		if err != nil {
			return nil, fmt.Errorf("Error trying to create a receive block call to the client %v: %v", _ips.Ip[i], err)
		}
		currentPosition := 0
		tempPosition := 0
		j := 1
		chunkSize := 35
		for {
			if tempPosition == len(file) {
				break
			}
			tempPosition += chunkSize
			if tempPosition > len(file) {
				tempPosition = len(file)
			}
			block := &ps.Block{}
			block.ChunkNumber = int32(j)
			block.ChunkSize = int32(chunkSize)
			block.Data = file[currentPosition:tempPosition]
			block.FileName = _ips.BlockName
			err := stream.Send(block)
			if err != nil {
				return nil, fmt.Errorf("Error sending the block %v", err)
			}
			currentPosition = tempPosition
			j++
		}
		confirmation, err := stream.CloseAndRecv()
		if err != nil {
			successfullCalls[_ips.Ip[i]] = false
			errorsString += fmt.Sprintf("%v \n", err.Error())
		} else {
			if confirmation.Message == "Success" && confirmation.Status == 1 {
				successfullCalls[_ips.Ip[i]] = true
			} else {
				successfullCalls[_ips.Ip[i]] = false
			}
		}
		err = conn.Close()
		if err != nil {
			return nil, fmt.Errorf("Error closing the connection for the client %v with error %v", _ips.Ip[i], err)
		}
	}
	confirmationMessageString := "Success:\n"
	for i := 0; i < len(_ips.Ip); i++ {
		confirmationMessageString += fmt.Sprintf("%v success: %v \n", _ips.Ip[i], successfullCalls[_ips.Ip[i]])
	}
	if len(errorsString) != 0 {
		confirmationMessageString += fmt.Sprintf("Errors: \n %v", errorsString)
	}

	confirmation := &ps.Confirmation{}
	confirmation.Message = confirmationMessageString
	confirmation.Status = int32(1)
	return confirmation, err
}
