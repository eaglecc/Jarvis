package domain

import "errors"

type ErrorCode string

const (
	CodeNotConfigured       ErrorCode = "not_configured"
	CodeInvalidConfig       ErrorCode = "invalid_configuration"
	CodeAuthentication      ErrorCode = "authentication_failed"
	CodeRateLimited         ErrorCode = "rate_limited"
	CodeNetworkUnavailable  ErrorCode = "network_unavailable"
	CodeProviderRejected    ErrorCode = "provider_rejected"
	CodeProviderUnavailable ErrorCode = "provider_unavailable"
	CodeTimeout             ErrorCode = "timeout"
	CodeCancelled           ErrorCode = "cancelled"
	CodeStorage             ErrorCode = "storage_error"
	CodeInternal            ErrorCode = "internal"
)

type Error struct {
	Code      ErrorCode
	Message   string
	Retryable bool
	Cause     error
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func NewError(code ErrorCode, message string, retryable bool, cause error) *Error {
	return &Error{
		Code:      code,
		Message:   message,
		Retryable: retryable,
		Cause:     cause,
	}
}

func AsAppError(err error) *Error {
	if err == nil {
		return nil
	}
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return NewError(CodeInternal, "发生未知错误", false, err)
}
