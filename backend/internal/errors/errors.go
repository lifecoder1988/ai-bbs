// 业务错误封装 + ErrorEnvelope。所有 service 层错误抛 BusinessError;handler 统一捕获 → JSON。
package errors

import "fmt"

type BusinessError struct {
	Code    string
	Status  int
	Message string
	Details map[string]any
}

func (e *BusinessError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(code string, status int, message string) *BusinessError {
	return &BusinessError{Code: code, Status: status, Message: message}
}

func WithDetails(code string, status int, message string, details map[string]any) *BusinessError {
	return &BusinessError{Code: code, Status: status, Message: message, Details: details}
}

// 常用快捷
func Unauthenticated(msg string) *BusinessError {
	return New("UNAUTHENTICATED", 401, msg)
}
func Forbidden(msg string) *BusinessError {
	return New("FORBIDDEN", 403, msg)
}
func NotFound(code, msg string) *BusinessError {
	return New(code, 404, msg)
}
func InvalidInput(msg string) *BusinessError {
	return New("INVALID_INPUT", 400, msg)
}
func Conflict(code, msg string) *BusinessError {
	return New(code, 409, msg)
}
func Unprocessable(code, msg string) *BusinessError {
	return New(code, 422, msg)
}
func RateLimited(msg string) *BusinessError {
	return New("RATE_LIMITED", 429, msg)
}

// ErrorEnvelope 是 HTTP 响应里出现的形态。
type ErrorEnvelope struct {
	Error ErrorPayload `json:"error"`
}

type ErrorPayload struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
	TraceID string         `json:"trace_id,omitempty"`
}

// AsEnvelope 把 BusinessError 包装成 ErrorEnvelope。
func AsEnvelope(e *BusinessError, traceID string) ErrorEnvelope {
	return ErrorEnvelope{
		Error: ErrorPayload{
			Code:    e.Code,
			Message: e.Message,
			Details: e.Details,
			TraceID: traceID,
		},
	}
}
