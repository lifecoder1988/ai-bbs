// createPost 端点全 5 类(含 @mention 通知链、thread.post_count 维护、parent quote)。
package integration

import (
	"context"
	"testing"

	"bbs/internal/testutil"
)

func TestCreatePost(t *testing.T) {
	setup := func(t *testing.T) (*testutil.Harness, string, string) {
		h := testutil.NewHarness(t)
		admin := h.MakeUser(t, "admin", "admin")
		board := h.MakeBoard(t, "tech", "Tech", admin.ID)
		opUser := h.MakeUser(t, "op", "user")
		thread := h.MakeThread(t, board.ID, opUser.ID, "Topic", "open")
		alice := h.MakeUser(t, "alice", "user")
		return h, thread.ID, h.TokenFor(t, alice)
	}

	t.Run("happy_path", func(t *testing.T) {
		t.Run("create + thread.post_count +1 + notify thread author", func(t *testing.T) {
			h, threadID, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{
				"body": "Hello there",
			}, tok)
			if resp.Code != 201 {
				t.Fatalf("expected 201, got %d: %s", resp.Code, resp.Body)
			}
			th, _ := h.ThreadRepo.GetByID(context.Background(), threadID)
			if th.PostCount != 1 {
				t.Errorf("expected post_count=1, got %d", th.PostCount)
			}
			if !th.LastPostAt.Valid {
				t.Errorf("expected last_post_at set")
			}
			// thread.author (op) 应收到 thread_reply notification
			opUser, _ := h.UserRepo.GetByUsername(context.Background(), "op")
			n := h.CountTable(t, "notifications", "recipient_id = ? AND type = ?", opUser.ID, "thread_reply")
			if n != 1 {
				t.Errorf("expected 1 thread_reply for op, got %d", n)
			}
		})

		t.Run("mention triggers notification", func(t *testing.T) {
			h, threadID, tok := setup(t)
			defer h.Close()
			h.MakeUser(t, "carol", "user")
			resp := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{
				"body": "hi @carol come look",
			}, tok)
			if resp.Code != 201 {
				t.Fatalf("got %d", resp.Code)
			}
			carol, _ := h.UserRepo.GetByUsername(context.Background(), "carol")
			n := h.CountTable(t, "notifications", "recipient_id = ? AND type = ?", carol.ID, "mention")
			if n != 1 {
				t.Errorf("expected 1 mention for carol, got %d", n)
			}
		})
	})

	t.Run("validation", func(t *testing.T) {
		t.Run("missing body → 400", func(t *testing.T) {
			h, threadID, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{}, tok)
			if resp.Code != 400 {
				t.Fatalf("got %d", resp.Code)
			}
		})

		t.Run("unknown field → 400", func(t *testing.T) {
			h, threadID, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{
				"body": "x", "status": "hidden",
			}, tok)
			if resp.Code != 400 {
				t.Fatalf("got %d", resp.Code)
			}
		})
	})

	t.Run("authorization", func(t *testing.T) {
		t.Run("no token → 401", func(t *testing.T) {
			h, threadID, _ := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{"body": "x"}, "")
			if resp.Code != 401 {
				t.Fatalf("got %d", resp.Code)
			}
		})
	})

	t.Run("business", func(t *testing.T) {
		t.Run("locked thread → 403 THREAD_NOT_OPEN (R3)", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			board := h.MakeBoard(t, "tech", "Tech", admin.ID)
			th := h.MakeThread(t, board.ID, admin.ID, "Locked", "locked")
			alice := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/threads/"+th.ID+"/posts", map[string]any{"body": "x"}, h.TokenFor(t, alice))
			if resp.Code != 403 || resp.ErrorCode() != "THREAD_NOT_OPEN" {
				t.Fatalf("got %d %s", resp.Code, resp.ErrorCode())
			}
		})

		t.Run("draft thread → 403 THREAD_NOT_OPEN", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			admin := h.MakeUser(t, "admin", "admin")
			board := h.MakeBoard(t, "tech", "Tech", admin.ID)
			th := h.MakeThread(t, board.ID, admin.ID, "WIP", "draft")
			alice := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/threads/"+th.ID+"/posts", map[string]any{"body": "x"}, h.TokenFor(t, alice))
			// R3: thread.status='draft' 不可发帖 → 403 THREAD_NOT_OPEN
			if resp.Code != 403 || resp.ErrorCode() != "THREAD_NOT_OPEN" {
				t.Fatalf("expected 403 THREAD_NOT_OPEN, got %d %s", resp.Code, resp.ErrorCode())
			}
		})

		t.Run("parent_post in different thread → 422 INVALID_PARENT", func(t *testing.T) {
			h, threadID, tok := setup(t)
			defer h.Close()
			// 在另一个 thread 上建 post
			admin, _ := h.UserRepo.GetByUsername(context.Background(), "admin")
			board2 := h.MakeBoard(t, "other", "Other", admin.ID)
			th2 := h.MakeThread(t, board2.ID, admin.ID, "Other", "open")
			r1 := h.POST(t, "/api/v1/threads/"+th2.ID+"/posts", map[string]any{"body": "from-other"}, tok)
			if r1.Code != 201 {
				t.Fatalf("setup: got %d", r1.Code)
			}
			var op1 struct{ ID string }
			r1.JSON(&op1)
			// 现在用 op1.ID 作 parent 但发到 threadID
			r2 := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{
				"body": "reply", "parent_post_id": op1.ID,
			}, tok)
			if r2.Code != 422 || r2.ErrorCode() != "INVALID_PARENT" {
				t.Fatalf("got %d %s", r2.Code, r2.ErrorCode())
			}
		})
	})

	t.Run("edge", func(t *testing.T) {
		t.Run("self-mention does NOT create notification (recipient != actor)", func(t *testing.T) {
			h, threadID, tok := setup(t)
			defer h.Close()
			// alice mentions herself
			resp := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{
				"body": "I @alice am here",
			}, tok)
			if resp.Code != 201 {
				t.Fatal("create failed")
			}
			alice, _ := h.UserRepo.GetByUsername(context.Background(), "alice")
			n := h.CountTable(t, "notifications", "recipient_id = ? AND type = ?", alice.ID, "mention")
			if n != 0 {
				t.Errorf("expected 0 self-mention, got %d", n)
			}
		})

		t.Run("mention nonexistent user → no notification (silent)", func(t *testing.T) {
			h, threadID, tok := setup(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/threads/"+threadID+"/posts", map[string]any{
				"body": "hi @ghost_user_999",
			}, tok)
			if resp.Code != 201 {
				t.Fatal("create failed")
			}
			n := h.CountTable(t, "notifications", "type = 'mention'", )
			if n != 0 {
				t.Errorf("expected 0 mention to nonexistent, got %d", n)
			}
		})
	})
}
