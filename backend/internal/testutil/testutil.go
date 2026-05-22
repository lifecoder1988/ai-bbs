// 集成测试基础设施。共享 MySQL(bbs_test database)+ 每个 test 跑前 truncate。
//
// 用法:
//
//	func TestXxx(t *testing.T) {
//	    h := testutil.NewHarness(t)
//	    defer h.Close()
//	    user := h.MakeUser("alice", "user")
//	    resp := h.POST(t, "/api/v1/...", body, h.TokenFor(user))
//	    require.Equal(t, 200, resp.Code)
//	}
//
// 要求:bbs_test database 存在,env BBS_TEST_DSN 指向它(默认 root:password@tcp(127.0.0.1:3306)/bbs_test...)。
package testutil

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"bbs/internal/app"
	"bbs/internal/audit"
	"bbs/internal/auth"
	"bbs/internal/db"
	"bbs/internal/events"
	"bbs/internal/handlers"
	bbslog "bbs/internal/log"
	"bbs/internal/models"
	"bbs/internal/repos"
	"bbs/internal/services"
)

// Harness 一个集成测试夹具(httptest.Server + 完整 DI 树)。
type Harness struct {
	DB     *sqlx.DB
	Server *httptest.Server
	JWT    *auth.JWTService

	UserRepo  *repos.UserRepo
	BoardRepo *repos.BoardRepo
	ThreadRepo *repos.ThreadRepo
	PostRepo  *repos.PostRepo
	TagRepo   *repos.TagRepo
	NotifRepo *repos.NotificationRepo

	// 已创建的测试用户(便于复用)
	users map[string]*models.User
}

const (
	defaultTestDSN = "root:password@tcp(127.0.0.1:3306)/bbs_test?parseTime=true&loc=UTC&multiStatements=true"
)

// NewHarness 启 server + 清 DB。每个 test 独立 harness;tear down 时清理。
func NewHarness(t *testing.T) *Harness {
	t.Helper()

	dsn := os.Getenv("BBS_TEST_DSN")
	if dsn == "" {
		dsn = defaultTestDSN
	}

	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}

	// 跑迁移(到 backend/migrations)。寻找相对路径:从当前 _test.go 起向上找到含 migrations 的目录
	migDir := findMigrationsDir(t)
	if err := db.Migrate(conn, migDir); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}
	truncateAll(t, conn)

	logger := bbslog.New("error")
	jwtSvc := auth.NewJWT("test-secret", 15*time.Minute, 24*time.Hour)
	auditSvc := audit.New(conn)
	bus := events.New(logger)

	userRepo := repos.NewUserRepo(conn)
	tokenRepo := repos.NewRefreshTokenRepo(conn)
	boardRepo := repos.NewBoardRepo(conn)
	threadRepo := repos.NewThreadRepo(conn)
	postRepo := repos.NewPostRepo(conn)
	tagRepo := repos.NewTagRepo(conn)
	notifRepo := repos.NewNotificationRepo(conn)

	notifSvc := services.NewNotification(notifRepo, userRepo, auditSvc, bus, logger)
	authSvc := services.NewAuth(userRepo, tokenRepo, jwtSvc, auditSvc, bus, logger)
	userSvc := services.NewUser(userRepo, tokenRepo, threadRepo, auditSvc, bus, logger)
	boardSvc := services.NewBoard(boardRepo, userRepo, auditSvc, bus, logger)
	tagSvc := services.NewTag(tagRepo, threadRepo, userRepo, auditSvc, bus, logger)
	threadSvc := services.NewThread(threadRepo, postRepo, boardRepo, tagRepo, userRepo, notifSvc, auditSvc, bus, logger)
	postSvc := services.NewPost(postRepo, threadRepo, userRepo, notifSvc, auditSvc, bus, logger)

	h := handlers.New(authSvc, userSvc, boardSvc, threadSvc, postSvc, tagSvc, notifSvc)
	mw := handlers.NewMiddleware(jwtSvc, userRepo)
	r := chi.NewRouter()
	app.MountRoutes(r, h, mw)

	srv := httptest.NewServer(r)

	return &Harness{
		DB:         conn,
		Server:     srv,
		JWT:        jwtSvc,
		UserRepo:   userRepo,
		BoardRepo:  boardRepo,
		ThreadRepo: threadRepo,
		PostRepo:   postRepo,
		TagRepo:    tagRepo,
		NotifRepo:  notifRepo,
		users:      map[string]*models.User{},
	}
}

func (h *Harness) Close() {
	h.Server.Close()
	_ = h.DB.Close()
}

// findMigrationsDir 从测试文件位置回溯找到 backend/migrations 目录。
func findMigrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(file)
	// dir = .../backend/internal/testutil
	// migrations = .../backend/migrations
	return filepath.Join(dir, "..", "..", "migrations")
}

// truncateAll 清空所有表(保留 schema)。FK 关系按依赖反向 truncate。
func truncateAll(t *testing.T, conn *sqlx.DB) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tables := []string{
		"audit_logs", "idempotency_keys",
		"notifications", "thread_tags", "posts", "threads",
		"tags", "boards", "refresh_tokens", "users",
	}
	if _, err := conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable FK: %v", err)
	}
	for _, tab := range tables {
		if _, err := conn.ExecContext(ctx, "TRUNCATE TABLE "+tab); err != nil {
			t.Fatalf("truncate %s: %v", tab, err)
		}
	}
	if _, err := conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable FK: %v", err)
	}
}

