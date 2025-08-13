package entity

// IM Messages (TG style) 
type Message struct {
	// Message ID
    MessageID   string `json:"message_id"`
	// Chat ID in TG or channel name in MM
    ChatID	    string `json:"chat_id"`
	// Message body
	MessageText string `json:"text"`
	// Message state for duty work
    State       string `json:"state"`
}