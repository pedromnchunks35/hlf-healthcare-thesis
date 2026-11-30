package mutations

import (
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/mutations/controller/transactions"

	"hlf-block-explorer/models"
)

/**
* @param _db, the database
* @param _transactions, the transactions model of the transactions that we want to insert
* @param _debug_mode, if we want to run it in debug mode or not
* @return error or nothing
 */
func InsertTransactions(
	_db *db_connector.Db,
	_transactions []*models.Transaction,
	_debug_mode bool,
) error {
	return transactions.Insert_transaction_controller(_db, _transactions, _debug_mode)
}
