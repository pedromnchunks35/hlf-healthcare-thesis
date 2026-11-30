package tests

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	pf "peer-server/protofiles"
	"strings"
	"testing"
	"time"
)

func Test_ReceiveChaincode(t *testing.T) {
	stream, err := Client.ReceiveChaincode(context.Background())
	if err != nil {
		t.Fatalf("some error occured starting the stream %v", err)
	}
	rand.Seed(time.Now().UnixNano())
	randomNum := rand.Intn(1000)
	file, err := os.Create(fmt.Sprintf("./file-to-send/block_%v", randomNum))
	defer file.Close()
	if err != nil {
		t.Fatalf("error creating a new file for test %v", err)
	}
	content := ""
	for i := 0; i < 10000; i++ {
		content += "Hello im just trying to make u look like an idiot \n"
	}
	_, err = file.Write([]byte(content))
	if err != nil {
		t.Fatalf("error writing to the file %v", err)
	}
	fileBytes, err := os.ReadFile(fmt.Sprintf("./file-to-send/block_%v", randomNum))
	if err != nil {
		t.Fatalf("error reading the file %v", err)
	}
	currentPos := 0
	tempPos := 0
	fileChunkSize := 30
	i := 1
	for {
		if currentPos == len(fileBytes) {
			break
		}
		if tempPos+fileChunkSize >= len(fileBytes) {
			tempPos = len(fileBytes)
		} else {
			tempPos += fileChunkSize
		}
		msg := &pf.Chaincode{}
		msg.ChunkNumber = int32(i)
		msg.ChunkSize = int32(fileChunkSize)
		msg.Data = fileBytes[currentPos:tempPos]
		msg.FileName = fmt.Sprintf("block_%v", randomNum)
		currentPos = tempPos
		i++
		err := stream.Send(msg)
		if err != nil {
			t.Fatalf("Error sending file %v", err)
		}
	}
	response, err := stream.CloseAndRecv()
	if err != nil {
		t.Fatalf("something went wrong with the response %v", err)
	}
	if response.Status != 1 {
		t.Fatalf("Should return 1 of status")
	}
	if response.Message != "Success" {
		t.Fatalf("Should return sucess")
	}
	stream, err = Client.ReceiveChaincode(context.Background())
	if err != nil {
		t.Fatalf("some error occured starting the stream %v", err)
	}
	msg := &pf.Chaincode{}
	msg.ChunkNumber = int32(i)
	msg.ChunkSize = int32(fileChunkSize)
	msg.Data = []byte{}
	msg.FileName = fmt.Sprintf("block_%v", randomNum)
	stream.Send(msg)
	_, err = stream.CloseAndRecv()
	if !strings.Contains(err.Error(), "empty file content") {
		t.Fatalf("should contain the message error %v", err)
	}
}

func Test_ListChaincodes(t *testing.T) {
	chaincodes, err := Client.ListChaincodes(context.Background(), &pf.EmptyField{})
	if err != nil {
		t.Fatalf("Should not throw error when getting the stream")
	}
	if len(chaincodes.Names) == 0 {
		t.Fatalf("Should contain names inside")
	}
}

/* func Test_RemoveChaincodes(t *testing.T) {
	reader, err := os.Open("./chaincodes_example/")
	if err != nil {
		t.Fatalf("Should not throw a error at this point")
	}
	defer reader.Close()
	entries, err := reader.ReadDir(0)
	if err != nil {
		t.Fatalf("Should not throw a error %v", err)
	}
	directoriesToRemove := &pf.ChaincodeNamesList{}
	directoriesToRemove.Names = []string{"1", "2"}
	removed := 0
	if len(entries) >= 2 {
		directoriesToRemove.Names[0] = entries[0].Name()
		directoriesToRemove.Names[1] = entries[1].Name()
		removed = 2
	} else {
		directoriesToRemove.Names[0] = entries[0].Name()
		removed = 1
	}
	res, err := Client.RemoveChaincodes(context.Background(), directoriesToRemove)
	if err != nil {
		t.Fatalf("Should not throw a error %v", err)
	}
	if res.Status != 1 {
		t.Fatalf("Should return 1")
	}
	if res.Message != "Success" {
		t.Fatalf("Should return sucess")
	}
	reader_2, err := os.Open("./chaincodes_example/")
	if err != nil {
		t.Fatalf("Should not throw a error at this point or it should")
	}
	defer reader_2.Close()
	entries_2, err := reader_2.ReadDir(0)
	if err != nil {
		t.Fatalf("Should not throw a error %v", err)
	}
	if len(entries)-removed != len(entries_2) {
		t.Fatalf("should have remove chaincodes")
	}
} */

func Test_Exec_Peer_Command(t *testing.T) {
	argList := &pf.ArgsList{}
	argList.Args = []string{"--help"}
	res, err := Client.ExecPeerCommand(context.Background(), argList)
	if err != nil {
		t.Fatalf("Should not throw a error %v", err)
	}
	res.Status = 1
	if !strings.Contains(res.Message, "Available Commands:") {
		t.Fatalf("Should return a typical help message")
	}
}
