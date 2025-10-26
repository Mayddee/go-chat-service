package message

import "time"

type Message struct {
	ID             int64     `db:"id"`
	ConversationID int64     `db:"conversation_id"`
	SenderID       int64     `db:"sender_id"`
	Text           string    `db:"text"`
	CreatedAt      time.Time `db:"created_at"`
}