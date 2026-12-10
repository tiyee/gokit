# GoKit

[![Go version](https://img.shields.io/badge/Go-1.26.0%2B-blue?style=flat-square)](go.mod)
[![GitHub tag (latest SemVer)](https://img.shields.io/github/tag/tiyee/gokit)](https://github.com/tiyee/gokit)
[![GitHub Release (latest SemVer)](https://img.shields.io/github/release/tiyee/gokit)](https://github.com/tiyee/gokit)
[![Go Reference](https://pkg.go.dev/badge/github.com/tiyee/gokit.svg)](https://pkg.go.dev/github.com/tiyee/gokit)
[![Go Report Card](https://goreportcard.com/badge/github.com/tiyee/gokit)](https://goreportcard.com/report/github.com/tiyee/gokit)
[![test](https://github.com/tiyee/gokit/actions/workflows/codecov.yml/badge.svg)](https://github.com/tiyee/gokit/actions/workflows/codecov.yml)
[![codecov](https://codecov.io/github/tiyee/gokit/graph/badge.svg?token=9HT6SVFKJH)](https://codecov.io/github/tiyee/gokit)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

GoKit 是一个仅依赖 Go 标准库的工具集，提供泛型辅助函数、编解码、加密、进程内任务调度和云服务客户端。各包可以按需导入。

## 安装与快速开始

使用 Go 1.26.0 或更高版本，在你的 Go 模块中运行以下命令，安装本文对应的 `1.26.0` 分支。

```sh
go get github.com/tiyee/gokit@1.26.0
```

例如，配置项用指针区分「未设置」与「显式设为零」时，可以用根包的 `ToValue` 读取它。

```go
package main

import (
	"fmt"

	"github.com/tiyee/gokit"
)

func main() {
	var retries *int
	fmt.Println(gokit.ToValue(retries, 3)) // 3

	retries = gokit.ToPtr(0)
	fmt.Println(gokit.ToValue(retries, 3)) // 0
}
```

## 包索引

子包的完整导入路径为 `github.com/tiyee/gokit/` 加上下表中的路径。

| 包 | 用途 |
| --- | --- |
| [根包 gokit](fn.go) | 指针取值与默认值、条件调用、错误处理 |
| [constraints](constraints/) | 整数、浮点数、复数和有序类型的泛型约束 |
| [encodes](encodes/) | 无填充的 Base32、Base64 编解码 |
| [hashes](hashes/) | 计算字节或流的摘要，生成和校验 HMAC-SHA256 |
| [cryptor](cryptor/) | AES-GCM 加解密、RSA-OAEP 加解密及 RSA PEM 密钥解析 |
| [swt](swt/) | 用 HMAC-SHA256 签发和验证 v1 令牌，支持空载荷 |
| [geo](geo/) | 地理距离计算、BD-09 到 GCJ-02 坐标转换 |
| [schedule](schedule/README.md) | 在进程内立即、定时或按固定间隔运行任务 |
| [aliyun/sms](aliyun/sms/) | 发送阿里云模板短信 |
| [aliyun/direct_mail](aliyun/direct_mail/) | 通过 SMTP 发送阿里云邮件 |
| [qcloud/sms](qcloud/sms/) | 发送腾讯云模板短信，读取每个号码的发送状态 |

从旧版本迁移时，`fn` 中的辅助函数改从根包导入，`hashlib` 的导入路径改为 `hashes`，`components/aliyun/` 下的客户端移到了 `aliyun/`。原 `components/scheduler` 已替换为 `schedule`，迁移调用时可对照新包的注册、取消和停止语义。[任务调度指南](schedule/README.md)

`swt.New(payload)` 返回 `(string, error)`。签发与解析时，载荷的 `SignKey()` 都应从可信配置取得同一把非空密钥。`swt.Parse(token, payload)` 验证签名和协议版本后才会调用 `payload.Decode`。

## 本地验证

```sh
go test ./...
go vet ./...
```

