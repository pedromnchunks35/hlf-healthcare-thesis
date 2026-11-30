package start

import (
	"fmt"
	c "hlf-block-explorer/connection"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/reads"
	"hlf-block-explorer/events"
	"hlf-block-explorer/events/eventModels"
	"hlf-block-explorer/utils"
	"log"
)

/*
* @_path, this is the path for the yaml configuration
* @ _seconds_delay, this is the delay between actually trying to push information from channels
* @returns an error which can be like structural or nothing if it is a simple error
 */
func Start_listening_for_events_controller(_path string, _seconds_delay int) (err error) {
	config, err := utils.ReadYamlFile(_path)
	if err != nil {
		log.Fatalf("error reading yaml file %v", err)
	}

	gateway, err := c.CreateConnection(
		config.Network.Tls_ca_cert_path,
		config.Network.Network_gateway_ip,
		config.Network.Client_cert_path,
		config.Network.Org_msp,
		config.Network.Keystore_path,
	)
	if err != nil {
		log.Fatalf("Error creating the connection %v", err)
	}
	defer gateway.Close()

	new_db := &db_connector.Db{}
	err = new_db.CreateConnection()
	if err != nil {
		log.Fatalf("Error creating the connection %v", err)
	}

	//? Start getting the channels
	channelsYaml := config.Network.Channels
	event_channels := []*eventModels.Channel_Event{}
	for i := 0; i < len(channelsYaml); i++ {
		//? Current yaml config channel
		current_channel_yaml := channelsYaml[i]

		//? Get the info to check if we are deallyed or not
		are_we_delayed, id_last_block, err := reads.AreWeDelayed(
			new_db,
			config.Network.Network_gateway_ip,
			current_channel_yaml.Channel_obj.Channel_name,
			gateway)
		if err != nil {
			return err
		}

		//? Get channel
		channel := gateway.GetNetwork(current_channel_yaml.Channel_obj.Channel_name)

		//? Get channel of type block and build it
		block_channel, err := Get_channel_block(are_we_delayed, channel, id_last_block)
		if err != nil {
			fmt.Printf("error trying to listen to block events for the channel %v with error %v", current_channel_yaml.Channel_obj.Channel_name, err)
		} else {
			event_channels = Add_block_channel(event_channels, block_channel, current_channel_yaml.Channel_obj.Channel_name)
		}

		//? Get channel of type block filtered
		filtered_block_channel, err := Get_channel_filtered_block(are_we_delayed, channel, id_last_block)
		if err != nil {
			fmt.Printf("error trying to listen to filtered events for the channel %v with error %v", current_channel_yaml.Channel_obj.Channel_name, err)
		} else {
			event_channels = Add_filtered_block_channel(event_channels, filtered_block_channel, current_channel_yaml.Channel_obj.Channel_name)
		}

		//? Get chaincodes
		chaincodes := current_channel_yaml.Channel_obj.Chaincodes

		//? Get events per chaincode
		for j := 0; j < len(chaincodes); j++ {
			current_chaincode_yaml := chaincodes[j]
			chaincode_event_channel, err := Get_channel_chaincode_channel(are_we_delayed, channel, id_last_block, current_chaincode_yaml)
			if err != nil {
				fmt.Printf("error trying to listen to chaincode %v events for the channel %v", current_channel_yaml, current_channel_yaml.Channel_obj.Channel_name)
			} else {
				event_channels = Add_chaincode_event_channel(event_channels, chaincode_event_channel, current_channel_yaml.Channel_obj.Channel_name, current_chaincode_yaml)
			}
		}

	}
	//? Put this channels in the main object
	channel_config_wrapper := &eventModels.Channels_Event{}
	channel_config_wrapper.CreateChannels(event_channels)

	//? Start the listening
	fmt.Println("Listening to the events")

	//? This is to start listening
	events.ListenChannels(_seconds_delay, new_db, channel_config_wrapper, gateway, config.Network.Network_gateway_ip)

	err = nil
	return err
}
