package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hermes/shared/commands"
	"hermes/shared/models"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	const (
		serverAddress  = "http://localhost:8080/dock"
		beaconId       = 0xDEAF
		beaconTimeout  = 3 * time.Second
		beaconInterval = 1 * time.Second
	)

	client := &http.Client{
		Timeout: beaconTimeout,
	}

	reqBody := &models.BeaconRequest{
		//Id: beaconId,
		Id: uint16(rand.IntN(65535) + 256),
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(beaconInterval)

	for {
		select {
		case <-sigChan:
			ticker.Stop()
			return
		case <-ticker.C:
			reqBody.Payload++
			jsonBytes, err := json.Marshal(reqBody)
			if err != nil {
				continue
			}
			sendBeacon(client, serverAddress, jsonBytes)
		}
	}
}

func sendBeacon(client *http.Client, url string, body []byte) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return
	}

	var response models.BeaconResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return
	}
	handleOpcode(response.Opcode)
}

func handleOpcode(oc commands.Opcode) {
	switch oc {
	case commands.CmdInfo:
		fmt.Println("'Info' command received")
	case commands.CmdTest:
		fmt.Println("'Test' command received")
	case commands.CmdLsal:
		fmt.Println("'ls -al' command received")
	default:
		fmt.Println("Unknown opcode received")
	}
}
