// HTTP 公共:RequestContext / 写 JSON / Bearer 解析 / 错误响应。
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	apierr "bbs/internal/errors"
)

type ctxKey string

const (
	keyActor   ctxKey = "actor"
	keyTraceID ctxKey = "trace_id"
	keyReqID   ctxKey = "request_id"
)

// RequestContext 给 service 用,不引入 http 概念。
type RequestContext struct {
	TraceID   string
	RequestID string
	IP        string
	UserAgent string
	ActorID   string // 空字符串表示匿名
	ActorRole string // user / moderator / admin
}

// CtxFromRequest 从 r.Context() 中重建 RequestContext。
func CtxFromRequest(r *http.Request) RequestContext {
	ctx := r.Context()
	rc := RequestContext{
		TraceID:   stringFrom(ctx, keyTraceID),
		RequestID: stringFrom(ctx, keyReqID),
		IP:        clientIP(r),
		UserAgent: r.UserAgent(),
	}
	if a := actorFromCtx(ctx); a != nil {
		rc.ActorID = a.ID
		rc.ActorRole = a.Role
	}
	return rc
}

func stringFrom(ctx context.Context, k ctxKey) string {
	if v, ok := ctx.Value(k).(string); ok {
		return v
	}
	return ""
}

func clientIP(r *http.Request) string {
	if x := r.Header.Get("X-Forwarded-For"); x != "" {
		if i := strings.IndexByte(x, ','); i > 0 {
			return strings.TrimSpace(x[:i])
		}
		return strings.TrimSpace(x)
	}
	if r.RemoteAddr != "" {
		if i := strings.LastIndexByte(r.RemoteAddr, ':'); i > 0 {
			return r.RemoteAddr[:i]
		}
	}
	return ""
}

// Actor 携带在 ctx 里的当前登录用户信息(handler middleware 注入)。
type Actor struct {
	ID     string
	Role   string
	Status string
}

func actorFromCtx(ctx context.Context) *Actor {
	a, _ := ctx.Value(keyActor).(*Actor)
	return a
}

func WithActor(ctx context.Context, a *Actor) context.Context { return context.WithValue(ctx, keyActor, a) }
func WithTraceID(ctx context.Context, id string) context.Context { return context.WithValue(ctx, keyTraceID, id) }
func WithReqID(ctx context.Context, id string) context.Context   { return context.WithValue(ctx, keyReqID, id) }

func NewTraceID() string { return strings.ReplaceAll(uuid.NewString(), "-", "")[:16] }
func NewReqID() string   { return uuid.NewString() }

// WriteJSON 写 200 + body。
func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

// WriteError 把 BusinessError 包成 ErrorEnvelope。
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var be *apierr.BusinessError
	if errors.As(err, &be) {
		WriteJSON(w, be.Status, apierr.AsEnvelope(be, stringFrom(r.Context(), keyTraceID)))
		return
	}
	WriteJSON(w, http.StatusInternalServerError, apierr.AsEnvelope(
		apierr.New("INTERNAL", 500, "internal server error"),
		stringFrom(r.Context(), keyTraceID),
	))
}

// DecodeJSON 解 body;严格(未知字段 → 400 INVALID_INPUT)。
func DecodeJSON(r *http.Request, out any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return apierr.InvalidInput(err.Error())
	}
	return nil
}

// ParseBearer 取 access_token 字符串。
func ParseBearer(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return "", false
	}
	return strings.TrimPrefix(h, "Bearer "), true
}

func IdempotencyKey(r *http.Request) string { return r.Header.Get("Idempotency-Key") }
