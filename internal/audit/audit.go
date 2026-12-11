// The audit package logs user activity using the observer pattern:
// an event source (GORM callbacks, authentication, middleware) creates an Entry,
// which is then passed on to all registered Observers.
package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	ActionCreated      = "created"
	ActionUpdated      = "updated"
	ActionUpserted     = "upserted"
	ActionDeleted      = "deleted"
	ActionLogin        = "auth.login"
	ActionLoginFailed  = "auth.login_failed"
	ActionLogout       = "auth.logout"
	ActionRefresh      = "auth.refresh"
	ActionAccessDenied = "access.denied"
)

// An entry is a row in the activity logs table.
type Entry struct {
	ID          uint64          `gorm:"primaryKey" json:"id"`
	UserID      *uint64         `json:"user_id"`
	UserEmail   string          `json:"user_email"`
	Action      string          `json:"action"`
	Entity      string          `json:"entity"`
	EntityID    string          `json:"entity_id"`
	Description string          `json:"description"`
	OldValues   json.RawMessage `gorm:"type:jsonb" json:"old_values"`
	NewValues   json.RawMessage `gorm:"type:jsonb" json:"new_values"`
	IPAddress   string          `json:"ip_address"`
	UserAgent   string          `json:"user_agent"`
	Method      string          `json:"method"`
	Path        string          `json:"path"`
	RequestID   string          `json:"request_id"`
	CreatedAt   time.Time       `json:"created_at"`
}

func (Entry) TableName() string { return "activity_logs" }

// An actor is the entity—and the origin—of an ongoing request.
type Actor struct {
	UserID    uint64
	Email     string
	IPAddress string
	UserAgent string
	Method    string
	Path      string
	RequestID string
}

type actorKey struct{}

func WithActor(ctx context.Context, actor *Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

// ActorFrom returns nil outside of an HTTP request.
func ActorFrom(ctx context.Context) *Actor {
	if ctx == nil {
		return nil
	}
	actor, _ := ctx.Value(actorKey{}).(*Actor)
	return actor
}

// The observer receives every entry. The database uses the currently active transaction.
type Observer interface {
	Observe(db *gorm.DB, entry Entry) error
}

// DatabaseObserver saves an Entry to the activity_logs table.
type DatabaseObserver struct{}

func (DatabaseObserver) Observe(db *gorm.DB, entry Entry) error {
	return db.Session(&gorm.Session{NewDB: true}).Create(&entry).Error
}

// SecurityLogObserver copies security events to an application log file.
type SecurityLogObserver struct{ Logger *slog.Logger }

func (o SecurityLogObserver) Observe(_ *gorm.DB, entry Entry) error {
	if entry.Action == ActionLoginFailed || entry.Action == ActionAccessDenied {
		o.Logger.Warn("Security event",
			"action", entry.Action,
			"user_email", entry.UserEmail,
			"description", entry.Description,
			"ip", entry.IPAddress,
			"request_id", entry.RequestID,
		)
	}
	return nil
}

// Populate the Entry with actor data from the context.
func fill(ctx context.Context, entry *Entry) {
	actor := ActorFrom(ctx)
	if actor == nil {
		return
	}
	if entry.UserID == nil && actor.UserID != 0 {
		id := actor.UserID
		entry.UserID = &id
	}
	if entry.UserEmail == "" {
		entry.UserEmail = actor.Email
	}
	entry.IPAddress = clip(actor.IPAddress, 64)
	entry.UserAgent = clip(actor.UserAgent, 255)
	entry.Method = clip(actor.Method, 10)
	entry.Path = clip(actor.Path, 255)
	entry.RequestID = clip(actor.RequestID, 64)
}

// Ensure that the values ​​sent by the client remain within the capacity of the VARCHAR column.
func clip(value string, max int) string {
	runes := []rune(strings.ToValidUTF8(value, ""))
	if len(runes) > max {
		runes = runes[:max]
	}
	return string(runes)
}

// Records non-CRUD events (logins, access denials, and the like).
// Failure to record an event does not cause the request to fail.
func Record(db *gorm.DB, entry Entry) {
	plugin, ok := db.Config.Plugins[pluginName].(*Plugin)
	if !ok {
		return
	}
	if err := plugin.publish(db, entry); err != nil {
		slog.Error("Failed to record activity", "action", entry.Action, "error", err)
	}
}

func (p *Plugin) publish(db *gorm.DB, entry Entry) error {
	fill(db.Statement.Context, &entry)
	entry.UserEmail = clip(entry.UserEmail, 150)

	for _, observer := range p.observers {
		if err := observer.Observe(db, entry); err != nil {
			return err
		}
	}
	return nil
}
