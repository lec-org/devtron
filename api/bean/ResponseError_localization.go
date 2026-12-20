package bean

import "github.com/devtron-labs/devtron/internal/i18n"

// MarshalJSON 与统一响应使用相同规则，流式接口也不返回内部诊断。
func (e ApiError) MarshalJSON() ([]byte, error) {
	return i18n.MarshalError(e.Code, 0, e.UserMessage, e.UserDetailMessage, e.InternalMessage)
}
