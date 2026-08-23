package model

import "fmt"

// ErrorCode 是稳定错误码，HTTP 层据此映射状态码。
type ErrorCode string

const (
	ErrInvalidInput      ErrorCode = "INVALID_INPUT"       // 400：参数校验失败
	ErrNotFound          ErrorCode = "NOT_FOUND"           // 404：资源不存在
	ErrConflict          ErrorCode = "CONFLICT"            // 409：状态冲突 / 幂等命中
	ErrDuplicateHash     ErrorCode = "DUPLICATE_HASH"      // 409：数据集内容哈希重复
	ErrBoundaryReversed  ErrorCode = "BOUNDARY_REVERSED"   // 400：参数边界反转
	ErrFreqNotMonotonic  ErrorCode = "FREQ_NOT_MONOTONIC"  // 400：频率未严格递增
	ErrImagMissing       ErrorCode = "IMAG_MISSING"        // 400：虚部缺失
	ErrTaskBusy          ErrorCode = "TASK_BUSY"           // 409：任务已在运行
	ErrAlreadyPublished  ErrorCode = "ALREADY_PUBLISHED"   // 409：结论已发布
	ErrStateForbidden    ErrorCode = "STATE_FORBIDDEN"     // 409：状态机不允许该迁移
	ErrInternal          ErrorCode = "INTERNAL"            // 500：内部错误
)

// AppError 是贯穿全项目的领域错误，携带稳定错误码与用户可读信息。
type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Cause   error     `json:"-"`
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error { return e.Cause }

// NewError 构造一个 AppError。
func NewError(code ErrorCode, msg string) *AppError {
	return &AppError{Code: code, Message: msg}
}

// WrapError 构造一个带底层原因的 AppError。
func WrapError(code ErrorCode, msg string, cause error) *AppError {
	return &AppError{Code: code, Message: msg, Cause: cause}
}

// AsAppError 将任意 error 归一为 *AppError，未知错误归为 INTERNAL。
func AsAppError(err error) *AppError {
	if err == nil {
		return nil
	}
	if ae, ok := err.(*AppError); ok {
		return ae
	}
	return WrapError(ErrInternal, "internal error", err)
}

// Errorf 构造错误码为 code 的 AppError，Message 使用 fmt 格式串。
func Errorf(code ErrorCode, format string, args ...any) *AppError {
	return &AppError{Code: code, Message: fmt.Sprintf(format, args...)}
}
