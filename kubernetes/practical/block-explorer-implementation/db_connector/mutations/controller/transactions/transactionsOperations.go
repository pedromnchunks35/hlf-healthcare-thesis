package transactions

import (
	"database/sql"
	"fmt"
	"hlf-block-explorer/models"
	"strings"
)

/*
* @_tx , the transaction
* @_transaction, transaction model which is data from hlf
* @return id_creator or error
 */
func Query_creator(_tx *sql.Tx, _transaction *models.Transaction) (id_creator int, err error) {
	query_id_creator := `SELECT ID FROM HLF_NETWORK.CREATOR WHERE MSP_ID=$1 AND ID_BYTES=$2`
	err = _tx.QueryRow(
		query_id_creator,
		_transaction.Creator.Msp_id,
		_transaction.Creator.Id_bytes,
	).Scan(&id_creator)
	return id_creator, err
}

/*
* @_tx , the transaction
* @_transaction, transaction model which is data from hlf
* @return id_creator or error
 */
func Insert_creator(_tx *sql.Tx, _transaction *models.Transaction) (id_creator int, err error) {
	mutation_creator := `INSERT INTO HLF_NETWORK.CREATOR(MSP_ID,ID_BYTES) VALUES ($1,$2) RETURNING ID`
	err = _tx.QueryRow(
		mutation_creator,
		_transaction.Creator.Msp_id,
		_transaction.Creator.Id_bytes,
	).Scan(&id_creator)
	return id_creator, err
}

/*
* @param _tx, the transaction
* @param _operation, the operation model for query chaincode id
*@return id_chaincode from db or error
 */
func Query_chaincode(_tx *sql.Tx, _operation *models.Operation) (id_chaincode int, err error) {
	query_id_chaincode := `SELECT ID FROM HLF_NETWORK.CHAINCODE WHERE CHAINCODE_ID=$1`
	err = _tx.QueryRow(
		query_id_chaincode,
		_operation.Chaincode.Chaincode_id,
	).Scan(&id_chaincode)
	return id_chaincode, err
}

/*
* @param _tx, the transaction
* @param _operation, the operation model for inserting in the db
*@return id_chaincode from db or error
 */
func Insert_chaincode(_tx *sql.Tx, _operation *models.Operation) (id_chaincode int, err error) {
	mutation_chaincode := `INSERT INTO HLF_NETWORK.CHAINCODE(CHAINCODE_ID) VALUES ($1) RETURNING ID`
	err = _tx.QueryRow(
		mutation_chaincode,
		_operation.Chaincode.Chaincode_id,
	).Scan(&id_chaincode)
	return id_chaincode, err
}

/*
* @param _tx, the transaction
* @param _transaction, transaction model which is data from hlf
* @param _id_chaincode_from_table, the id from the chaincode we just inserted or query
* @return id_operation from db or error
 */
func Insert_operation(_tx *sql.Tx, _operation *models.Operation, _id_chaincode int) (id_operation int, err error) {
	mutation_operation := `INSERT INTO HLF_NETWORK.OPERATION(ID_CHAINCODE,CHAINCODE_TYPE) VALUES ($1,$2) RETURNING ID`
	err = _tx.QueryRow(
		mutation_operation,
		_id_chaincode,
		_operation.Chaincode_type,
	).Scan(&id_operation)
	return id_operation, err
}

/*
* @param _tx, the transaction
* @param _operation_arg, argument of chaincode to insert in the db
* @param _id_operation, the id of the operation we just inserted in the db
* @return error or nothing
 */
func Insert_operation_arg(tx *sql.Tx, _operation_arg *models.Operation_arg, id_operation int) (err error) {
	mutation_operation_arg := `INSERT INTO HLF_NETWORK.OPERATION_ARG(ID_OPERATION,ARGUMENT) VALUES ($1,$2)`
	_, err = tx.Exec(
		mutation_operation_arg,
		id_operation,
		_operation_arg.Argument,
	)
	return err
}

/*
* @param _tx, the transaction
* @param _transaction, transaction model which is data from hlf
* @param _id_creator, the id of the creator (MSP) that we created on the db or query
* @param _id_operation, the id of the operation we created on the db
* @return error or nothing
 */
func Insert_transaction(_tx *sql.Tx, _transaction *models.Transaction, _id_creator int, _id_operation interface{}) (err error) {
	mutation_transaction := `INSERT INTO HLF_NETWORK.TRANSACTION(
		TX_ID,
		BLOCK_NUMBER,
		TIMESTAMP_TX,
		ID_TYPE_TRANSACTION,
		ID_TX_VALIDATION,
		ID_CREATOR,
		ID_OPERATION,
		PAYLOAD
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING TX_ID`
	//! Insert the transaction
	_, err = _tx.Exec(
		mutation_transaction,
		_transaction.Tx_id,
		_transaction.Block_number,
		_transaction.Timestamp,
		_transaction.Type_transaction.Id,
		_transaction.Tx_validation_type.Id,
		_id_creator,
		_id_operation,
		_transaction.Payload,
	)
	return err
}

/*
* @_tx , the transaction
* @_transaction, transaction model which is data from hlf
* @return id_creator or error
 */
