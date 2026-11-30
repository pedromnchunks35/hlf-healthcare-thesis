package mutations

import (
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/mutations/controller/blocks"

	"hlf-block-explorer/models"
)

// ! BLOCK MUTATIONS
/*
* @param _db, the database
* @param _block, the block model with the data we wish to insert
* @param _debug_mode, if we want to run it in debug mode or not
* @return error or nothing
 */
func InsertBlock(
	_db *db_connector.Db,
	_block *models.Block,
	_debug_mode bool,
) error {
	return blocks.Insert_block_controller(_db, _block, _debug_mode)
}
