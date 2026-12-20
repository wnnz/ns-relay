package nodeseek

import (
	"errors"
	"net/http"
)

const (
	CodeUpstreamChallenge   = "UPSTREAM_CHALLENGE"
	CodeSessionExpired      = "SESSION_EXPIRED"
	CodeNotBound            = "NOT_BOUND"
	CodeUpstreamUnavailable = "UPSTREAM_UNAVAILABLE"
	CodeUpstreamRejected    = "UPSTREAM_REJECTED"
)

// UpstreamError represents a categorized error when calling NodeSeek upstream.
type UpstreamError struct {
	Code       string
	Message    string
	HTTPStatus int
	Cause      error
}

func (e *UpstreamError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *UpstreamError) Unwrap() error {
	return e.Cause
}

func newChallengeError() *UpstreamError {
	return &UpstreamError{
		Code:       CodeUpstreamChallenge,
		Message:    "NodeSeek 上游触发 Cloudflare 防护质询，请更新包含最新 cf_clearance 的浏览器 Cookie 或切换至官方 RSS 模式浏览",
		HTTPStatus: http.StatusBadGateway,
	}
}

func newNotBoundError() *UpstreamError {
	return &UpstreamError{
		Code:       CodeNotBound,
		Message:    "尚未绑定 NodeSeek 账号 Cookie，请先前往设置页导入浏览器会话",
		HTTPStatus: http.StatusPreconditionRequired,
	}
}

func newSessionExpiredError() *UpstreamError {
	return &UpstreamError{
		Code:       CodeSessionExpired,
		Message:    "NodeSeek 登录会话已过期或无效，请在浏览器重新登录后更新 Cookie",
		HTTPStatus: http.StatusUnauthorized,
	}
}

func newRejectedError(msg string) *UpstreamError {
	if msg == "" {
		msg = "NodeSeek 上游拒绝了本次请求"
	}
	return &UpstreamError{
		Code:       CodeUpstreamRejected,
		Message:    msg,
		HTTPStatus: http.StatusBadRequest,
	}
}

func newUnavailableError(err error) *UpstreamError {
	return &UpstreamError{
		Code:       CodeUpstreamUnavailable,
		Message:    "暂时无法连接 NodeSeek 上游服务，请稍后重试",
		HTTPStatus: http.StatusBadGateway,
		Cause:      err,
	}
}

// AsUpstreamError extracts an UpstreamError from err if present.
func AsUpstreamError(err error) (*UpstreamError, bool) {
	var ue *UpstreamError
	if errors.As(err, &ue) {
		return ue, true
	}
	return nil, false
}
