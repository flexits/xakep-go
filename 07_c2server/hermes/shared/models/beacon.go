package models

import "hermes/shared/commands"

type BeaconRequest struct {
	Id      uint16
	Payload uint16
}

type BeaconResponse struct {
	Opcode commands.Opcode
}
