package chaincodeEvents_test

import (
	"database/sql"
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/mutations/controller/chaincodeEvents"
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
func Test_Insert_Chaincode(t *testing.T) {
	setup()
	defer tearDown()
	chaincode_event_mock := &models.Chaincode_Event{
		Chaincode: models.Chaincode{
			Id: 1000,
		},
	}
	_, err := chaincodeEvents.Insert_chaincode(tx, chaincode_event_mock)
	if err != nil {
		t.Fatalf("Should not throw an error")
	}
}

func Test_Query_Id_Chaincode(t *testing.T) {
	setup()
	defer tearDown()
	chaincode_event_mock := &models.Chaincode_Event{
		Chaincode: models.Chaincode{
			Id: 1000,
		},
	}
	_, err := chaincodeEvents.Query_id_chaincode(tx, chaincode_event_mock)
	if err == nil {
		t.Fatalf("should not found a valid id")
	}
	_, err = chaincodeEvents.Insert_chaincode(tx, chaincode_event_mock)
	if err != nil {
		t.Fatalf("Should not throw an error")
	}
	id, err := chaincodeEvents.Query_id_chaincode(tx, chaincode_event_mock)
	if err != nil {
		t.Fatalf("Should not throw an error")
	}
	if id == 0 {
		t.Fatalf("Should return a valid number")
	}
}

// ! WE RARELY USE THIS BUT IF WE DO WE NEED TO CREATE A MECANISM FOR STORING A TX_ID FIRST AND ONLY THEN INSERT THIS, BECAUSE OF THE EXISTING RELATION
func Test_Insert_Chaincode_Event(t *testing.T) {
	setup()
	defer tearDown()
	chaincode_event_mock := &models.Chaincode_Event{
		Block: models.Block{
			Block_number: 1000,
		},
		Event_name: "dont know",
		Content:    "dahaiohdoiha",
		Transaction: models.Transaction{
			Tx_id: "dbniohadiohaoihdaoih",
		},
	}
	err := chaincodeEvents.Insert_chaincode_event(tx, chaincode_event_mock, 1)
	if err == nil {
		t.Fatalf("it should throw a error because the tx id must be saved already")
	}
}

func Test_Insert_Everything(t *testing.T) {
	chaincode_event_mock := &models.Chaincode_Event{
		Block: models.Block{
			Block_number: 1000,
		},
		Event_name: "dont know",
		Content:    "dahaiohdoiha",
		Transaction: models.Transaction{
			Tx_id: "dbniohadiohaoihdaoih",
		},
	}
	multiple_events := []*models.Chaincode_Event{}
	multiple_events = append(multiple_events, chaincode_event_mock)
	err := chaincodeEvents.Insert_everything_chaincode(tx, multiple_events)
	if err == nil {
		t.Fatalf("It should throw a error because the tx id is not stored")
	}
}
