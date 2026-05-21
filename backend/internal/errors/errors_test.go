package errors

import (
	"encoding/json"
	"testing"
)

func TestAsEnvelope_Shape(t *testing.T) {
	e := WithDetails("THREAD_NOT_FOUND", 404, "Thread not found", map[string]any{"id": "abc"})
	env := AsEnvelope(e, "trace-xyz")
	out, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"error":{"code":"THREAD_NOT_FOUND","message":"Thread not found","details":{"id":"abc"},"trace_id":"trace-xyz"}}`
	if string(out) != want {
		t.Fatalf("got %s want %s", string(out), want)
	}
}

func TestShortcuts(t *testing.T) {
	if Unauthenticated("x").Status != 401 {
		t.Fatal("expected 401")
	}
	if Forbidden("x").Status != 403 {
		t.Fatal("expected 403")
	}
	if NotFound("X", "x").Status != 404 {
		t.Fatal("expected 404")
	}
	if Conflict("X", "x").Status != 409 {
		t.Fatal("expected 409")
	}
	if Unprocessable("X", "x").Status != 422 {
		t.Fatal("expected 422")
	}
}
