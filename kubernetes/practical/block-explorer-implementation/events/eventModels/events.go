package eventModels

type Channel_Event struct {
	Chaincode_name string      `json:"chaincode_name"`
	Channel_name   string      `json:"channel_name"`
	Type_channel   string      `json:"type_channel"`
	Channel        interface{} `json:"channel"`
	Ip             string      `json:"ip"`
}

type Channels_Event struct {
	Channels []*Channel_Event `json:"channels"`
}

func (chs *Channels_Event) CreateChannels(_new_channels []*Channel_Event) {
	chs.Channels = _new_channels
}
