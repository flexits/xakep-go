package handlers

import (
	"encoding/json"
	"hermes/server/internal/services"
	"hermes/shared/models"
	"log"
	"net/http"
	"time"
)

type DockHandler struct {
	beaconsSrv  *services.BeaconInfoService
	commandsSrv *services.CommandQueueService
}

func NewDockHandler(b *services.BeaconInfoService, c *services.CommandQueueService) *DockHandler {
	return &DockHandler{
		beaconsSrv:  b,
		commandsSrv: c,
	}
}

func (d *DockHandler) HandleDock(w http.ResponseWriter, req *http.Request) {
	var requestData models.BeaconRequest
	err := json.NewDecoder(req.Body).Decode(&requestData)
	if err != nil {
		log.Println("Beacon from unknown implant")
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	log.Printf("Beacon %d from %X", requestData.Payload, requestData.Id)

	d.beaconsSrv.RecordRequest(&requestData, time.Now())

	if oc, ok := d.commandsSrv.GetNextByBeaconId(requestData.Id); ok {
		w.Header().Set("Content-Type", "application/json")
		response := models.BeaconResponse{
			Opcode: oc,
		}
		json.NewEncoder(w).Encode(response)
	}
}
