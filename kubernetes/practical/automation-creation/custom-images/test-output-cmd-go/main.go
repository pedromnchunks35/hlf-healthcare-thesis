package main

import (
	"fmt"
	"log"
	"os/exec"
)

func test() (string, error) {
	cmd := exec.Command("configtxgen", "-channelID", "channel1", "-profile", "Channel", "-outputBlock", "../blocks")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("Error making the command call %v \n %v", err, string(output))
	}
	return string(output), err
}

func main() {
	output, err := test()
	if err != nil {
		log.Fatalf("%v %v", output, err)
	}
	log.Fatalf(output)
}
