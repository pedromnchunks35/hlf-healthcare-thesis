package mutations

import (
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/mutations/controller/chaincodeEvents"

	"hlf-block-explorer/models"
)

/**
* @param _db, the db
* @param _chaincode_events, the events of a chaincode
* @param _debug_mode, if it is in debug mode
* @return error or nil
 */
func InsertChaincodeEvents(
	_db *db_connector.Db,
	_chaincode_events []*models.Chaincode_Event,
	_debug_mode bool,
) error {
	return chaincodeEvents.Insert_chaincode_controller(_db, _chaincode_events, _debug_mode)
}
