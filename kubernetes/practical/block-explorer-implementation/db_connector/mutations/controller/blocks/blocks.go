package blocks

import (
	"encoding/json"
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/models"
)

/**
* @param _db, the database,
* @param _block, the model of the block,
* @param _debug_mode, if it should run in debug mode or not
 */
func Insert_block_controller(_db *db_connector.Db,
	_block *models.Block,
	_debug_mode bool) (err error) {
	// ? Start a TX
	tx, err := _db.Connection.Begin()
	defer tx.Rollback()
	if err != nil {
		return fmt.Errorf("error beggining the transaction")
	}
	// ? Insert dependencies if they not exist
	// ! Channel
	id_channel, err := InsertChannel(tx, _block)
	_block.Channel.Id = id_channel
	if err != nil {
		return err
	}
	// ! Network
	id_network, err := InsertNetwork(tx, _block)
	_block.Network.Id = id_network
	if err != nil {
		return err
	}
	fmt.Println("hello world ", id_network)
	// ! Insert the Block
	_, err = InsertBlock(tx, _block, id_channel, id_network)
	if err != nil {
		return err
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error commiting the changes %v", err)
	}
	if _debug_mode {
		jsonData, _ := json.MarshalIndent(_block, "", " ")
		fmt.Printf("The following block object got inserted: \n %v \n", string(jsonData))
	}
	return nil
}
