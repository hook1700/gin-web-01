package response

import (
	"errors"

	"github.com/gin-gonic/gin"
)

// BizError 业务错误：自带错误码与可读消息。
// 业务层定义错误时直接 New(code, msg)，handler 无需关心映射。
//
// 用法示例：
//
//	var ErrUserNotFound = response.NewBizError(response.CodeUserNotFound, "user not found")
//
//	// 需要附加上下文：
//	return ErrUserNotFound.WithMsg(fmt.Sprintf("user id=%d not found", id))
//	// 或 wrap 底层错误：
//	return ErrUserNotFound.Wrap(dbErr)
type BizError struct {
	code  int
	msg   string
	cause error // 可选的底层错误，用于 errors.Unwrap
}

// NewBizError 创建一个业务错误。建议作为包级 var 定义，便于 errors.Is 比较。
func NewBizError(code int, msg string) *BizError {
	return &BizError{code: code, msg: msg}
}

// Code 返回业务错误码。
func (e *BizError) Code() int { return e.code }

// Error 实现 error 接口。
func (e *BizError) Error() string {
	if e == nil {
		return ""
	}
	if e.cause != nil && e.msg == "" {
		return e.cause.Error()
	}
	return e.msg
}

// Unwrap 支持 errors.Is / errors.As 链式解包。
func (e *BizError) Unwrap() error { return e.cause }

// Is 让同一个 BizError 的派生实例（WithMsg/Wrap）仍能命中原始 sentinel：
// errors.Is(err, ErrUserNotFound) == true 即使 err 是 ErrUserNotFound.WithMsg(...)。
// 通过 code 进行比较。
func (e *BizError) Is(target error) bool {
	if e == nil || target == nil {
		return e == target
	}
	t, ok := target.(*BizError)
	if !ok {
		return false
	}
	return e.code == t.code
}

// WithMsg 基于已有 BizError 复制一个新实例并替换消息（不污染原 sentinel）。
func (e *BizError) WithMsg(msg string) *BizError {
	if e == nil {
		return nil
	}
	return &BizError{code: e.code, msg: msg, cause: e.cause}
}

// Wrap 基于已有 BizError 复制一个新实例并附加底层 cause。
func (e *BizError) Wrap(cause error) *BizError {
	if e == nil {
		return nil
	}
	return &BizError{code: e.code, msg: e.msg, cause: cause}
}

// AsBizError 从 err 链中提取首个 *BizError；未命中返回 nil,false。
func AsBizError(err error) (*BizError, bool) {
	if err == nil {
		return nil, false
	}
	var be *BizError
	if errors.As(err, &be) {
		return be, true
	}
	return nil, false
}

// HandleError 统一的错误响应处理：
//   - err 链中存在 *BizError → Error(code, msg)
//   - 否则 → ServerError
//
// 用法：
//
//	if err != nil {
//	    response.HandleError(c, err)
//	    return
//	}
func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	if be, ok := AsBizError(err); ok {
		Error(c, be.Code(), be.Error())
		return
	}
	ServerError(c, err.Error())
}
