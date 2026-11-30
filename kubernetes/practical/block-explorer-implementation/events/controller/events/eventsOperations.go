package events

import (
	"encoding/json"
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/mutations"
	"hlf-block-explorer/models"
	"hlf-block-explorer/wrapper"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-protos-go-apiv2/common"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
)

/*
* @param _block_event, this is literrally the channel that will pass the event
* @param _db, which is the db connection
* @param _ip_address, this is the ip address to make the connection to the peer
* @param _channel_name, this is the name of the channel in the hlf
* @param _type_channel, this is the type of the event channel that we are listening
* @param _delay_seconds, this is the time that the listener will wait before going to another listening
* @return nothing, it will just listen
 */
func Listen_for_block(_block_event <-chan *common.Block, _db *db_connector.Db, _ip_address string, _channel_name string, _type_channel string, _delay_seconds int) {
	select {
	case msg := <-_block_event:
		jsonData, _ := json.MarshalIndent(msg, "", "    ")
		wrapped_block := wrapper.Wrap_Block_Event(msg, _ip_address, _channel_name)
		err := mutations.InsertBlock(_db, wrapped_block, true)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Printf("Receiving the following message: %v \n from the channel %v  of type %v \n", string(jsonData), _channel_name, _type_channel)
		}
	case <-time.After(time.Duration(_delay_seconds) * time.Second):
		fmt.Printf("Skipping the channel %v of type %v after waiting %v seconds \n", _channel_name, _type_channel, _delay_seconds)
	}
}

/*
* @param _chaincode_event, this is the channel of the events
* @param _db, the database connection
* @param _channel_name, the name of the channel
* @param _type_channel, the type of the event chnanel that we are listening
* @param _chaincode_name, this is the chaincode name
* @param _delay_seconds, this is the time that the listener will wait before going to another listening
* @return nothing, it will just listen
 */
func Listen_for_chaincode_events(_chaincode_event <-chan *client.ChaincodeEvent, _db *db_connector.Db, _channel_name string, _type_channel string, _chaincode_name string, _delay_seconds int) {
	select {
	case msg := <-_chaincode_event:
		jsonData, _ := json.MarshalIndent(msg, "", "    ")
		wrapped_chaincode_event := wrapper.Wrapper_chaincode_events(msg)
		wrapped_chaincode_event_list := []*models.Chaincode_Event{}
		wrapped_chaincode_event_list = append(wrapped_chaincode_event_list, wrapped_chaincode_event)
		err := mutations.InsertChaincodeEvents(_db, wrapped_chaincode_event_list, true)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Printf("Receiving the following message: %v \n from the channel %v which chaincode is %v of type %v \n", jsonData, _channel_name, _chaincode_name, _type_channel)
		}
	case <-time.After(time.Duration(_delay_seconds) * time.Second):
		fmt.Printf("Skipping the channel %v of type %v which chaincode is %v after waiting %v seconds \n", _channel_name, _type_channel, _chaincode_name, _delay_seconds)
	}
}

/*
* @param _filtered_block_event, the event channel to grab filtered block events
* @param _gateway, the gateway to connect to the peer
* @param _db, the db connector
* @param _channel_name, the name of the channel
* @param _channel_type, the type of the channel
* @param _delay_seconds, the delay in terms of seconds
* @return nothing, it will just listen
 */
func Listen_for_filtered_block(_filtered_block_event <-chan *peer.FilteredBlock, _gateway *client.Gateway, _db *db_connector.Db, _channel_name string, _channel_type string, _delay_seconds int) {
	select {
	case msg := <-_filtered_block_event:
		jsonData, _ := json.MarshalIndent(msg, "", "    ")
		transactions_ids := []string{}
		if msg.FilteredTransactions != nil {
			for j := 0; j < len(msg.FilteredTransactions); j++ {
				transactions_ids = append(transactions_ids, msg.FilteredTransactions[j].Txid)
			}
		}
		transactions, err := wrapper.Wrapper_transaction(_gateway, int(msg.Number), transactions_ids, msg.ChannelId)
		if err != nil {
			fmt.Println(err)
		} else {
			err := mutations.InsertTransactions(_db, transactions, true)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Printf("Receiving the following message: %v \n from the channel %v  of type %v \n", string(jsonData), _channel_name, _channel_type)
			}
		}
	case <-time.After(time.Duration(_delay_seconds) * time.Second):
		fmt.Printf("Skipping the channel %v of type %v after waiting %v seconds \n", _channel_name, _channel_type, _delay_seconds)
	}
}
