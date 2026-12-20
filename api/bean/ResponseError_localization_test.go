package bean

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/devtron-labs/devtron/internal/i18n"
)

func TestApiErrorChineseWireMessage(t *testing.T) {
	const raw = "private-diagnostic"
	const validation = "Chart requires a non-empty values file"
	for _, tc := range []struct {
		err  ApiError
		want string
	}{
		{ApiError{Code: "403", InternalMessage: raw}, "没有执行此操作的权限。"},
		{ApiError{Code: "400", UserMessage: "Error: " + raw, UserDetailMessage: "错误：" + raw}, "请求参数无效，请检查后重试。"},
		{ApiError{Code: "400", UserMessage: i18n.ValidationError(validation), InternalMessage: raw}, validation},
		{ApiError{Code: "400", UserMessage: "Chart.yaml file not present in the directory"}, i18n.Translate("Chart.yaml file not present in the directory")},
	} {
		data, err := json.Marshal(tc.err)
		if err != nil {
			t.Fatal(err)
		}
		var result ApiError
		if err := json.Unmarshal(data, &result); err != nil || result.Code != tc.err.Code || result.UserMessage != tc.want || strings.Contains(string(data), raw) {
			t.Errorf("流式错误响应不正确：%s", data)
		}
	}
}