func Query_endorsement_creator(_tx *sql.Tx, _endorsement *models.Endorsement) (id_creator int, err error) {
	query_id_creator := `SELECT ID FROM HLF_NETWORK.CREATOR WHERE MSP_ID=$1 AND ID_BYTES=$2`
	err = _tx.QueryRow(
		query_id_creator,
		_endorsement.Creator.Msp_id,
		_endorsement.Creator.Id_bytes,
	).Scan(&id_creator)
	return id_creator, err
}

/*
* @_tx , the transaction
* @_transaction, transaction model which is data from hlf
* @return id_creator or error
 */
func Insert_endorsement_creator(_tx *sql.Tx, _endorsement *models.Endorsement) (id_creator_endorsement int, err error) {
	mutation_creator := `INSERT INTO HLF_NETWORK.CREATOR(MSP_ID,ID_BYTES) VALUES ($1,$2) RETURNING ID`
	err = _tx.QueryRow(
		mutation_creator,
		_endorsement.Creator.Msp_id,
		_endorsement.Creator.Id_bytes,
	).Scan(&id_creator_endorsement)
	return id_creator_endorsement, err
}

/*
* @param _tx, the transaction
* @param _transaction, transaction model which is data from hlf
* @param _id_creator_endorsement, the id of the creator (MSP) that we created on the db or query
* @return error or nothing
 */
func Insert_endorsement(_tx *sql.Tx, _transaction *models.Transaction, _id_creator_endorsement int) (err error) {
	mutation_endorsement := `INSERT INTO HLF_NETWORK.ENDORSEMENT(TX_ID,ID_CREATOR) VALUES ($1,$2)`
	_, err = _tx.Exec(
		mutation_endorsement,
		_transaction.Tx_id,
		_id_creator_endorsement,
	)
	return err
}

/*
* @param _tx, the transaction
* @param _transactions, all the transactions that we wish to insert in the db
* @returns error or nothing
 */
func Insert_everything_transaction(_tx *sql.Tx, _transactions []*models.Transaction) (err error) {
	//? Go all over the transactions
	for i := 0; i < len(_transactions); i++ {
		//? Pick one
		transaction := _transactions[i]

		//? Try query the creator, if it does not exist in the db, put it there
		id_creator, err := Query_creator(_tx, transaction)

		if err != nil && strings.Contains(err.Error(), "no rows in result set") {
			id_creator, err = Insert_creator(_tx, transaction)
			if err != nil {
				return fmt.Errorf("error inserting a new creator that didnt exist on the db %v", err)
			}
		} else if err != nil {
			return fmt.Errorf("error getting the id creator for the insert of the transaction in the position %v with error %v", i, err)
		}

		//? Grab operation
		operation := transaction.Operation
		//? Init id operation as nill, case there is no operation
		id_operation := -1
		//? Insert operation if isnt null (chaincode and its args if they exist)
		if operation != nil {
			//? Insert chaincode if it does not exist in the db
			id_chaincode, err := Query_chaincode(_tx, operation)
			if err != nil && strings.Contains(err.Error(), "no rows in result set") {
				id_chaincode, err = Insert_chaincode(_tx, operation)
				if err != nil {
					return fmt.Errorf("error getting the id chaincode (not from the table) in the position %v with error %v", i, err)
				}
			} else if err != nil {
				return fmt.Errorf("error getting the id of the chaincode in the table in the position %v with error %v", i, err)
			}
			//? Insert Operation (does not make sense query the operation)
			id_operation, err = Insert_operation(_tx, operation, id_chaincode)
			if err != nil {
				return fmt.Errorf("error inserting the operation in the db in the position %v with error %v", i, err)
			}
			//? Grab arguments
			args := operation.Operation_args
			//? Insert args case they exist
			if args != nil {
				//? Insert Operation args
				for j := 0; j < len(args); j++ {
					//? Grab single argument
					arg := args[j]
					//? Insert argument and in case error return error
					err = Insert_operation_arg(_tx, arg, id_operation)
					if err != nil {
						return fmt.Errorf("error inserting the operation arg which transaction position was %v,operation arg position was %v  and error was %v", i, j, err)
					}
				}
			}
		}

		//? Insert transaction
		if id_operation == -1 {
			err = Insert_transaction(_tx, transaction, id_creator, nil)
		} else {
			err = Insert_transaction(_tx, transaction, id_creator, id_operation)
		}
		if err != nil {
			return fmt.Errorf("error inserting a transaction %v", err)
		}

		//? Insert endorsements
		endorsements := transaction.Endorsements
		for k := 0; k < len(endorsements); k++ {
			//? Grab single endorsement
			endorsement := endorsements[k]
			//? Query endorsement creator and insert it case it does not exist
			id_endorsement_creator, err := Query_endorsement_creator(_tx, endorsement)
			if err != nil && strings.Contains(err.Error(), "no rows in result set") {
				id_endorsement_creator, err = Insert_endorsement_creator(_tx, endorsement)
				if err != nil {
					return fmt.Errorf("error inserting a new creator that didnt exist on the db %v", err)
				}
			} else if err != nil {
				return fmt.Errorf("error getting the id creator for the endorsement which transaction position is %v and endorsement position is %v for the insert of the transaction %v", i, k, err)
			}
			//? Insert endorsement
			err = Insert_endorsement(_tx, transaction, id_endorsement_creator)
			if err != nil {
				return fmt.Errorf("error inserting a new endorsement in the transaction position %v,endorsement position %v where error is %v", i, k, err)
			}
		}
	}
	return err
}
