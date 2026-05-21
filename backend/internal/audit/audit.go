// 审计日志服务。每个写操作必走。
package audit

import (
	"context"
	"encoding/json"

	"github.com/jmoiron/sqlx"

	"bbs/internal/httpx"
)

type Service struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Service { return &Service{db: db} }

type Entry struct {
	ActorID       string
	TargetID      string
	TargetType    string
	Action        string
	ChangedFields []string
	Details       map[string]any
}

func (s *Service) Log(ctx context.Context, rc httpx.RequestContext, e Entry) error {
	cf, _ := json.Marshal(e.ChangedFields)
	dt, _ := json.Marshal(e.Details)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO audit_logs (actor_id, target_id, target_type, action, changed_fields, details, ip, user_agent, trace_id, request_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nullableString(e.ActorID),
		nullableString(e.TargetID),
		e.TargetType,
		e.Action,
		string(cf),
		string(dt),
		nullableString(rc.IP),
		nullableString(rc.UserAgent),
		nullableString(rc.TraceID),
		nullableString(rc.RequestID),
	)
	return err
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
