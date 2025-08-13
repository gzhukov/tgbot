package mattermost

import (
	"encoding/json"
	"io"
	"net/http"
)

type MattermostController struct {
	mm *MattermostApp
}

func NewMattermostController(mm *MattermostApp) *MattermostController {
	return &MattermostController{mm: mm}
}

type SuccessResponse struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"Operation completed successfully"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"Something went wrong"`
}

type UpdateMessageStateContextRequest struct {
	// Context struct
	Context struct {
		// Mattermost Post ID
		MessageID string `json:"message_id"`
		// Message state
		State string `json:"state"`
	} `json:"context" binding:"required"`
}

// MattermostUpdateMessageState godoc
// @Summary Update mm message state
// @Description Update message state in database and mark message in mm with emoji
// @Tags mattermost
// @Accept json
// @Produce json
// @Param context body UpdateMessageStateContextRequest true "Update Message State Context"
// @Success 201 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /mattermost/update-message-state [post]
func (mc *MattermostController) MattermostUpdateMessageState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error reading request body"})
		return
	}
	defer r.Body.Close()

	var input UpdateMessageStateContextRequest
	if err := json.Unmarshal(body, &input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error parsing JSON"})
		return
	}

	mc.mm.logger.Debug().Interface("input", input).Msg("Input body")

	if (input.Context.MessageID == "" || input.Context.State == "") {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Error parsing JSON: empty value"})
		return
	}

	if message, err := mc.mm.db.GetMessages(input.Context.MessageID); err != nil || len(message) == 0 {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Cannot find message in DB"})
		return
	}

	if err := mc.mm.db.UpdateMessageState(input.Context.MessageID, input.Context.State); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Cannot update message in DB"})
		return
	}

	if err:= mc.mm.markPostWithReaction(input.Context.MessageID, "white_check_mark"); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Cannot mark message in MM"})
		return	
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(SuccessResponse{
		Status:  "success",
		Message: "Message state updated successfully",
	})
}