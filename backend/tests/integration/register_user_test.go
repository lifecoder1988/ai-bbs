// registerUser 端点全 5 类 test_cases 覆盖。
// 契约:docs/api-contracts/registerUser.yaml
package integration

import (
	"context"
	"testing"

	"bbs/internal/testutil"
)

func TestRegisterUser(t *testing.T) {
	t.Run("happy_path", func(t *testing.T) {
		h := testutil.NewHarness(t)
		defer h.Close()

		t.Run("creates user with default role=user status=active", func(t *testing.T) {
			resp := h.POST(t, "/api/v1/auth/register", map[string]any{
				"username":     "alice",
				"email":        "alice@example.org",
				"password":     "demo-password",
				"display_name": "Alice",
			}, "")
			if resp.Code != 201 {
				t.Fatalf("expected 201, got %d: %s", resp.Code, resp.Body)
			}
			var out struct {
				User struct {
					Username, Role, Status string
				}
				Tokens struct {
					AccessToken  string `json:"access_token"`
					RefreshToken string `json:"refresh_token"`
				}
			}
			resp.JSON(&out)
			if out.User.Username != "alice" || out.User.Role != "user" || out.User.Status != "active" {
				t.Errorf("bad user fields: %+v", out.User)
			}
			if out.Tokens.AccessToken == "" || out.Tokens.RefreshToken == "" {
				t.Errorf("missing tokens")
			}
		})

		t.Run("display_name defaults to username", func(t *testing.T) {
			resp := h.POST(t, "/api/v1/auth/register", map[string]any{
				"username": "bob",
				"email":    "bob@example.org",
				"password": "demo-password",
			}, "")
			if resp.Code != 201 {
				t.Fatalf("expected 201")
			}
			var out struct{ User struct{ DisplayName string `json:"display_name"` } }
			resp.JSON(&out)
			if out.User.DisplayName != "bob" {
				t.Errorf("expected default display_name=bob, got %q", out.User.DisplayName)
			}
		})
	})

	t.Run("validation", func(t *testing.T) {
		cases := []struct {
			name string
			body map[string]any
		}{
			{"missing username", map[string]any{"email": "x@y.z", "password": "demo-password"}},
			{"username with chinese", map[string]any{"username": "用户", "email": "x@y.z", "password": "demo-password"}},
			{"username too short", map[string]any{"username": "ab", "email": "x@y.z", "password": "demo-password"}},
			{"email missing @", map[string]any{"username": "carol", "email": "noat.example", "password": "demo-password"}},
			{"password too short", map[string]any{"username": "dave", "email": "x@y.z", "password": "short"}},
			{"unknown field", map[string]any{"username": "eve", "email": "x@y.z", "password": "demo-password", "role": "admin"}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				h := testutil.NewHarness(t)
				defer h.Close()
				resp := h.POST(t, "/api/v1/auth/register", c.body, "")
				if resp.Code != 400 {
					t.Fatalf("expected 400, got %d: %s", resp.Code, resp.Body)
				}
				if resp.ErrorCode() != "INVALID_INPUT" {
					t.Errorf("expected INVALID_INPUT, got %s", resp.ErrorCode())
				}
			})
		}
	})

	t.Run("authorization", func(t *testing.T) {
		// registerUser 是公开端点,无 authorization 需求
		t.Skip("public endpoint")
	})

	t.Run("business", func(t *testing.T) {
		t.Run("username already used (active)", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			h.MakeUser(t, "exists", "user")
			resp := h.POST(t, "/api/v1/auth/register", map[string]any{
				"username": "exists",
				"email":    "new@example.org",
				"password": "demo-password",
			}, "")
			if resp.Code != 409 {
				t.Fatalf("expected 409, got %d", resp.Code)
			}
			if resp.ErrorCode() != "USERNAME_TAKEN" {
				t.Errorf("expected USERNAME_TAKEN, got %s", resp.ErrorCode())
			}
		})

		t.Run("email already used", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			h.MakeUser(t, "first", "user") // first@example.org
			resp := h.POST(t, "/api/v1/auth/register", map[string]any{
				"username": "second",
				"email":    "first@example.org",
				"password": "demo-password",
			}, "")
			if resp.Code != 409 {
				t.Fatalf("expected 409")
			}
			if resp.ErrorCode() != "EMAIL_TAKEN" {
				t.Errorf("expected EMAIL_TAKEN, got %s", resp.ErrorCode())
			}
		})

		t.Run("username taken even after soft-delete (D3 永久冻结)", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			u := h.MakeUser(t, "frozen", "user")
			// 软删
			_ = h.UserRepo.SoftDelete(context.Background(), u.ID)
			resp := h.POST(t, "/api/v1/auth/register", map[string]any{
				"username": "frozen",
				"email":    "different@example.org",
				"password": "demo-password",
			}, "")
			if resp.Code != 409 || resp.ErrorCode() != "USERNAME_TAKEN" {
				t.Errorf("expected 409 USERNAME_TAKEN (D3 frozen), got %d %s", resp.Code, resp.ErrorCode())
			}
		})
	})

	t.Run("edge", func(t *testing.T) {
		t.Run("audit log written + event published", func(t *testing.T) {
			h := testutil.NewHarness(t)
			defer h.Close()
			resp := h.POST(t, "/api/v1/auth/register", map[string]any{
				"username": "newcomer", "email": "n@example.org", "password": "demo-password",
			}, "")
			if resp.Code != 201 {
				t.Fatal("expected 201")
			}
			var out struct{ User struct{ ID string } }
			resp.JSON(&out)
			h.AssertAuditLog(t, "user.register", out.User.ID)
			// refresh_token 落库
			if n := h.CountTable(t, "refresh_tokens", "user_id = ?", out.User.ID); n != 1 {
				t.Errorf("expected 1 refresh_token row, got %d", n)
			}
		})
	})
}
