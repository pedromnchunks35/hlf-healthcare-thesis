package events

import (
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/events/controller/events"
	"hlf-block-explorer/events/eventModels"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)

/*
* @param _delay_seconds, the delay used to retrieve information from a given channel
* @param _db, the db connector
* @param _ip_gateway_peer, the ip gateway to access the peer
* @param _chs, the channels event wrapper
* @param _gateway, the created gateway
 */
func ListenChannels(_delay_seconds int, _db *db_connector.Db, _chs *eventModels.Channels_Event, _gateway *client.Gateway, _gateway_ip_address string) {
	events.Listen_channels_controller(_delay_seconds, _db, _chs, _gateway, _gateway_ip_address)
}
