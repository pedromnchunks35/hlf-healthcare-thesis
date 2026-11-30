package transactions_test

import (
	"database/sql"
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/mutations/controller/blocks"
	"hlf-block-explorer/db_connector/mutations/controller/transactions"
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

func Test_Insert_Creator(t *testing.T) {
	setup()
	defer tearDown()
	transaction := &models.Transaction{
		Creator: &models.Creator{
			Msp_id:   "lolitos",
			Id_bytes: "andioanidjapoij",
		},
	}
	id_creator, err := transactions.Insert_creator(tx, transaction)
	if err != nil {
		t.Fatalf("It should not throw a error at this stage")
	}
	if id_creator == 0 {
		t.Fatalf("The id should be valid")
	}

}

func Test_Query_Creator(t *testing.T) {
	setup()
	defer tearDown()
	transaction := &models.Transaction{
		Creator: &models.Creator{
			Msp_id:   "lolitos",
			Id_bytes: "andioanidjapoij",
		},
	}
	_, err := transactions.Query_creator(tx, transaction)
	if err == nil {
		t.Fatalf("should throw a error, it does not exist")
	}
	id_creator, _ := transactions.Insert_creator(tx, transaction)
	id_creator2, err := transactions.Query_creator(tx, transaction)
	if err != nil {
		t.Fatalf("should not throw a error")
	}
	if id_creator != id_creator2 {
		t.Fatalf("should throw the same id")
	}
}

func Test_Insert_Chaincode(t *testing.T) {
	setup()
	defer tearDown()
	operation_mock := &models.Operation{
		Chaincode: &models.Chaincode{
			Chaincode_id: "1000",
		},
	}
	id_chaincode, err := transactions.Insert_chaincode(tx, operation_mock)
	if err != nil {
		t.Fatalf("should not throw a error at this stage")
	}
	if id_chaincode == 0 {
		t.Fatalf("id should be valid")
	}
}

func Test_Query_Chaincode(t *testing.T) {
	setup()
	defer tearDown()
	operation_mock := &models.Operation{
		Chaincode: &models.Chaincode{
			Chaincode_id: "1000",
		},
	}
	_, err := transactions.Query_chaincode(tx, operation_mock)
	if err == nil {
		t.Fatalf("should throw a error because it does not exist")
	}
	id_chaincode, _ := transactions.Insert_chaincode(tx, operation_mock)
	id_chaincode2, err := transactions.Query_chaincode(tx, operation_mock)
	if err != nil {
		t.Fatalf("should not throw a error")
	}
	if id_chaincode != id_chaincode2 {
		t.Fatalf("should have the same id")
	}
}

func Test_Insert_Operation(t *testing.T) {
	setup()
	defer tearDown()
	operation_mock := &models.Operation{
		Chaincode_type: "Teste",
		Chaincode: &models.Chaincode{
			Chaincode_id: "1000",
		},
	}
	id_chaincode, _ := transactions.Insert_chaincode(tx, operation_mock)
	id_operation, err := transactions.Insert_operation(tx, operation_mock, id_chaincode)
	if err != nil {
		t.Fatalf("should not throw a error")
	}
	if id_operation == 0 {
		t.Fatalf("should be a valid number")
	}
}

func Test_Insert_Operation_Arg(t *testing.T) {
	setup()
	defer tearDown()
	operation_mock := &models.Operation{
		Chaincode_type: "Teste",
		Chaincode: &models.Chaincode{
			Chaincode_id: "1000",
		},
	}
	id_chaincode, _ := transactions.Insert_chaincode(tx, operation_mock)
	id_operation, _ := transactions.Insert_operation(tx, operation_mock, id_chaincode)
	operation_arg_mock := &models.Operation_arg{
		Argument: "hello world",
	}
	err := transactions.Insert_operation_arg(tx, operation_arg_mock, id_operation)
	if err != nil {
		t.Fatalf("should not throw a error")
	}
}

func Test_Insert_Transaction(t *testing.T) {
	setup()
	defer tearDown()
	transaction_mock := &models.Transaction{
		Creator: &models.Creator{
			Msp_id:   "lolitos",
			Id_bytes: "andioanidjapoij",
		},
		Tx_id:        "naodaoihdoiah",
		Block_number: 1000,
		Timestamp:    2000,
		Type_transaction: &models.Type_transaction{
			Id: 2,
		},
		Tx_validation_type: &models.Tx_validation_type{
			Id: 2,
		},
	}
	operation_mock := &models.Operation{
		Chaincode_type: "Teste",
		Chaincode: &models.Chaincode{
			Chaincode_id: "1000",
		},
	}
	err := transactions.Insert_transaction(tx, transaction_mock, 1, 1)
	if err == nil {
		t.Fatalf("should throw a error")
	}
	tearDown()
	setup()
	id_creator, _ := transactions.Insert_creator(tx, transaction_mock)
	err = transactions.Insert_transaction(tx, transaction_mock, id_creator, 1)
	if err == nil {
		t.Fatalf("should throw a error")
	}
	tearDown()
	setup()
	id_chaincode, _ := transactions.Insert_chaincode(tx, operation_mock)
	id_operation, _ := transactions.Insert_operation(tx, operation_mock, id_chaincode)
	err = transactions.Insert_transaction(tx, transaction_mock, id_creator, id_operation)
	if err == nil {
		t.Fatalf("should not throw a error %v", err)
	}
	tearDown()
	setup()
	//! WE MUST INSERT ALL OVER AGAIN BECAUSE WE ROLLBACKED THE TRANSFERS BECAUSE THEY WERE WITH ERRORS
	blocks_mock := &models.Block{
		Block_number: 1000,
		Prev_hash:    "adioaihdohaoih",
		Next_hash:    "andanhiodhaihdi",
		Data:         "doiahidojhaiojh",
	}
	_, _ = blocks.InsertBlock(tx, blocks_mock, 1, 1)
	id_creator, _ = transactions.Insert_creator(tx, transaction_mock)
	id_chaincode, _ = transactions.Insert_chaincode(tx, operation_mock)
	id_operation, _ = transactions.Insert_operation(tx, operation_mock, id_chaincode)
	err = transactions.Insert_transaction(tx, transaction_mock, id_creator, id_operation)
	if err != nil {
		t.Fatalf("should not throw a error %v", err)
	}
}

func Test_Insert_Endorsement_Creator(t *testing.T) {
	setup()
	defer tearDown()
	endorsement_mock := &models.Endorsement{
		Creator: &models.Creator{
			Id:       1,
			Id_bytes: "cnsoinfilons",
		},
	}
	id_creator_endorsement, err := transactions.Insert_endorsement_creator(tx, endorsement_mock)
	if err != nil {
		t.Fatalf("it should not throw a error")
	}
	if id_creator_endorsement == 0 {
		t.Fatalf("should throw a valid id")
	}
}

func Test_Query_Endorsement_Creator(t *testing.T) {
	setup()
	defer tearDown()
	endorsement_mock := &models.Endorsement{
		Creator: &models.Creator{
			Id:       1,
			Id_bytes: "cnsoinfilons",
		},
	}
	_, err := transactions.Query_endorsement_creator(tx, endorsement_mock)
	if err == nil {
		t.Fatalf("should throw a error at this stage")
	}
	id_creator_endorsement, _ := transactions.Insert_endorsement_creator(tx, endorsement_mock)
	_, err = transactions.Query_endorsement_creator(tx, endorsement_mock)
	if err != nil {
		t.Fatalf("should not throw a error %v", err)
	}
	if id_creator_endorsement == 0 {
		t.Fatalf("should throw a valid id")
	}
}
