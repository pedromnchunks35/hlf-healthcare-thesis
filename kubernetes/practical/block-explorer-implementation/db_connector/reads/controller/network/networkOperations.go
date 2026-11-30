package network

import (
	"database/sql"
	"fmt"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)

/*
* @param _tx, the connector to the database
* @param _channel_name, the name of the channel
* @return id of the channel or error
 */
func Query_channel(_tx *sql.Tx, _channel_name string) (id_channel int, err error) {
	query_id_channel := `SELECT ID FROM HLF_NETWORK.CHANNEL WHERE CHANNEL_NAME=$1`
	err = _tx.QueryRow(query_id_channel, _channel_name).Scan(&id_channel)
	return id_channel, err
}

/*
* @param _tx, the connector to the database
* @param _channel_name, the name of the channel
* @return id of the channel or error
 */
func Insert_channel(_tx *sql.Tx, _channel_name string) (id_channel int, err error) {
	insert_new_channel := `INSERT INTO HLF_NETWORK.CHANNEL(CHANNEL_NAME) VALUES ($1) RETURNING ID`
	err = _tx.QueryRow(insert_new_channel, _channel_name).Scan(&id_channel)
	return id_channel, err
}

/*
* @param _tx, the connector to the database
* @param _network, the given network
* @return id of the network or error
 */
func Query_network(_tx *sql.Tx, _network_name string) (id_network int, err error) {
	query_id_network := `SELECT ID FROM HLF_NETWORK.NETWORK WHERE IP=$1`
	err = _tx.QueryRow(query_id_network, _network_name).Scan(&id_network)
	return id_network, err
}

/*
* @param _tx, the connector to the database
* @param _network, the given network
* @return id of the network or error
 */
func Insert_network(_tx *sql.Tx, _network_name string) (id_network int, err error) {
	insert_new_network := `INSERT INTO HLF_NETWORK.NETWORK(IP) VALUES ($1) RETURNING ID`
	err = _tx.QueryRow(insert_new_network, _network_name).Scan(&id_network)
	return id_network, err
}

/*
* @param _tx, the connector to the database
* @param _id_channel, the id of the channel
* @param _id_network, the id of the network
* @return last block number or error
 */
func Query_last_block(_tx *sql.Tx, _id_channel int, _id_network int) (id_last_block int, err error) {
	fmt.Println(_id_channel)
	fmt.Println(_id_network)
	query_last_block := `SELECT MAX(BLOCK_NUMBER) FROM HLF_NETWORK.BLOCK WHERE ID_CHANNEL=$1 AND ID_NETWORK=$2`
	err = _tx.QueryRow(query_last_block, _id_channel, _id_network).Scan(&id_last_block)
	return id_last_block, err
}

/*
* @param _gateway, the gateway for connecting with the channel
* @param _channel_name, the name of the channel
* @param _id_last_block, the id of the last block
* @return if it is delayed or not, the error and the block from where we should start
 */
func Grab_next_block(_gateway *client.Gateway, _channel_name string, _id_last_block int) (_ bool, id_last_block int, err error) {
	fmt.Println(_id_last_block)
	id_last_block = _id_last_block
	gate := _gateway.GetNetwork(_channel_name)
	contract := gate.GetContract("qscc")
	_, err = contract.EvaluateTransaction("GetBlockByNumber", _channel_name, fmt.Sprintf("%v", _id_last_block+1))
	if err != nil {
		_, id_last_block, err = Grab_next_block(_gateway, _channel_name, id_last_block-1)
		if err != nil {
			return false, 0, fmt.Errorf("error getting the given block by number %v", err)
		}
	}
	return true, id_last_block, nil
}
