package util

import "github.com/devtron-labs/devtron/internal/i18n"

// MarshalJSON 仅在响应序列化时翻译，Error() 与服务内部的既有错误比较保持不变。
func (e ApiError) MarshalJSON() ([]byte, error) {
	return i18n.MarshalError(e.Code, e.HttpStatusCode, e.UserMessage, e.UserDetailMessage, e.InternalMessage)
}
