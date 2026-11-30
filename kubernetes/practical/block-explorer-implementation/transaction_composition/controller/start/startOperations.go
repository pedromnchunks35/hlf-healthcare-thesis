package start

import (
	"context"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/events/eventModels"
	"log"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-protos-go-apiv2/common"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
)

/*
* @return Init of the db
 */
func InitDb() (err error) {
	//? Init the db
	new_db := &db_connector.Db{}
	err = new_db.CreateConnection()
	if err != nil {
		log.Fatalf("Error creating the connection %v", err)
	}
	return err
}

/*
* @param are_we_delayed, a variable that comes from the AreWeDelayed function to check if the current block that we have on the db is behind
* @param _channel, the channel for us to make the call
* @param _id_last_block, the last block id that we got from AreWeDelayed
* @return block_channel <-chan *common.Block or error
 */
func Get_channel_block(are_we_delayed bool, _channel *client.Network, _id_last_block int) (block_channel <-chan *common.Block, err error) {
	if are_we_delayed {
		block_channel, err = _channel.BlockEvents(context.Background(), client.WithStartBlock(uint64(_id_last_block)))
	} else {
		block_channel, err = _channel.BlockEvents(context.Background())
	}
	return block_channel, err
}

/*
* _event_channels, main object that comes with the listening configs
* _block_channel, the listener to grab the data
* _channel_name, the name of the channel
* @returns pointer of the new array or nothing
 */
func Add_block_channel(_event_channels []*eventModels.Channel_Event, _block_channel <-chan *common.Block, _channel_name string) []*eventModels.Channel_Event {
	channel_event := &eventModels.Channel_Event{}
	channel_event.Chaincode_name = ""
	channel_event.Channel = _block_channel
	channel_event.Channel_name = _channel_name
	channel_event.Type_channel = "block"
	_event_channels = append(_event_channels, channel_event)
	return _event_channels
}

/*
* @param are_we_delayed, a variable that comes from the AreWeDelayed function to check if the current block that we have on the db is behind
* @param _channel, the channel for us to make the call
* @param _id_last_block, the last block id that we got from AreWeDelayed
* @return block_filtered_channel <-chan *peer.FilteredBlock or error
 */
func Get_channel_filtered_block(are_we_delayed bool, _channel *client.Network, _id_last_block int) (block_filtered_channel <-chan *peer.FilteredBlock, err error) {
	if are_we_delayed {
		block_filtered_channel, err = _channel.FilteredBlockEvents(context.Background(), client.WithStartBlock(uint64(_id_last_block)))
	} else {
		block_filtered_channel, err = _channel.FilteredBlockEvents(context.Background())
	}
	return block_filtered_channel, err
}

/*
* @param _event_channels, main object that comes with the listening configs
* @param _block_channel, the listener to grab the data
* @param _channel_name, the name of the channel
* @returns pointer of the new array or nothing
 */
func Add_filtered_block_channel(_event_channels []*eventModels.Channel_Event, _block_filtered_channel <-chan *peer.FilteredBlock, _channel_name string) []*eventModels.Channel_Event {
	channel_block_filtered := &eventModels.Channel_Event{}
	channel_block_filtered.Type_channel = "block_filtered"
	channel_block_filtered.Channel_name = _channel_name
	channel_block_filtered.Chaincode_name = ""
	channel_block_filtered.Channel = _block_filtered_channel
	_event_channels = append(_event_channels, channel_block_filtered)
	return _event_channels
}

/*
* @param are_we_delayed, a variable that comes from the AreWeDelayed function to check if the current block that we have on the db is behind
* @param _channel, the channel for us to make the call
* @param _id_last_block, the last block id that we got from AreWeDelayed
* @param _chaincode_name, the name of the chaincode
* @return block_filtered_channel <-chan *peer.FilteredBlock or error
 */
func Get_channel_chaincode_channel(are_we_delayed bool, _channel *client.Network, _id_last_block int, _chaincode_name string) (chaincode_channel <-chan *client.ChaincodeEvent, err error) {
	if are_we_delayed {
		chaincode_channel, err = _channel.ChaincodeEvents(context.Background(), _chaincode_name, client.WithStartBlock(uint64(_id_last_block)))
	} else {
		chaincode_channel, err = _channel.ChaincodeEvents(context.Background(), _chaincode_name)
	}
	return chaincode_channel, err
}

/*
* @param _event_channels, main object that comes with the listening configs
* @param _chaincode_channel, the listener to grab the data
* @param _channel_name, the name of the channel
* @param _chaincode_name, the name fo the chaincode
* @returns pointer of the new array or nothing
 */
func Add_chaincode_event_channel(_event_channels []*eventModels.Channel_Event, _chaincode_channel <-chan *client.ChaincodeEvent, _channel_name string, _chaincode_name string) []*eventModels.Channel_Event {
	chaincode_event := &eventModels.Channel_Event{}
	chaincode_event.Chaincode_name = _chaincode_name
	chaincode_event.Channel = _chaincode_channel
	chaincode_event.Channel_name = _channel_name
	chaincode_event.Type_channel = "chaincode"
	_event_channels = append(_event_channels, chaincode_event)
	return _event_channels
}