// ---------------- HTTP helpers ----------------

type Response struct {
	Code int
	Body []byte
	t    *testing.T
}

// JSON 解析响应 body 到任意结构。
func (r *Response) JSON(into any) {
	r.t.Helper()
	if err := json.Unmarshal(r.Body, into); err != nil {
		r.t.Fatalf("response.JSON: %v\nbody=%s", err, r.Body)
	}
}

// ErrorCode 取 ErrorEnvelope 的 code,失败返回 ""。
func (r *Response) ErrorCode() string {
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(r.Body, &env)
	return env.Error.Code
}

func (h *Harness) do(t *testing.T, method, path string, body any, token string) *Response {
	t.Helper()
	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
	}
	req, err := http.NewRequest(method, h.Server.URL+path, bytes.NewReader(reqBody))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	resp, err := h.Server.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	w.WriteHeader(resp.StatusCode)
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	return &Response{Code: resp.StatusCode, Body: buf.Bytes(), t: t}
}

func (h *Harness) GET(t *testing.T, path, token string) *Response { return h.do(t, "GET", path, nil, token) }
func (h *Harness) POST(t *testing.T, path string, body any, token string) *Response { return h.do(t, "POST", path, body, token) }
func (h *Harness) PATCH(t *testing.T, path string, body any, token string) *Response { return h.do(t, "PATCH", path, body, token) }
func (h *Harness) PUT(t *testing.T, path string, body any, token string) *Response { return h.do(t, "PUT", path, body, token) }
func (h *Harness) DELETE(t *testing.T, path string, body any, token string) *Response { return h.do(t, "DELETE", path, body, token) }

// ---------------- Fixtures ----------------

// MakeUser 直接插库,跳过 register 业务规则。返回 user(密码即 username + "-pw")。
func (h *Harness) MakeUser(t *testing.T, username, role string) *models.User {
	t.Helper()
	if u, ok := h.users[username]; ok {
		return u
	}
	hash, err := auth.HashPassword(username + "-pw")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	u := &models.User{
		ID: uuid.NewString(), Username: username, Email: username + "@example.org",
		PasswordHash: hash, DisplayName: username,
		Role: role, Status: "active",
	}
	if err := h.UserRepo.Insert(context.Background(), u); err != nil {
		t.Fatalf("insert user %s: %v", username, err)
	}
	u, _ = h.UserRepo.GetByID(context.Background(), u.ID)
	h.users[username] = u
	return u
}

// TokenFor 颁发 access_token(模拟登录)。
func (h *Harness) TokenFor(t *testing.T, u *models.User) string {
	t.Helper()
	token, _, err := h.JWT.IssueAccess(u.ID, u.Role, u.Status)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return token
}

// MakeBoard 直接插库,创建 board。
func (h *Harness) MakeBoard(t *testing.T, slug, name, creatorID string) *models.Board {
	t.Helper()
	b := &models.Board{
		ID: uuid.NewString(), Slug: slug, Name: name, CreatedBy: creatorID,
	}
	if err := h.BoardRepo.Insert(context.Background(), b); err != nil {
		t.Fatalf("insert board %s: %v", slug, err)
	}
	b, _ = h.BoardRepo.GetByID(context.Background(), b.ID)
	return b
}

// MakeThread 直接插库,创建 thread(状态可控)。
func (h *Harness) MakeThread(t *testing.T, boardID, creatorID, title, status string) *models.Thread {
	t.Helper()
	th := &models.Thread{
		ID: uuid.NewString(), BoardID: boardID, Title: title, Body: "body",
		Status: status, CreatedBy: creatorID,
	}
	if err := h.ThreadRepo.Insert(context.Background(), th); err != nil {
		t.Fatalf("insert thread: %v", err)
	}
	th, _ = h.ThreadRepo.GetByID(context.Background(), th.ID)
	return th
}

// AssertAuditLog 检查 audit_logs 表里至少存在一条满足条件的记录。
func (h *Harness) AssertAuditLog(t *testing.T, action, targetID string) {
	t.Helper()
	var n int
	err := h.DB.GetContext(context.Background(), &n,
		`SELECT COUNT(1) FROM audit_logs WHERE action = ? AND target_id = ?`,
		action, targetID,
	)
	if err != nil {
		t.Fatalf("count audit_logs: %v", err)
	}
	if n == 0 {
		t.Errorf("expected audit_log with action=%s target_id=%s, found none", action, targetID)
	}
}

// CountTable utility.
func (h *Harness) CountTable(t *testing.T, table string, where string, args ...any) int {
	t.Helper()
	q := "SELECT COUNT(1) FROM " + table
	if where != "" {
		q += " WHERE " + where
	}
	var n int
	if err := h.DB.GetContext(context.Background(), &n, q, args...); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

// 占位:silence unused if needed
var _ = strings.HasPrefix
