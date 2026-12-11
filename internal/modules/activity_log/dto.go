package activity_log

import "time"

type Filter struct {
	UserID   uint64     `form:"user_id"`
	Action   string     `form:"action"`
	Entity   string     `form:"entity"`
	EntityID string     `form:"entity_id"`
	From     *time.Time `form:"from" time_format:"2006-01-02T15:04:05Z07:00"`
	To       *time.Time `form:"to" time_format:"2006-01-02T15:04:05Z07:00"`
	Page     int        `form:"page" binding:"omitempty,min=1,max=100000"`
	Limit    int        `form:"limit" binding:"omitempty,min=1,max=100"`
}
