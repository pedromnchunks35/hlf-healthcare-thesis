package chaincodeEvents

import (
	"encoding/json"
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/models"
)

/**
* @param _db, the database
* @param _chaincode_events, the chaincode events
* @param _debug_mode, if we are in debug mode or not
* @return err or nil
 */
func Insert_chaincode_controller(_db *db_connector.Db, _chaincode_events []*models.Chaincode_Event, _debug_mode bool) (err error) {
	tx, err := _db.Connection.Begin()
	if err != nil {
		return fmt.Errorf("error creating a tx %v", err)
	}
	defer tx.Rollback()
	err = Insert_everything_chaincode(tx, _chaincode_events)
	if err != nil {
		return err
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error commiting the chaincode events %v", err)
	}
	if _debug_mode {
		jsonData, _ := json.MarshalIndent(_chaincode_events, "", "    ")
		fmt.Printf("the following chaincode events object got inserted: \n $v \n", string(jsonData))
	}
	return nil
}
