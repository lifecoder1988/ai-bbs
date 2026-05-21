package handlers

import (
	"net/http"

	"bbs/internal/auth"
	"bbs/internal/httpx"
	"bbs/internal/repos"
)

// Middleware:trace_id / request_id / 可选 actor 注入。
type Middleware struct {
	jwt   *auth.JWTService
	users *repos.UserRepo
}

func NewMiddleware(j *auth.JWTService, u *repos.UserRepo) *Middleware {
	return &Middleware{jwt: j, users: u}
}

// Trace 注入 trace_id + request_id 到 ctx,response header 也回写一份。
func (m *Middleware) Trace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get("X-Trace-Id")
		if traceID == "" {
			traceID = httpx.NewTraceID()
		}
		reqID := httpx.NewReqID()
		ctx := httpx.WithTraceID(r.Context(), traceID)
		ctx = httpx.WithReqID(ctx, reqID)
		w.Header().Set("X-Trace-Id", traceID)
		w.Header().Set("X-Request-Id", reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// MaybeAuth 解析 Bearer access_token,注入 actor;无 token 不报错(用于公开端点)。
func (m *Middleware) MaybeAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.ParseBearer(r)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		claims, err := m.jwt.ParseAccess(token)
		if err != nil || claims.UserID == "" {
			next.ServeHTTP(w, r)
			return
		}
		u, err := m.users.GetByID(r.Context(), claims.UserID)
		if err != nil || u.DeletedAt.Valid {
			next.ServeHTTP(w, r)
			return
		}
		ctx := httpx.WithActor(r.Context(), &httpx.Actor{ID: u.ID, Role: u.Role, Status: u.Status})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth:必须有 actor。
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rc := httpx.CtxFromRequest(r)
		if rc.ActorID == "" {
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]any{
				"error": map[string]any{"code": "UNAUTHENTICATED", "message": "Missing or invalid token", "trace_id": rc.TraceID},
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}
