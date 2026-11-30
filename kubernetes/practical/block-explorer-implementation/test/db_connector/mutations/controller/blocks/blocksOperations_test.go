package blocks_test

import (
	"database/sql"
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/mutations/controller/blocks"
	"hlf-block-explorer/models"
	"hlf-block-explorer/test/utils"
	"os"
	"testing"
)

var db *db_connector.Db
var tx *sql.Tx

func setup() (err error) {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	fmt.Println()
	fmt.Printf("Running the tests from: %v \n", dir)
	fmt.Println()
	db, err = utils.Init_db()
	if err != nil {
		return err
	}
	tx, err = db.Connection.Begin()
	if err != nil {
		return err
	}
	return nil
}

func tearDown() {
	tx.Rollback()
	db.Connection.Close()
}

func Test_Insert_Channel(t *testing.T) {
	err := setup()
	defer tearDown()
	if err != nil {
		t.Fatalf("should not throw a error at this stage %v", err)
	}
	defer tearDown()
	blocks_mock := &models.Block{
		Channel: &models.Channel{
			Channel_name: "carambolas",
		},
	}
	id_channel, err := blocks.InsertChannel(tx, blocks_mock)
	if err != nil {
		t.Fatalf("it should not throw a error at this point %v", err)
	}
	if id_channel == 0 {
		t.Fatalf("it should throw a valid id channel at this point %v", err)
	}
	id_channel2, err := blocks.InsertChannel(tx, blocks_mock)
	if err != nil {
		t.Fatalf("it should not throw a error at this point %v", err)
	}
	if id_channel != id_channel2 {
		t.Fatalf("Should be equal")
	}
}

func Test_Insert_Network(t *testing.T) {
	err := setup()
	defer tearDown()
	if err != nil {
		t.Fatalf("Should not throw a error at this stage")
	}
	blocks_mock := &models.Block{
		Network: &models.Network{
			Ip: "teste.ok.com",
		},
	}
	id_network, err := blocks.InsertNetwork(tx, blocks_mock)
	if err != nil {
		t.Fatalf("Should not throw a error at this stage")
	}
	id_network2, err := blocks.InsertNetwork(tx, blocks_mock)
	if err != nil {
		t.Fatalf("Should not throw a error at this stage")
	}
	if id_network != id_network2 {
		t.Fatalf("The id should be equal")
	}
}

func Test_Insert_Block(t *testing.T) {
	err := setup()
	defer tearDown()
	if err != nil {
		t.Fatalf("Should not throw a error at this stage")
	}
	blocks_mock := &models.Block{
		Block_number: 10000,
		Prev_hash:    "adioaihdohaoih",
		Next_hash:    "andanhiodhaihdi",
		Data:         "doiahidojhaiojh",
	}
	_, err = blocks.InsertBlock(tx, blocks_mock, 1, 1)
	if err != nil {
		t.Fatalf("We should not get a error at this stage")
	}
	_, err = blocks.InsertBlock(tx, blocks_mock, 1, 1)
	if err == nil {
		t.Fatalf("We should get an error because it is a dup id")
	}
}
