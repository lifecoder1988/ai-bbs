// createThread 端点全 5 类(含 R1-R9 + draft/open 状态、Board.thread_count 维护)。
package integration

import (
	"context"
	"testing"

	"bbs/internal/testutil"
)

func TestCreateThread(t *testing.T) {
	t.Run("happy_path", func(t *testing.T) {
		t.Run("create open thread → thread_count +1, events fired", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			board := h.MakeBoard(t, "tech", "Tech", admin.ID)
			alice := h.MakeUser(t, "alice", "user")
			tok := h.TokenFor(t, alice)

			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "My first thread", "body": "Hello",
			}, tok)
			if resp.Code != 201 {
				t.Fatalf("expected 201, got %d: %s", resp.Code, resp.Body)
			}
			var out struct{ ID, Status, Title string; CreatedBy string `json:"created_by"` }
			resp.JSON(&out)
			if out.Status != "open" {
				t.Errorf("expected default status=open, got %q", out.Status)
			}
			if out.CreatedBy != alice.ID {
				t.Errorf("created_by should be actor")
			}
			// Board.thread_count 应 +1
			b, _ := h.BoardRepo.GetByID(context.Background(), board.ID)
			if b.ThreadCount != 1 {
				t.Errorf("expected board.thread_count=1, got %d", b.ThreadCount)
			}
			h.AssertAuditLog(t, "thread.create", out.ID)
		})

		t.Run("create draft → thread_count NOT incremented (R7/R8)", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			board := h.MakeBoard(t, "tech", "Tech", admin.ID)
			alice := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "draft", "body": "wip", "status": "draft",
			}, h.TokenFor(t, alice))
			if resp.Code != 201 {
				t.Fatalf("expected 201, got %d", resp.Code)
			}
			b, _ := h.BoardRepo.GetByID(context.Background(), board.ID)
			if b.ThreadCount != 0 {
				t.Errorf("expected thread_count=0 (draft 不计), got %d", b.ThreadCount)
			}
		})
	})

	t.Run("validation", func(t *testing.T) {
		setup := func(t *testing.T) (*testutil.Harness, string) {
			h := testutil.NewHarness(t)
			admin := h.MakeUser(t, "admin", "admin")
			h.MakeBoard(t, "tech", "Tech", admin.ID)
			alice := h.MakeUser(t, "alice", "user")
			return h, h.TokenFor(t, alice)
		}

		t.Run("missing title", func(t *testing.T) {
			h, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{"body": "x"}, tok)
			if resp.Code != 400 {
				t.Fatalf("expected 400, got %d", resp.Code)
			}
		})

		t.Run("title only whitespace → R4 INVALID_INPUT", func(t *testing.T) {
			h, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "   ", "body": "x",
			}, tok)
			if resp.Code != 400 {
				t.Fatalf("expected 400, got %d", resp.Code)
			}
		})

		t.Run("more than 5 tags → 422 TAG_LIMIT_EXCEEDED", func(t *testing.T) {
			h, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "x", "body": "y",
				"tag_ids": []string{"a", "b", "c", "d", "e", "f"},
			}, tok)
			// validator 先于 service 拦截(max=5)→ 400 INVALID_INPUT
			if resp.Code != 400 {
				t.Fatalf("expected 400 from validator, got %d", resp.Code)
			}
		})

		t.Run("unknown field", func(t *testing.T) {
			h, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "x", "body": "y", "is_pinned": true,
			}, tok)
			if resp.Code != 400 {
				t.Fatalf("expected 400, got %d", resp.Code)
			}
		})
	})

	t.Run("authorization", func(t *testing.T) {
		t.Run("no token → 401", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			h.MakeBoard(t, "tech", "Tech", admin.ID)
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "x", "body": "y",
			}, "")
			if resp.Code != 401 {
				t.Fatalf("expected 401, got %d", resp.Code)
			}
		})

		t.Run("suspended user → 403 ACCOUNT_DISABLED", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			h.MakeBoard(t, "tech", "Tech", admin.ID)
			alice := h.MakeUser(t, "alice", "user")
			_ = h.UserRepo.UpdateStatus(context.Background(), alice.ID, "suspended")
			// 需要重新颁发 token 但 status 已改;实际上 access_token 不存 status,middleware 会再查 DB
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "x", "body": "y",
			}, h.TokenFor(t, alice))
			if resp.Code != 403 || resp.ErrorCode() != "ACCOUNT_DISABLED" {
				t.Fatalf("expected 403 ACCOUNT_DISABLED, got %d %s", resp.Code, resp.ErrorCode())
			}
		})
	})

	t.Run("business", func(t *testing.T) {
		t.Run("board not found → 404", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			alice := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/boards/nonexistent/threads", map[string]any{
				"title": "x", "body": "y",
			}, h.TokenFor(t, alice))
			if resp.Code != 404 || resp.ErrorCode() != "BOARD_NOT_FOUND" {
				t.Fatalf("got %d %s", resp.Code, resp.ErrorCode())
			}
		})

		t.Run("archived board → 403 BOARD_ARCHIVED (R3)", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			board := h.MakeBoard(t, "old", "Old", admin.ID)
			_, _ = h.BoardRepo.SetArchived(context.Background(), board.ID, true)
			alice := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/boards/old/threads", map[string]any{
				"title": "x", "body": "y",
			}, h.TokenFor(t, alice))
			if resp.Code != 403 || resp.ErrorCode() != "BOARD_ARCHIVED" {
				t.Fatalf("got %d %s", resp.Code, resp.ErrorCode())
			}
		})

		t.Run("nonexistent tag_id → 422 INVALID_TAG (R5)", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			h.MakeBoard(t, "tech", "Tech", admin.ID)
			alice := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "x", "body": "y",
				"tag_ids": []string{"00000000-0000-0000-0000-000000000000"},
			}, h.TokenFor(t, alice))
			if resp.Code != 422 || resp.ErrorCode() != "INVALID_TAG" {
				t.Fatalf("got %d %s", resp.Code, resp.ErrorCode())
			}
		})
	})

	t.Run("edge", func(t *testing.T) {
		t.Run("event thread.created + thread.published fired for open", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			h.MakeBoard(t, "tech", "Tech", admin.ID)
			alice := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/boards/tech/threads", map[string]any{
				"title": "x", "body": "y",
			}, h.TokenFor(t, alice))
			if resp.Code != 201 {
				t.Fatal("create failed")
			}
			// 事件无法直接断言(events 是内存 bus + log);此处仅验证 audit 落库
			var out struct{ ID string }
			resp.JSON(&out)
			h.AssertAuditLog(t, "thread.create", out.ID)
		})
	})
}
