package network

import (
	"fmt"
	connector "hlf-block-explorer/db_connector"
	"strings"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)

func Are_we_delayed_controller(_db *connector.Db, _network_name string, _channel_name string, _gateway *client.Gateway) (delayed bool, id_last_block int, err error) {
	tx, err := _db.Connection.Begin()
	defer tx.Rollback()
	if err != nil {
		return false, 0, fmt.Errorf("error beggining the transaction")
	}
	//? Query channel, in case it does not exist insert it
	id_channel, err := Query_channel(tx, _channel_name)
	if err != nil && strings.Contains(err.Error(), "no rows in result set") {
		id_channel, err = Insert_channel(tx, _channel_name)
		if err != nil {
			return false, 0, fmt.Errorf("error inserting new channel definition %v", err)
		}
	} else if err != nil {
		return false, 0, fmt.Errorf("error making a query to the channel id %v", err)
	}

	//? Query network,in case it does not exist insert it
	id_network, err := Query_channel(tx, _channel_name)
	if err != nil && strings.Contains(err.Error(), "no rows in result set") {
		id_network, err = Insert_network(tx, _network_name)
		if err != nil {
			return false, 0, fmt.Errorf("error inserting new network definition %v", err)
		}
	} else if err != nil {
		return false, 0, fmt.Errorf("error making a query to the network id %v", err)
	}

	//? Grab last id block from db,case it does not exist return err
	id_last_block, err = Query_last_block(tx, id_channel, id_network)
	if err != nil && strings.Contains(err.Error(), "converting NULL to int is unsupported") {
		id_last_block = 0
	} else if err != nil {
		return false, 0, fmt.Errorf("error making a query to the latest block %v", err)
	}
	//? Commit what we just did
	err = tx.Commit()
	if err != nil {
		return true, 0, err
	}
	//? Check in which block we are by making this call
	return Grab_next_block(_gateway, _channel_name, id_last_block)
}
