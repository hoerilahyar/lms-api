package activity_log

import "github.com/hoerilahyar/lms-api/internal/audit"

// ActivityLog is only written by package audit; This module is read-only.
type ActivityLog = audit.Entry
