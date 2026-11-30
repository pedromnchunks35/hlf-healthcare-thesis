package reads

import (
	"fmt"
	connector "hlf-block-explorer/db_connector"
	"hlf-block-explorer/db_connector/reads/controller/network"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)

func IsConnectionAlive(db *connector.Db) (error, bool) {
	err := db.Connection.Ping()
	if err != nil {
		return fmt.Errorf("error pinging the db %v", err), false
	}
	return nil, true
}

func AreWeDelayed(_db *connector.Db, _network_name string, _channel_name string, _gateway *client.Gateway) (bool, int, error) {
	return network.Are_we_delayed_controller(_db, _network_name, _channel_name, _gateway)
}
