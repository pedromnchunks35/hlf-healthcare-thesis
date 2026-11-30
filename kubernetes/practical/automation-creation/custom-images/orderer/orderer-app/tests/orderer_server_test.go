package tests

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	pf "orderer-grpc-server/protofiles"
	"os"
	"strings"
	"testing"
)

func Test_create_block(t *testing.T) {
	stream, err := Client.CreateBlock(context.Background())
	if err != nil {
		t.Fatalf("Should not throw a error at this stage")
	}
	random_number := rand.Intn(1000)
	new_string := ""
	for i := 0; i < 10000; i++ {
		new_string += "Os amigos do jonas sao uns npcs enormes hahaha \n"
	}
	new_string_bytes := []byte(new_string)
	err = os.WriteFile(fmt.Sprintf("./configtx-to-send/configtx%v.yaml", random_number), new_string_bytes, 0644)
	if err != nil {
		t.Fatalf("Should not throw a error creating the file %v", err)
	}
	fileBytes, err := os.ReadFile(fmt.Sprintf("./configtx-to-send/configtx%v.yaml", random_number))
	if err != nil {
		t.Fatalf("Error reading the file %v", err)
	}
	chunkSize := 34
	tempPosition := 0
	currentPosition := 0
	for {
		if currentPosition == len(fileBytes) {
			break
		}
		tempPosition = currentPosition + chunkSize
		if tempPosition > len(fileBytes) {
			tempPosition = len(fileBytes)
		}
		chunk := fileBytes[currentPosition:tempPosition]
		currentPosition = tempPosition
		block := &pf.BlockDetails{}
		block.FileName = fmt.Sprintf("configtx%v.yaml", random_number)
		block.ChannelName = "channel1"
		block.ChunkNumber = int32(chunkSize)
		block.Data = chunk
		err = stream.Send(block)
		if err != nil {
			fmt.Errorf("Error sending the block %v", err)
		}
	}
	_, err = stream.CloseAndRecv()
	if err == nil {
		t.Fatalf("Should not throw a error at this stage %v", err)
	}
}

func Test_GetBlock(t *testing.T) {
	blockName := &pf.BlockName{}
	blockName.Name = "something.yaml.pb"
	stream, err := Client.GetBlock(context.Background(), blockName)
	if err != nil {
		t.Fatalf("Should not throw error at this point")
	}
	result := []byte{}
	firstMessage, err := stream.Recv()
	if err != nil {
		t.Fatalf("should not throw a error at this stage %v", err)
	}
	result = append(result, firstMessage.Data...)
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Errorf("Should not throw a error at this stage %v", err)
		}
		result = append(result, msg.Data...)
	}
	err = os.WriteFile("./received-block/something.yaml.pb", result, 0664)
	if err != nil {
		t.Fatalf("Should not throw a error %v", err)
	}
	os.Remove("../received-block/something.yaml.pb")
	if len(result) == 0 {
		t.Fatalf("Should get a file")
	}
}

func Test_ReceiveBlock(t *testing.T) {
	stream, err := Client.ReceiveBlock(context.Background())
	if err != nil {
		t.Fatalf("should not throw a error")
	}
	fileBytes, err := os.ReadFile("../blocks/something.yaml.pb")
	if err != nil {
		t.Fatalf("Error reading the file %v", err)
	}
	chunkSize := 34
	tempPosition := 0
	currentPosition := 0
	for {
		if currentPosition == len(fileBytes) {
			break
		}
		tempPosition = currentPosition + chunkSize
		if tempPosition > len(fileBytes) {
			tempPosition = len(fileBytes)
		}
		chunk := fileBytes[currentPosition:tempPosition]
		currentPosition = tempPosition
		block := &pf.Block{}
		block.FileName = "something.yaml.pb"
		block.ChunkNumber = int32(chunkSize)
		block.Data = chunk
		err = stream.Send(block)
		if err != nil {
			t.Fatalf("Should not throw a error at this stage %v", err)
		}
	}
	res, err := stream.CloseAndRecv()
	if err != nil {
		t.Fatalf("Should not throw a error at this stage %v", err)
	}
	if res.Message != "Success" {
		t.Fatalf("Should throw sucess")
	}
	if res.Status != 1 {
		t.Fatalf("Should have status 1")
	}
	fileBytes2, err := os.ReadFile("../block-test-received/something.yaml.pb")
	if err != nil {
		t.Fatalf("Should not throw a error at this stage %v", err)
	}
	if len(fileBytes2) == 0 {
		t.Fatalf("Length should not be 0")
	}
	os.Remove("../block-test-received/something.yaml.pb")
}

func Test_List_Blocks(t *testing.T) {
	res, err := Client.ListBlocks(context.Background(), &pf.EmptyField{})
	if err != nil {
		t.Fatalf("Should not throw error %v", err)
	}
	if len(res.BlockName) == 0 {
		t.Fatalf("Should retrieve something")
	}
}

func Test_Remove_Blocks(t *testing.T) {
	res, err := Client.RemoveBlocks(context.Background(), &pf.BlockMetadataList{BlockName: []string{"something.yaml.pb"}})
	if err != nil {
		t.Fatalf("Should not throw a erro %v", err)
	}
	if res.Message != "Success" {
		t.Fatalf("Should throw sucess")
	}
	if res.Status != 1 {
		t.Fatalf("Should throw 1")
	}
	_, err = os.ReadFile("../blocks/something.yaml.pb")
	if err == nil {
		t.Fatalf("Should throw a error")
	}
	new_file_content := "Alo world ahahhahaha camon"
	os.WriteFile("../blocks/something.yaml.pb", []byte(new_file_content), 0644)
}

func Test_Exec_Admin_Command(t *testing.T) {
	res, err := Client.ExecAdminCommand(context.Background(), &pf.ArgsList{Arg: []string{"--help"}})
	if err != nil {
		t.Fatalf("Should not throw error %v", err)
	}
	if !strings.Contains(res.Message, "Orderer Service Node (OSN) administration") {
		t.Fatalf("Shoudl contain the helping message")
	}
}
