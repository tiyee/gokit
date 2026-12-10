// Package sms 封装腾讯云短信 SendSms 接口（2021-01-11 版本），
// 按 TC3-HMAC-SHA256 签名规范直接调用 OpenAPI，不依赖官方 SDK。
// 组件结构与 aliyun 短信组件保持一致，便于在两个供应商之间切换。
package sms

import (
	"net/http"
	"net/url"
	"time"
)

const (
	defaultScheme  = "https"
	defaultHost    = "sms.tencentcloudapi.com"
	defaultAction  = "SendSms"
	defaultVersion = "2021-01-11"
	// 国内短信默认地域，账号地域不同时通过 WithRegion 覆盖
	defaultRegion = "ap-guangzhou"
)

type Client struct {
	secretId    string
	secretKey   string
	smsSdkAppId string
	region      string
	host        string
	scheme      string
	action      string
	version     string
	httpClient  *http.Client
}

type Option func(*Client)

// New 创建腾讯云短信客户端。secretId、secretKey 为云 API 密钥，
// smsSdkAppId 为短信应用 SdkAppId（短信控制台-应用管理中查看，如 1400006666）。
func New(secretId, secretKey, smsSdkAppId string, opts ...Option) *Client {
	client := &Client{
		secretId:    secretId,
		secretKey:   secretKey,
		smsSdkAppId: smsSdkAppId,
		scheme:      defaultScheme,
		host:        defaultHost,
		action:      defaultAction,
		version:     defaultVersion,
		region:      defaultRegion,
		httpClient:  &http.Client{Timeout: 10 * time.Second},
	}
	for _, opt := range opts {
		opt(client)
	}
	return client
}

func (c *Client) SecretId() string {
	return c.secretId
}

func (c *Client) SecretKey() string {
	return c.secretKey
}

func (c *Client) SmsSdkAppId() string {
	return c.smsSdkAppId
}

func (c *Client) Region() string {
	return c.region
}

func (c *Client) Host() string {
	return c.host
}

func (c *Client) Scheme() string {
	return c.scheme
}

func (c *Client) Action() string {
	return c.action
}

func (c *Client) Version() string {
	return c.version
}

// WithRegion 覆盖默认地域（X-TC-Region 公共参数）。
func WithRegion(region string) Option {
	return func(c *Client) {
		c.region = region
	}
}

// WithEndpoint 覆盖服务地址，支持 "host" 或 "scheme://host" 两种格式。
func WithEndpoint(endpoint string) Option {
	return func(c *Client) {
		if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
			c.scheme = u.Scheme
			c.host = u.Host
		} else {
			c.host = endpoint
		}
	}
}

// WithHTTPClient 替换底层 HTTP 客户端（用于调整超时、Transport 或测试注入）。
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.httpClient = h
		}
	}
}
