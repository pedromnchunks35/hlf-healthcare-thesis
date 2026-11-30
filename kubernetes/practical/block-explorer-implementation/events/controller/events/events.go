package events

import (
	"fmt"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/events/eventModels"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-protos-go-apiv2/common"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
)

/*
* @param _delay_seconds, delay seconds
* @param _db, the db connector
* @param _network, the network name
* @param chs, the events that we collected before
* @param _gateway, the gateway client
 */
func Listen_channels_controller(_delay_seconds int, _db *db_connector.Db, chs *eventModels.Channels_Event, _gateway *client.Gateway, _gateway_ip_address string) {
	for {

		for i := 0; i < len(chs.Channels); i++ {

			//? Get the data from the channels
			channel_type := chs.Channels[i].Type_channel
			channel := chs.Channels[i].Channel
			ip := _gateway_ip_address
			channel_name := chs.Channels[i].Channel_name
			chaincode_name := chs.Channels[i].Chaincode_name

			//? Listen knowing the type
			if channel_type == "block" {

				//? Listen to events
				block_event, ok := (channel).(<-chan *common.Block)
				if !ok {
					fmt.Printf("Error asserting the type for the block listening in the channel %v \n", chs.Channels[i].Channel_name)
				} else {

					//? Start Listening
					Listen_for_block(
						block_event,
						_db,
						ip,
						channel_name,
						channel_type,
						_delay_seconds,
					)

				}

			} else if channel_type == "chaincode" {

				//? Listen to chaincode events
				chaincode_event, ok := (channel).(<-chan *client.ChaincodeEvent)
				if !ok {
					fmt.Printf("Error asserting the type for the chaincode %v listening in the channel %v \n", chs.Channels[i].Chaincode_name, chs.Channels[i].Channel_name)
				} else {

					//? Start Listening
					Listen_for_chaincode_events(
						chaincode_event,
						_db,
						channel_name,
						channel_type,
						chaincode_name,
						_delay_seconds,
					)

				}

			} else {

				//? Listen to filteredblock
				filtered_block_block, ok := (channel).(<-chan *peer.FilteredBlock)
				if !ok {
					fmt.Printf("Error asserting the type for the filtered block listening in the channel %v \n", chs.Channels[i].Channel_name)
				} else {

					//? Start Listening
					Listen_for_filtered_block(
						filtered_block_block,
						_gateway,
						_db,
						channel_name,
						channel_type,
						_delay_seconds,
					)

				}
			}
		}
	}
}
