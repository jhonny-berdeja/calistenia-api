package groups_users

import "time"

// GroupUser maps to the calistenia.groups_users table.
type GroupUser struct {
	GroupID   int64     `db:"id_group"`
	UserID    int64     `db:"id_user"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
