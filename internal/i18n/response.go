package i18n

import (
	"encoding/json"
	"strconv"
	"strings"
)

// MarshalResponse 不推断业务字段的用途。系统提示由构造响应的代码显式翻译。
func MarshalResponse(value interface{}) ([]byte, error) {
	return json.Marshal(value)
}

// ValidationError 只用于业务代码明确构造、可向用户公开的校验提示，不能包装外部错误。
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

// ValidationMessages 用于同时提供已确认可公开的主提示与详情。
type ValidationMessages struct {
	Message string
	Detail  string
}

// MarshalError 只保留旧版控制台依赖的固定协议标识，不返回原始诊断。
func MarshalError(code string, status int, message interface{}, detail, internal string) ([]byte, error) {
	if status == 0 {
		status, _ = strconv.Atoi(code)
	}
	var text, marker string
	raw, _ := message.(string)
	for _, candidate := range []string{internal, raw} {
		switch candidate {
		case "session-limit-reached", "pod-terminated", "No tasks are configured in this job pipeline":
			marker = candidate
		}
	}
	detail = UserMessage(detail, status)
	switch m := message.(type) {
	case ValidationMessages:
		text = Translate(m.Message)
		detail = Translate(m.Detail)
	case ValidationError:
		parts := strings.Split(string(m), "; ")
		for i, part := range parts {
			parts[i] = Translate(part)
		}
		text = strings.Join(parts, "; ")
	default:
		text = UserMessage(raw, status)
	}
	if strings.TrimSpace(text) == "" {
		text = fallbackMessage(status)
	}
	return json.Marshal(struct {
		Code              string `json:"code,omitempty"`
		InternalMessage   string `json:"internalMessage,omitempty"`
		UserMessage       string `json:"userMessage"`
		UserDetailMessage string `json:"userDetailMessage,omitempty"`
	}{code, marker, text, detail})
}
