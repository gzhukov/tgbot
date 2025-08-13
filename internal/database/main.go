package database

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"

	"github.com/gzhukov/duty_bot/internal/entity"
)

type MessageDatabaseInterface interface {
	InitDB(schemaFile string) error
	CreateMessage(m entity.Message) error
	GetAllMessages() ([]entity.Message, error)
	GetMessages(messageID string) ([]entity.Message, error)
	UpdateMessageState(messageID string, state string) error
	DeleteMessage(messageID string) error
	CreateReminder(r entity.Reminder) error
	GetCurrentReminders() ([]entity.Reminder, error)
	DeleteReminder(reminderID int64) error
}

type MessageDatabase struct {
	db *sql.DB
}

func OpenMessageDatabase(db *sql.DB) MessageDatabaseInterface {
	return &MessageDatabase{
		db: db,
	}
}

func (mdb *MessageDatabase) InitDB(schemaFile string) error {
	sf, err := os.Open(schemaFile)
	if err != nil {
		return err
	}
	defer sf.Close()
	scanner := bufio.NewScanner(sf)
	scanner.Split(bufio.ScanLines)

	// Begin a transaction
	tx, err := mdb.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for scanner.Scan() {
		query := scanner.Text()
		_, err := tx.Exec(query)
		if err != nil {
			return err
		}
	}

	// Commit the transaction
	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func (mdb *MessageDatabase) CreateMessage(m entity.Message) error {
	_, err := mdb.db.Exec(
		"INSERT INTO messages (message_id, chat_id, text, state) VALUES ($1, $2, $3, $4)",
		m.MessageID, m.ChatID, m.MessageText, m.State,
	)
	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}
	return nil
}

func (mdb *MessageDatabase) GetAllMessages() ([]entity.Message, error) {
	rows, err := mdb.db.Query("SELECT message_id, chat_id, text, state FROM messages")
	if err != nil {
		return nil, fmt.Errorf("failed to get all messages: %w", err)
	}
	defer rows.Close()

	var messages []entity.Message
	for rows.Next() {
		var m entity.Message
		err := rows.Scan(&m.MessageID, &m.ChatID, &m.MessageText, &m.State)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, m)
	}
	return messages, nil
}

func (mdb *MessageDatabase) GetMessages(messageID string) ([]entity.Message, error) {
	rows, err := mdb.db.Query(
		"SELECT message_id, chat_id, text, state FROM messages WHERE message_id = $1", messageID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}
	defer rows.Close()

	var messages []entity.Message
	for rows.Next() {
		var m entity.Message
		err := rows.Scan(&m.MessageID, &m.ChatID, &m.MessageText, &m.State)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, m)
	}
	return messages, nil
}

func (mdb *MessageDatabase) UpdateMessageState(messageID string, state string) error {
	_, err := mdb.db.Exec(
		"UPDATE messages SET state = $1 WHERE message_id = $2", state, messageID,
	)
	if err != nil {
		return fmt.Errorf("failed to update message state: %w", err)
	}
	return nil
}

func (mdb *MessageDatabase) DeleteMessage(messageID string) error {
	_, err := mdb.db.Exec(
		"DELETE FROM messages WHERE message_id = $1", messageID,
	)
	if err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}
	return nil
}

func (mdb *MessageDatabase) CreateReminder(r entity.Reminder) error {
	_, err := mdb.db.Exec(
		"INSERT INTO reminders (message_id, chat_id, ts, is_cron, schedule) VALUES ($1, $2, $3, $4, $5)",
		r.MessageID, r.ChatID, r.Timestamp, r.IsCron, r.Schedule,
	)
	if err != nil {
		return fmt.Errorf("failed to create reminder: %w", err)
	}
	return nil
}

func (mdb *MessageDatabase) GetCurrentReminders() ([]entity.Reminder, error) {
	rows, err := mdb.db.Query(
		"SELECT id, message_id, chat_id, ts, is_cron, schedule FROM reminders WHERE is_cron OR ts <= EXTRACT(EPOCH FROM CURRENT_TIMESTAMP)",
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get current reminders: %w", err)
	}
	defer rows.Close()

	var reminders []entity.Reminder
	for rows.Next() {
		var r entity.Reminder
		err := rows.Scan(&r.ID, &r.MessageID, &r.ChatID, &r.Timestamp, &r.IsCron, &r.Schedule)
		if err != nil {
			return nil, fmt.Errorf("failed to scan reminder: %w", err)
		}
		reminders = append(reminders, r)
	}
	return reminders, nil
}

func (mdb *MessageDatabase) DeleteReminder(reminderID int64) error {
	_, err := mdb.db.Exec(
		"DELETE FROM reminders WHERE id = $1", reminderID,
	)
	if err != nil {
		return fmt.Errorf("failed to delete reminder: %w", err)
	}
	return nil
}
