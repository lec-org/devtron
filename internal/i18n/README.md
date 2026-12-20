# 接口中文消息

`zh-CN.json` 保存系统消息的中文译文，使用 `go:embed` 随服务编译，不依赖外部翻译服务。

`WriteJsonResp` 会翻译字符串结果中的已登记文案。对象中的系统提示在构造响应时显式调用 `i18n.Translate`，例如 `map[string]string{"message": i18n.Translate("Cluster overview cache deleted successfully")}`。`MarshalResponse` 按原值序列化业务对象，包括 Git 提交信息、Kubernetes 资源、用户输入和大整数。

两个 `ApiError.MarshalJSON` 保留错误码。`internalMessage` 仅传递旧版控制台识别终端状态和空作业流水线所需的固定标识，原始诊断保留在服务端。普通错误只匹配固定文案，其余按 HTTP 状态返回中文提示。用 `i18n.ValidationError` 标记经过确认、可直接公开的业务校验提示。上传 Chart 时，多条校验结果逐条翻译，未登记的提示保留原文。原始数据库错误、第三方响应和解析器诊断不能标记为可公开提示。

新增消息应登记原文和中文译文。格式化消息必须保留占位符的类型、数量和语义顺序：例如 `%s`、`%d`、`%v`。译文需要调整语序时，应以先说明参数、再补充上下文的方式保持原参数顺序。测试覆盖参数保留、未知错误回退和错误序列化不改变内部行为。

运行：

```sh
go test ./internal/i18n ./internal/util ./api/bean ./api/restHandler/common ./pkg/deployment/manifest/deploymentTemplate/chartRef -run 'TestTranslate|TestUnknownErrorFallback|TestResponseMessagesPreserveData|TestApiErrorChineseWireMessage|TestChineseResponse|TestChartUploadValidationMessages'
```
