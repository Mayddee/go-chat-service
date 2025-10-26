package conversation

import "time"

type Conversation struct {
	ID        int64     `db:"id"`
	Name      *string   `db:"name"` // nil for 1-1 chat, not nil for group
	IsGroup   bool      `db:"is_group"`
	CreatedAt time.Time `db:"created_at"`
}

