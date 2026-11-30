package peerServerImpl

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	pf "peer-server/protofiles"
	"strings"
)

type PeerServer struct {
	pf.UnimplementedPeerServiceServer
}

func (ps *PeerServer) ReceiveChaincode(file_buffer pf.PeerService_ReceiveChaincodeServer) error {
	result := []byte{}
	firstMessage, err := file_buffer.Recv()
	if err != nil {
		return fmt.Errorf("error reading the first message %v", err)
	}
	if len(firstMessage.Data) == 0 {
		return fmt.Errorf("empty file content")
	}
	result = append(result, firstMessage.Data...)
	for {
		msg, err := file_buffer.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("something went wrong receiving the message %v", err)
		}
		result = append(result, msg.Data...)
	}
	realPath := os.Getenv("FABRIC_CFG_PATH")
	err = os.WriteFile(fmt.Sprintf("%v/../chaincode/%v", realPath, firstMessage.FileName), result, 0644)
	if err != nil {
		return fmt.Errorf("error storing the file %v", err)
	}
	confirmation := &pf.Confirmation{}
	confirmation.Message = "Success"
	confirmation.Status = 1
	err = file_buffer.SendAndClose(confirmation)
	if err != nil {
		return fmt.Errorf("Error sending the confirmation %v", err)
	}
	return nil
}

func (ps *PeerServer) ListChaincodes(ctx context.Context, emptyField *pf.EmptyField) (*pf.ChaincodeNamesList, error) {
	result := []string{}
	realPath := os.Getenv("FABRIC_CFG_PATH")
	dir_path := fmt.Sprintf("%v/../chaincode/", realPath)
	dir, err := os.Open(dir_path)
	if err != nil {
		return nil, fmt.Errorf("error opening the directory %v", err)
	}
	entries, err := dir.ReadDir(0)
	if err != nil {
		return nil, fmt.Errorf("error reading the directory %v", err)
	}
	for _, entry := range entries {
		result = append(result, entry.Name())
	}
	response := &pf.ChaincodeNamesList{}
	response.Names = result
	return response, nil
}

func (ps *PeerServer) RemoveChaincodes(ctx context.Context, _chaincode_names *pf.ChaincodeNamesList) (*pf.Confirmation, error) {
	realPath := os.Getenv("FABRIC_CFG_PATH")
	dir_path := fmt.Sprintf("%v/../chaincode/", realPath)
	for i := 0; i < len(_chaincode_names.Names); i++ {
		err := os.Remove(fmt.Sprintf("%v/%v", dir_path, _chaincode_names.Names[i]))
		if err != nil {
			return nil, fmt.Errorf("error deleting the file %v", err)
		}
	}
	confirmation := &pf.Confirmation{}
	confirmation.Status = 1
	confirmation.Message = "Success"
	return confirmation, nil
}

func (ps *PeerServer) ExecPeerCommand(ctx context.Context, _arg_list *pf.ArgsList) (*pf.Confirmation, error) {
	//? exec in admin state the peer commands
	realPath := os.Getenv("FABRIC_CFG_PATH")
	commands := fmt.Sprintf(
		"export CORE_PEER_TLS_ROOTCERT_FILE=../admin-tls-msp/tlscacerts/cacert-tls-admin.pem && "+
			"export CORE_PEER_MSPCONFIGPATH=../admin-msp/ && "+
			"peer %s", // Append your additional peer commands here
		strings.Join(_arg_list.Args, " "),
	)
	cmd := exec.Command("sh", "-c", commands)
	cmd.Dir = realPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("error running the command %v \n output: %v", err, string(output))
	}
	confirmation := &pf.Confirmation{}
	confirmation.Message = string(output)
	confirmation.Status = 1
	return confirmation, nil
}
