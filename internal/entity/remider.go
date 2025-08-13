package entity

type Reminder struct {
	ID 		  int64
	MessageID string
	ChatID    string
	Timestamp int64
	IsCron    bool
	Schedule  string
}