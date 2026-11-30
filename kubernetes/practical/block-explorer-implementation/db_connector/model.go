package db_connector

// ? Block model
type Networks struct {
	Id int    `json:"ID"`
	Ip string `json:"IP"`
}
type Channels struct {
	Id           int    `json:"ID"`
	Id_network   int    `json:"ID_NETWORK"`
	Channel_name string `json:"CHANNEL_NAME"`
}
type Headers struct {
	Id            int    `json:"ID"`
	Block_number  int    `json:"BLOCK_NUMBER"`
	Previous_hash string `json:"PREVIOUS_HASH"`
	Data_hash     string `json:"DATA_HASH"`
}
type Data struct {
	Id int `json:"ID"`
}
type Item_Data struct {
	Id      int    `json:"ID"`
	Id_data int    `json:"ID_DATA"`
	Content string `json:"CONTENT"`
}
type Metadata struct {
	Id int `json:"ID"`
}
type Item_Metadata struct {
	Id          int    `json:"ID"`
	Id_metadata int    `json:"ID_METADATA"`
	Content     string `json:"CONTENT"`
}
type Block struct {
	Id          int `json:"ID"`
	Id_network  int `json:"ID_NETWORK"`
	Id_header   int `json:"ID_HEADER"`
	Id_data     int `json:"ID_DATA"`
	Id_metadata int `json:"ID_METADATA"`
}

// ? CHAINCODE EVENT MODEL
type Chaincode_event struct {
	Id             int    `json:"ID"`
	Id_network     int    `json:"ID_NETWORK"`
	Block_number   int    `json:"BLOCK_NUMBER"`
	Chaincode_name string `json:"CHAINCODE_NAME"`
	Event_name     string `json:"EVENT_NAME"`
	Content        string `json:"CONTENT"`
	Id_transaction string `json:"ID_TRANSACTION"`
}
