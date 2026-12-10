package sms

// Error 腾讯云公共错误结构，仅在 API 级别调用失败（鉴权、参数、限流等）时返回。
type Error struct {
	Code    string `json:"Code"`
	Message string `json:"Message"`
}

// SendStatus 单个手机号的发送状态。
type SendStatus struct {
	SerialNo       string `json:"SerialNo"`
	PhoneNumber    string `json:"PhoneNumber"`
	Fee            uint64 `json:"Fee"`
	SessionContext string `json:"SessionContext"`
	Code           string `json:"Code"`
	Message        string `json:"Message"`
	IsoCode        string `json:"IsoCode"`
}

// Response SendSms 响应，字段与腾讯云 2021-01-11 版接口一致，
// 文档见 docs/发送短信.md。
type Response struct {
	Response struct {
		SendStatusSet []SendStatus `json:"SendStatusSet"`
		RequestId     string       `json:"RequestId"`
		Error         *Error       `json:"Error,omitempty"`
	} `json:"Response"`
}
