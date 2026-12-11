// The rbac package is the sole source of effective permission rules:
// (permissions from a role OR an 'allow' override) AND NO 'deny' override.
package rbac

import "gorm.io/gorm"

type Permission struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

const effective = `
FROM permissions p
WHERE (
	EXISTS (SELECT 1 FROM user_roles ur
	        JOIN role_permissions rp ON rp.role_id = ur.role_id
	        WHERE ur.user_id = @user AND rp.permission_id = p.id)
	OR EXISTS (SELECT 1 FROM user_permission_overrides o
	        WHERE o.user_id = @user AND o.permission_id = p.id AND o.effect = 'allow')
)
AND NOT EXISTS (SELECT 1 FROM user_permission_overrides o
	WHERE o.user_id = @user AND o.permission_id = p.id AND o.effect = 'deny')
`

func args(userID uint64) map[string]any {
	return map[string]any{"user": userID}
}

// List returns all effective permissions belonging to the user.
func List(db *gorm.DB, userID uint64) ([]Permission, error) {
	rows := []Permission{}
	err := db.Raw("SELECT p.id, p.name, p.code "+effective+" ORDER BY p.code", args(userID)).
		Scan(&rows).Error
	return rows, err
}

// Has checks a single permission based on its code.
func Has(db *gorm.DB, userID uint64, code string) (bool, error) {
	params := args(userID)
	params["code"] = code

	var count int64
	err := db.Raw("SELECT COUNT(*) "+effective+" AND p.code = @code", params).
		Scan(&count).Error
	return count > 0, err
}
