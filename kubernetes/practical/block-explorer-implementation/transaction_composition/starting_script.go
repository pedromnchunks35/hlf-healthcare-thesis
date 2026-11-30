package transaction_composition

import (
	"hlf-block-explorer/transaction_composition/controller/start"
)

/*
* @_path, this is the path for the yaml configuration
* @ _seconds_delay, this is the delay between actually trying to push information from channels
* @returns an error which can be like structural or nothing if it is a simple error
 */
func Start_listening_for_events(_path string, _seconds_delay int) (err error) {
	return start.Start_listening_for_events_controller(_path, _seconds_delay)
}
