package audit

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	pluginName = "audit"
	beforeKey  = "audit:before"
)

// A table for which changes are automatically recorded. Add a new module table here.
var watched = map[string]bool{
	"users":                     true,
	"roles":                     true,
	"permissions":               true,
	"user_roles":                true,
	"role_permissions":          true,
	"user_permission_overrides": true,
}

// A column whose value is never stored.
var secret = map[string]bool{"password": true, "token_hash": true}

// A column whose changes alone are not considered an activity.
var ignored = map[string]bool{"updated_at": true, "last_login_at": true}

type row = map[string]any

// Plugins are GORM observers. Changes made via Exec/Raw SQL are not captured.
type Plugin struct{ observers []Observer }

func NewPlugin(observers ...Observer) *Plugin { return &Plugin{observers: observers} }

func (*Plugin) Name() string { return pluginName }

func (p *Plugin) Initialize(db *gorm.DB) error {
	c := db.Callback()
	for _, err := range []error{
		c.Create().After("gorm:create").Register("audit:created", p.created),
		c.Update().Before("gorm:update").Register("audit:before_update", p.snapshot),
		c.Update().After("gorm:update").Register("audit:updated", p.updated),
		c.Delete().Before("gorm:delete").Register("audit:before_delete", p.snapshot),
		c.Delete().After("gorm:delete").Register("audit:deleted", p.deleted),
	} {
		if err != nil {
			return err
		}
	}
	return nil
}

func tracked(db *gorm.DB) bool {
	return db.Error == nil && db.Statement.Schema != nil && watched[db.Statement.Table]
}

func (p *Plugin) created(db *gorm.DB) {
	if !tracked(db) || db.RowsAffected == 0 {
		return
	}

	action := ActionCreated
	if c, ok := db.Statement.Clauses["ON CONFLICT"]; ok {
		if conflict, ok := c.Expression.(clause.OnConflict); ok && len(conflict.DoUpdates) > 0 {
			action = ActionUpserted
		}
	}

	for _, value := range structs(db.Statement.ReflectValue) {
		data := row{}
		for _, field := range db.Statement.Schema.Fields {
			if field.DBName != "" {
				v, _ := field.ValueOf(db.Statement.Context, value)
				data[field.DBName] = v
			}
		}
		p.emit(db, action, nil, data)
	}
}

// A snapshot stores the contents of a row before it is modified or deleted.
func (p *Plugin) snapshot(db *gorm.DB) {
	if !tracked(db) {
		return
	}

	var conditions []clause.Expression
	if c, ok := db.Statement.Clauses["WHERE"]; ok {
		if where, ok := c.Expression.(clause.Where); ok {
			conditions = append(conditions, where.Exprs...)
		}
	}
	conditions = append(conditions, primaryKeys(db)...)
	if len(conditions) == 0 {
		return
	}

	rows, err := find(db, conditions)
	if err != nil {
		_ = db.AddError(fmt.Errorf("audit snapshot: %w", err))
		return
	}
	db.InstanceSet(beforeKey, rows)
}

func (p *Plugin) updated(db *gorm.DB) {
	if !tracked(db) || db.RowsAffected == 0 {
		return
	}

	for _, old := range before(db) {
		current, err := find(db, []clause.Expression{clause.Eq{Column: "id", Value: old["id"]}})
		if err != nil {
			_ = db.AddError(fmt.Errorf("audit reload: %w", err))
			return
		}
		if len(current) == 0 {
			continue
		}

		oldValues, newValues := row{"id": old["id"]}, row{"id": old["id"]}
		for column, value := range current[0] {
			if !ignored[column] && !reflect.DeepEqual(old[column], value) {
				oldValues[column], newValues[column] = old[column], value
			}
		}
		if len(newValues) > 1 {
			p.emit(db, ActionUpdated, oldValues, newValues)
		}
	}
}

func (p *Plugin) deleted(db *gorm.DB) {
	if !tracked(db) || db.RowsAffected == 0 {
		return
	}
	for _, old := range before(db) {
		p.emit(db, ActionDeleted, old, nil)
	}
}

func (p *Plugin) emit(db *gorm.DB, action string, oldValues, newValues row) {
	source := newValues
	if source == nil {
		source = oldValues
	}

	entry := Entry{
		Action:    action,
		Entity:    db.Statement.Table,
		EntityID:  entityID(source),
		OldValues: encode(oldValues),
		NewValues: encode(newValues),
	}
	// Failure to record = transaction cancelled, to ensure no changes occur without a trace.
	if err := p.publish(db.Session(&gorm.Session{NewDB: true}), entry); err != nil {
		_ = db.AddError(fmt.Errorf("audit record: %w", err))
	}
}

func find(db *gorm.DB, conditions []clause.Expression) ([]row, error) {
	rows := []row{}
	err := db.Session(&gorm.Session{NewDB: true}).
		Model(reflect.New(db.Statement.Schema.ModelType).Interface()).
		Table(db.Statement.Table).
		Clauses(clause.Where{Exprs: conditions}).
		Find(&rows).Error
	return rows, err
}

func before(db *gorm.DB) []row {
	value, _ := db.InstanceGet(beforeKey)
	rows, _ := value.([]row)
	return rows
}

func structs(value reflect.Value) []reflect.Value {
	value = reflect.Indirect(value)
	switch value.Kind() {
	case reflect.Struct:
		return []reflect.Value{value}
	case reflect.Slice, reflect.Array:
		result := make([]reflect.Value, 0, value.Len())
		for i := range value.Len() {
			result = append(result, structs(value.Index(i))...)
		}
		return result
	}
	return nil
}

// primaryKeys handles db.Save(item) or db.Delete(item) without a Where clause..
func primaryKeys(db *gorm.DB) []clause.Expression {
	var result []clause.Expression
	value := reflect.Indirect(reflect.ValueOf(db.Statement.Model))
	if value.Kind() != reflect.Struct || value.Type() != db.Statement.Schema.ModelType {
		return nil
	}
	for _, field := range db.Statement.Schema.PrimaryFields {
		if v, zero := field.ValueOf(db.Statement.Context, value); !zero {
			result = append(result, clause.Eq{Column: field.DBName, Value: v})
		}
	}
	return result
}

func entityID(data row) string {
	if id, ok := data["id"]; ok {
		return fmt.Sprint(id)
	}
	// Pivot table: combination of key columns, e.g., "user_id=4,role_id=2".
	var parts []string
	for _, column := range []string{"user_id", "role_id", "permission_id"} {
		if v, ok := data[column]; ok {
			parts = append(parts, fmt.Sprintf("%s=%v", column, v))
		}
	}
	return strings.Join(parts, ",")
}

func encode(data row) json.RawMessage {
	if data == nil {
		return nil
	}
	safe := row{}
	for column, value := range data {
		if secret[column] {
			value = "[REDACTED]"
		}
		safe[column] = value
	}
	encoded, err := json.Marshal(safe)
	if err != nil {
		return nil
	}
	return encoded
}
