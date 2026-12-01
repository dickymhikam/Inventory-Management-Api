package handler

import (
	"encoding/json"
	"inventory-api/internal/model"
	"inventory-api/internal/service"
	"net/http"
	"strconv"
)

type MovementHandler struct {
	movementService service.MovementService
}

func NewMovementHandler(movementService service.MovementService) *MovementHandler {
	return &MovementHandler{
		movementService: movementService,
	}
}

func (handler *MovementHandler) createMovement(
	writer http.ResponseWriter,
	request *http.Request,
) {
	var movement model.Movements

	err := json.NewDecoder(request.Body).Decode(&movement)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	err = handler.movementService.CreateMovement(
		request.Context(),
		&movement,
	)
	if err != nil {
		http.Error(writer, "Failed Create Movement", http.StatusBadRequest)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "Successfully Create Movement",
		"data" : movement,
	})
}

func (handler *MovementHandler) updateMovement(
	writer http.ResponseWriter, 
	request *http.Request,
) {
	var movement model.Movements

	movementID, err := strconv.ParseUint(request.PathValue("id"),10, 64)
	if err != nil {
		http.Error(writer, "Invalid Product ID", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(request.Body).Decode(&movement)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}
	
	movement.ID = movementID

	err = handler.movementService.UpdateMovement(
		request.Context(),
		&movement,
	)

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "Successfully Update Movement",
		"data" : movement,
	})
}

func (handler *MovementHandler) deleteMovement(
	writer http.ResponseWriter,
	request *http.Request,
) {
	var movement model.Movements

	movementID, err := strconv.ParseUint(request.PathValue("id"),10,64 )
	if err != nil {
		http.Error(writer, "Invalid Movement ID", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(request.Body).Decode(&movement)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	movement.ID = movementID

	err = handler.movementService.DeleteMovement(
		request.Context(),
		&movement,
	)
	if err != nil {
		http.Error(writer,"Invalid to Delete Movement", http.StatusBadRequest)
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "Successfully Delete Movement",
		"data" : movement, 
	})
}