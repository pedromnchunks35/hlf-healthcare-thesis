package blocks

import (
	"database/sql"
	"fmt"
	"hlf-block-explorer/models"
	"strings"
)

/**
* @param _tx, the transaction of the sql
* @param _block, the block model where we will grab the data to insert
* @return insert a channel in the db and return its id
 */
func InsertChannel(_tx *sql.Tx, _block *models.Block) (id_channel int, err error) {
	//? Insert dependencies if they not exist
	//! Channel
	query_id_channel := `SELECT ID FROM HLF_NETWORK.CHANNEL WHERE CHANNEL_NAME=$1`
	err = _tx.QueryRow(query_id_channel, _block.Channel.Channel_name).Scan(&id_channel)
	if err != nil && strings.Contains(err.Error(), "no rows in result set") {
		mutation_new_channel := `INSERT INTO HLF_NETWORK.CHANNEL (CHANNEL_NAME) VALUES ($1) RETURNING ID`
		err = _tx.QueryRow(
			mutation_new_channel,
			_block.Channel.Channel_name,
		).Scan(&id_channel)
		if err != nil {
			return 0, fmt.Errorf("error inserting the new channel %v", err)
		}
	} else if err != nil {
		return 0, fmt.Errorf("error querying the channel id %v", err)
	}
	return id_channel, nil
}

/**
* @param _tx, the transaction of the sql
* @param _block, the block model where we will grab the data to insert
* @return insert network (ip) and return its id
 */
func InsertNetwork(tx *sql.Tx, _block *models.Block) (id_network int, err error) {
	query_id_network := `SELECT ID FROM HLF_NETWORK.NETWORK WHERE IP=$1`
	err = tx.QueryRow(
		query_id_network,
		_block.Network.Ip,
	).Scan(&id_network)
	if err != nil && strings.Contains(err.Error(), "no rows in result set") {
		mutation_new_network := `INSERT INTO HLF_NETWORK.NETWORK (IP) VALUES ($1) RETURNING ID`
		err = tx.QueryRow(
			mutation_new_network,
			_block.Network.Ip,
		).Scan(&id_network)
		if err != nil {
			return 0, fmt.Errorf("error inserting the new network %v", err)
		}
	} else if err != nil {
		return 0, fmt.Errorf("error adding the new network %v", err)
	}
	return id_network, err
}

/**
* @param _tx, the transaction of the sql
* @param _block, the block model where we will grab the data to insert
* @param _id_channel, the id of the channel that got inserted in the db
* @param _id_network, the id of the network that got inserted in the db
* @return Insert a whole block in the database
 */
func InsertBlock(tx *sql.Tx, _block *models.Block, _id_channel int, _id_network int) (id_block int, err error) {
	mutation_insert_block := `INSERT INTO HLF_NETWORK.BLOCK (
		BLOCK_NUMBER,
		ID_CHANNEL,
		ID_NETWORK,
		PREV_HASH,
		NEXT_HASH,
		DATA
		) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err = tx.Exec(
		mutation_insert_block,
		_block.Block_number,
		_id_channel,
		_id_network,
		_block.Prev_hash,
		_block.Next_hash,
		_block.Data,
	)
	if err != nil {
		return 0, fmt.Errorf("error inserting the block %v", err)
	}
	return id_block, err
}
