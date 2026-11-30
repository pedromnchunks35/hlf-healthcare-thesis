package utils

import (
	"fmt"
	c "hlf-block-explorer/connection"
	"hlf-block-explorer/db_connector"
	"hlf-block-explorer/utils"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)

func Init_db() (db *db_connector.Db, err error) {
	db = &db_connector.Db{}
	err = db.CreateConnection()
	if err != nil {
		return nil, fmt.Errorf("should not throw a error at this point")
	}
	return db, err
}

func Init_gateway(_path string) (gateway *client.Gateway, err error) {
	config, err := utils.ReadYamlFile(_path)
	if err != nil {
		return nil, err
	}
	//? Making a connection
	gateway, err = c.CreateConnection(
		config.Network.Tls_ca_cert_path,
		config.Network.Network_gateway_ip,
		config.Network.Client_cert_path,
		config.Network.Org_msp,
		config.Network.Keystore_path,
	)
	if err != nil {
		return nil, err
	}
	return gateway, err
}
