package controller

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gzhukov/duty_bot/internal/database"
	"github.com/gzhukov/duty_bot/internal/entity"
)

type MessageController struct {
	db database.MessageDatabaseInterface
}

func NewMessageController(db database.MessageDatabaseInterface) *MessageController {
	return &MessageController{db: db}
}

type SuccessResponse struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"Operation completed successfully"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"Something went wrong"`
}

// GetAllMessages godoc
// @Summary Get all messages
// @Description Retrieves all messages from the database
// @Tags messages
// @Produce json
// @Success 200 {array} entity.Message
// @Failure 500 {object} ErrorResponse
// @Router /messages [get]
func (mc *MessageController) GetAllMessages(w http.ResponseWriter, r *http.Request) {
	messages, err := mc.db.GetAllMessages()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to retrieve messages"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(messages)
}

// CreateMessage godoc
// @Summary Create a new message
// @Description Adds a new message to the database
// @Tags messages
// @Accept json
// @Produce json
// @Param message body entity.Message true "Message to create"
// @Success 201 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /messages [post]
func (mc *MessageController) CreateMessage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error reading request body"})
		return
	}
	defer r.Body.Close()

	var m entity.Message
	if err := json.Unmarshal(body, &m); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error parsing JSON"})
		return
	}

	if err := mc.db.CreateMessage(m); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Cannot create message in DB"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(SuccessResponse{
		Status:  "success",
		Message: "Message created successfully",
	})
}

type UpdateMessageStateRequest struct {
	State string `json:"state" binding:"required"`
}

// UpdateMessageState godoc
// @Summary Update message state
// @Description Updates the state of a specific message
// @Tags messages
// @Accept json
// @Produce json
// @Param messageID path string true "Message ID" example("550e8400-e29b-41d4-a716-446655440000")
// @Param input body UpdateMessageStateRequest true "New state"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /messages/{messageID}/state [put]
func (mc *MessageController) UpdateMessageState(w http.ResponseWriter, r *http.Request) {
	messageID := chi.URLParam(r, "messageID")
	w.Header().Set("Content-Type", "application/json")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error reading request body"})
		return
	}
	defer r.Body.Close()

	var state string
	var input UpdateMessageStateRequest
	if err := json.Unmarshal(body, &input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error parsing JSON"})
		return
	}

	if err := mc.db.UpdateMessageState(messageID, state); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to update message state"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SuccessResponse{
		Status:  "success",
		Message: "Message state updated successfully",
	})
}

// GetMessage godoc
// @Summary Get a message by ID
// @Description Retrieves a specific message by its ID
// @Tags messages
// @Produce json
// @Param messageID path string true "Message ID" example("550e8400-e29b-41d4-a716-446655440000")
// @Success 200 {object} entity.Message
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /messages/{messageID} [get]
func (mc *MessageController) GetMessage(w http.ResponseWriter, r *http.Request) {
	messageID := chi.URLParam(r, "messageID")
	w.Header().Set("Content-Type", "application/json")

	message, err := mc.db.GetMessages(messageID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Message not found"})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to retrieve message"})
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(message)
}

// DeleteMessage godoc
// @Summary Delete a message
// @Description Deletes a specific message by its ID
// @Tags messages
// @Param messageID path string true "Message ID" example("550e8400-e29b-41d4-a716-446655440000")
// @Success 204 "Message deleted successfully"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /messages/{messageID} [delete]
func (mc *MessageController) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	messageID := chi.URLParam(r, "messageID")
	w.Header().Set("Content-Type", "application/json")

	if _, err := mc.db.GetMessages(messageID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Message not found"})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to check message existence"})
		}
		return
	}

	if err := mc.db.DeleteMessage(messageID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Failed to delete message"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

