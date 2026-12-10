# GoKit 开发指南

本指南适用于整个仓库。模块路径为 `github.com/tiyee/gokit`，最低 Go 版本由 [go.mod](go.mod) 指定。当前模块仅依赖标准库。

## 代码位置

- 根包的泛型指针转换位于 `convert.go`，条件调用和错误辅助函数位于 `fn.go`。其他公共包见 [README 包索引](README.md#包索引)。
- 调度器的公共 API 位于 `schedule/`，任务队列位于 `schedule/internal/heap/`。修改调度行为时，同时核对启动、停止和回调的约定。[调度指南](schedule/README.md)
- 阿里云短信和邮件分别位于 `aliyun/sms/` 和 `aliyun/direct_mail/`。阿里云请求签名位于 `aliyun/internal/openapi/`，腾讯云短信签名位于 `qcloud/sms/sign.go`。

## 修改与测试

- 对改动的 Go 文件运行 `gofmt`。测试与实现放在同一目录，可复用 `internal/assert` 中的测试断言。
- 修改定时或并发行为时，可用 `testing/synctest` 推进虚拟时间并等待回调，参考 [调度器测试](schedule/scheduler_synctest_test.go)。
- 短信客户端测试使用 `httptest.NewServer` 和测试凭据，在本地校验请求和响应。更改签名逻辑时，用固定输入核对签名结果。[阿里云签名测试](aliyun/internal/openapi/v3_test.go) · [腾讯云短信测试](qcloud/sms/sms_test.go)
- 公共导入路径或用法变化时，更新根 README 中的包索引或示例。调度器的生命周期和运行示例维护在 [调度指南](schedule/README.md)。

在仓库根目录运行测试与静态检查。要复现 CI 的覆盖率检查，使用下面的测试参数。[CI 工作流](.github/workflows/codecov.yml)

```sh
go test -v ./... -coverprofile=coverage.txt -covermode=atomic
go vet -v ./...
```
