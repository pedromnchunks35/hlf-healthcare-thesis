package wrapper

import (
	"hlf-block-explorer/models"
	"hlf-block-explorer/wrapper/controller/transaction"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)

/*
* @param _gateway, the gateway used to access the peer
* @param _block_number, the block number
* @param _txs_ids, the array of txs_ids
* @param _channel_name, name of the channel to query
* @return a model for db transaction or error
 */
func Wrapper_transaction(_gateway *client.Gateway, _block_number int, _txs_ids []string, _channel_name string) ([]*models.Transaction, error) {
	return transaction.Wrapper_transaction_controller(_gateway, _block_number, _txs_ids, _channel_name)
}
