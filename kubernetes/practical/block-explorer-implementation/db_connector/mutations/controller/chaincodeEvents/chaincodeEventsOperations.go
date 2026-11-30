package chaincodeEvents

import (
	"database/sql"
	"fmt"
	"hlf-block-explorer/models"
	"strings"
)

/**
* @param _tx, the transaction
* @param _chaincode_event, a single chaincode event
* @return the id of the chaincode or a error
 */
func Query_id_chaincode(_tx *sql.Tx, _chaincode_event *models.Chaincode_Event) (id_chaincode int, err error) {
	query_id_chaincode := `SELECT ID FROM HLF_NETWORK.CHAINCODE WHERE CHAINCODE_ID=$1`
	err = _tx.QueryRow(query_id_chaincode, _chaincode_event.Chaincode.Chaincode_id).Scan(&id_chaincode)
	return id_chaincode, err
}

/**
* @param _tx, the transaction
* @param _chaincode_event, the chaincode event
* @return the id of the inserted chaincode or a error message
 */
func Insert_chaincode(_tx *sql.Tx, _chaincode_event *models.Chaincode_Event) (id_chaincode int, err error) {
	mutation_chaincode_insert := `INSERT INTO HLF_NETWORK.CHAINCODE(CHAINCODE_ID) VALUES ($1) RETURNING ID`
	err = _tx.QueryRow(mutation_chaincode_insert, _chaincode_event.Chaincode.Chaincode_id).Scan(&id_chaincode)
	return id_chaincode, err
}

/**
* @param _tx, the transaction
* @param _chaincode_event, the chaincode event
* @param _id_chaincode, the id of a existent chaincode
* @return a error or nothing
 */
func Insert_chaincode_event(_tx *sql.Tx, _chaincode_event *models.Chaincode_Event, _id_chaincode int) (err error) {
	mutation_chaincode_event := `INSERT INTO HLF_NETWORK.CHAINCODE_EVENT(
		BLOCK_NUMBER,
		ID_CHAINCODE,
		EVENT_NAME,
		CONTENT,
		TX_ID
		) VALUES ($1,$2,$3,$4,$5)`
	_, err = _tx.Exec(
		mutation_chaincode_event,
		_chaincode_event.Block.Block_number,
		_id_chaincode,
		_chaincode_event.Event_name,
		_chaincode_event.Content,
		_chaincode_event.Transaction.Tx_id,
	)
	return err
}

/**
* @param _tx, the transaction
* @param _chaincode_events, all the chaincode events
* @return a error or nothing
 */
func Insert_everything_chaincode(_tx *sql.Tx, _chaincode_events []*models.Chaincode_Event) (err error) {
	for i := 0; i < len(_chaincode_events); i++ {
		//? Query chaincode id
		id_chaincode, err := Query_id_chaincode(_tx, _chaincode_events[i])
		//? Case it does not exist insert chaincode, otherwise case there is simply a error just throw the error
		if err != nil && strings.Contains(err.Error(), "no rows in result set") {
			id_chaincode, err = Insert_chaincode(_tx, _chaincode_events[i])
			if err != nil {
				return fmt.Errorf("error inserting the missing chaincode on the db in the position %v with error %v", i, err)
			}
		} else if err != nil {
			return fmt.Errorf("error get the id of the given chaincode in the position %v with error %v", i, err)
		}
		//? Insert a chaincode event simply
		err = Insert_chaincode_event(_tx, _chaincode_events[i], id_chaincode)
		if err != nil {
			return fmt.Errorf("error inserting one chaincode event in the position %v with error %v", i, err)
		}
	}
	return nil
}
