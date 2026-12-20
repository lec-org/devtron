package common

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devtron-labs/devtron/internal/i18n"
	"github.com/devtron-labs/devtron/internal/util"
	"github.com/hashicorp/go-multierror"
	"gopkg.in/go-playground/validator.v9"
)

func TestChineseResponseContract(t *testing.T) {
	if _, err := util.InitLogger(); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	WriteJsonResp(response, util.NewApiError(http.StatusForbidden, "unknown external error", "permission diagnostic"), nil, http.StatusInternalServerError)
	var body struct {
		Code   int              `json:"code"`
		Status string           `json:"status"`
		Errors []*util.ApiError `json:"errors"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusForbidden || body.Code != http.StatusForbidden || body.Status != "Forbidden" || response.Header().Get("Content-Language") != "zh-CN" {
		t.Fatalf("响应协议发生变化：%s", response.Body.String())
	}
	if len(body.Errors) != 1 || body.Errors[0].UserMessage != "没有执行此操作的权限。" || body.Errors[0].InternalMessage != "" {
		t.Fatalf("中文提示与原始诊断没有正确分离：%s", response.Body.String())
	}
	for _, result := range []string{"my-production-app", "eyJhbGciOiJSUzI1NiJ9.token.signature"} {
		recorder := httptest.NewRecorder()
		WriteJsonResp(recorder, nil, result, http.StatusOK)
		var success struct {
			Result string `json:"result"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &success); err != nil || success.Result != result {
			t.Fatalf("成功结果被错误翻译：%s", recorder.Body.String())
		}
	}
}

func TestChineseResponseProtocolMarkers(t *testing.T) {
	if _, err := util.InitLogger(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		err                   error
		status                int
		code, marker, message string
	}{
		{errors.New("name 'default' is already used. please use another name"), 409, "11007", "", "资源已存在"},
		{errors.New("session-limit-reached"), 500, "000", "session-limit-reached", "终端会话数已达上限。"},
		{errors.New("pod-terminated"), 500, "000", "pod-terminated", "Pod 已终止。"},
		{errors.New("pod-terminated(private-diagnostic)"), 500, "000", "", i18n.UserMessage("unknown", 500)},
	} {
		recorder := httptest.NewRecorder()
		WriteJsonResp(recorder, tc.err, nil, http.StatusInternalServerError)
		var body Response
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || len(body.Errors) != 1 {
			t.Fatalf("错误响应格式异常：%s", recorder.Body.String())
		}
		got := body.Errors[0]
		if recorder.Code != tc.status || got.Code != tc.code || got.InternalMessage != tc.marker || got.UserMessage != tc.message {
			t.Errorf("错误标识或提示不正确：%s", recorder.Body.String())
		}
	}
}

func TestChineseResponseMessages(t *testing.T) {
	const original = "App synced successfully."
	for _, tc := range []struct {
		result interface{}
		want   string
	}{
		{original, `"应用同步成功。"`},
		{map[string]string{"message": original}, `{"message":"App synced successfully."}`},
		{map[string]string{"message": i18n.Translate(original)}, `{"message":"应用同步成功。"}`},
	} {
		recorder := httptest.NewRecorder()
		WriteJsonResp(recorder, nil, tc.result, http.StatusOK)
		var body struct{ Result json.RawMessage }
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || string(body.Result) != tc.want {
			t.Errorf("系统提示与业务字段混淆：%s", recorder.Body.String())
		}
	}
}

func TestChineseResponseValidation(t *testing.T) {
	if _, err := util.InitLogger(); err != nil {
		t.Fatal(err)
	}
	const unknown = "Chart requires a non-empty values file"
	const missing = "Chart.yaml file not present in the directory"
	const raw = "Error: private-diagnostic"
	invalid := validator.New().Struct(struct {
		Name string `validate:"required"`
		Port int    `validate:"min=1"`
	}{})
	for _, tc := range []struct {
		err  error
		want []string
	}{
		{i18n.ValidationError(missing + "; " + unknown), []string{i18n.Translate(missing) + "; " + unknown}},
		{invalid, []string{"Name", "Port"}},
		{util.NewValidationErrorForField("chartVersion", "must be a positive integer"), []string{"chartVersion"}},
		{multierror.Append(nil, i18n.ValidationError(unknown), errors.New(raw)), []string{unknown, "请求参数无效"}},
		{errors.New(raw), []string{"请求参数无效"}},
		{&util.ApiError{UserMessage: raw, UserDetailMessage: "服务错误：private-diagnostic"}, []string{"请求参数无效"}},
	} {
		recorder := httptest.NewRecorder()
		WriteJsonResp(recorder, tc.err, map[string]string{"token": "private-diagnostic"}, http.StatusBadRequest)
		var body Response
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || len(body.Errors) != len(tc.want) || strings.Contains(recorder.Body.String(), "private-diagnostic") {
			t.Fatalf("错误条数或内容不正确：%s", recorder.Body.String())
		}
		for i, want := range tc.want {
			if msg, ok := body.Errors[i].UserMessage.(string); !ok || !strings.Contains(msg, want) {
				t.Errorf("错误 %d 缺少 %q：%s", i, want, recorder.Body.String())
			}
		}
	}
}
