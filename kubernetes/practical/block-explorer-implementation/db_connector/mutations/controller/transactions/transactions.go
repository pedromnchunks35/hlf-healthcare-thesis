package transactions

import (
	"encoding/json"
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/models"
)

func Insert_transaction_controller(_db *db_connector.Db,
	_transactions []*models.Transaction,
	_debug_mode bool) (err error) {
	//? Init connection
	tx, err := _db.Connection.Begin()
	defer tx.Rollback()
	if err != nil {
		return fmt.Errorf("error when beginning the tx %v", err)
	}
	//? Insert everything in the db
	err = Insert_everything_transaction(tx, _transactions)
	if err != nil {
		return err
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error commiting the batch for insert of transactions %v", err)
	}
	if _debug_mode {
		jsonData, _ := json.MarshalIndent(_transactions, "", "    ")
		fmt.Printf("The following transaction object got inserted: \n %v \n", string(jsonData))
	}

	return err
}
