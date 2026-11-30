package main

import (
	"hlf-block-explorer/transaction_composition"
)

func main() {
	transaction_composition.Start_listening_for_events("./gateway_config.yaml", 5)
}
