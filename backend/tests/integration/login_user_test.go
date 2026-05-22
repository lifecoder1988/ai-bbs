// loginUser 端点全 5 类。
package integration

import (
	"context"
	"testing"

	"bbs/internal/testutil"
)

func TestLoginUser(t *testing.T) {
	t.Run("happy_path", func(t *testing.T) {
		t.Run("login by username", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/auth/login", map[string]any{
				"identifier": "alice", "password": "alice-pw",
			}, "")
			if resp.Code != 200 {
				t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body)
			}
			var out struct {
				Tokens struct{ AccessToken string `json:"access_token"` }
				User   struct{ LastLoginAt *string `json:"last_login_at"` }
			}
			resp.JSON(&out)
			if out.Tokens.AccessToken == "" {
				t.Error("missing access_token")
			}
			if out.User.LastLoginAt == nil {
				t.Error("expected last_login_at to be set after login")
			}
		})

		t.Run("login by email", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			h.MakeUser(t, "bob", "user")
			resp := h.POST(t, "/api/v1/auth/login", map[string]any{
				"identifier": "bob@example.org", "password": "bob-pw",
			}, "")
			if resp.Code != 200 {
				t.Fatalf("expected 200, got %d", resp.Code)
			}
		})
	})

	t.Run("validation", func(t *testing.T) {
		cases := []struct {
			name string
			body map[string]any
		}{
			{"missing identifier", map[string]any{"password": "x"}},
			{"missing password", map[string]any{"identifier": "x"}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				h := testutil.NewHarness(t)
				defer h.Close()
				resp := h.POST(t, "/api/v1/auth/login", c.body, "")
				if resp.Code != 400 {
					t.Fatalf("expected 400, got %d", resp.Code)
				}
			})
		}
	})

	t.Run("authorization", func(t *testing.T) { t.Skip("public") })

	t.Run("business", func(t *testing.T) {
		t.Run("wrong password → 401 INVALID_CREDENTIALS", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/auth/login", map[string]any{
				"identifier": "alice", "password": "wrong",
			}, "")
			if resp.Code != 401 || resp.ErrorCode() != "INVALID_CREDENTIALS" {
				t.Fatalf("got %d %s", resp.Code, resp.ErrorCode())
			}
		})

		t.Run("nonexistent user → 401(不区分 user 不存在)", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/auth/login", map[string]any{
				"identifier": "ghost", "password": "any-pw",
			}, "")
			if resp.Code != 401 || resp.ErrorCode() != "INVALID_CREDENTIALS" {
				t.Fatalf("expected 401 INVALID_CREDENTIALS (不暴露存在性), got %d %s", resp.Code, resp.ErrorCode())
			}
		})

		t.Run("suspended user → 403 ACCOUNT_DISABLED", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			u := h.MakeUser(t, "naughty", "user")
			_ = h.UserRepo.UpdateStatus(context.Background(), u.ID, "suspended")
			resp := h.POST(t, "/api/v1/auth/login", map[string]any{
				"identifier": "naughty", "password": "naughty-pw",
			}, "")
			if resp.Code != 403 || resp.ErrorCode() != "ACCOUNT_DISABLED" {
				t.Fatalf("expected 403 ACCOUNT_DISABLED, got %d %s", resp.Code, resp.ErrorCode())
			}
		})

		t.Run("soft-deleted user → 401", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			u := h.MakeUser(t, "gone", "user")
			_ = h.UserRepo.SoftDelete(context.Background(), u.ID)
			resp := h.POST(t, "/api/v1/auth/login", map[string]any{
				"identifier": "gone", "password": "gone-pw",
			}, "")
			if resp.Code != 401 {
				t.Fatalf("expected 401 for soft-deleted user, got %d", resp.Code)
			}
		})
	})

	t.Run("edge", func(t *testing.T) {
		t.Run("audit log 写入 user.login", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			u := h.MakeUser(t, "alice", "user")
			resp := h.POST(t, "/api/v1/auth/login", map[string]any{
				"identifier": "alice", "password": "alice-pw",
			}, "")
			if resp.Code != 200 {
				t.Fatal("login failed")
			}
			h.AssertAuditLog(t, "user.login", u.ID)
		})
	})
}
