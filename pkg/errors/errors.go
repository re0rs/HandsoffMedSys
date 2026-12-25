package errors

import (
	"errors"
	"fmt"
	"net/http"
	"runtime"
)

// AppError 应用错误
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	Internal   error  `json:"-"`
	Stack      string `json:"-"`
}

// Error 实现 error 接口
func (e *AppError) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Internal)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap 返回内部错误
func (e *AppError) Unwrap() error {
	return e.Internal
}

// New 创建新的应用错误
func New(code string, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: http.StatusInternalServerError,
		Stack:      captureStack(),
	}
}

// NewWithStatus 创建带 HTTP 状态码的应用错误
func NewWithStatus(code string, message string, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
		Stack:      captureStack(),
	}
}

// Wrap 包装错误
func Wrap(err error, code string, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: http.StatusInternalServerError,
		Internal:   err,
		Stack:      captureStack(),
	}
}

// WrapWithStatus 包装错误并设置 HTTP 状态码
func WrapWithStatus(err error, code string, message string, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
		Internal:   err,
		Stack:      captureStack(),
	}
}

// captureStack 捕获调用栈
func captureStack() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// Is 判断错误是否匹配
func Is(err error, target error) bool {
	return errors.Is(err, target)
}

// As 类型断言
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}

// IsAppError 判断是否为 AppError
func IsAppError(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr)
}

// GetAppError 获取 AppError
func GetAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return nil
}

// GetHTTPStatus 获取错误对应的 HTTP 状态码
func GetHTTPStatus(err error) int {
	if appErr := GetAppError(err); appErr != nil {
		return appErr.HTTPStatus
	}
	return http.StatusInternalServerError
}
