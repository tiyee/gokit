package sms

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 腾讯云单次发送成功的状态码
const statusOk = "Ok"

type sendSmsRequest struct {
	PhoneNumberSet   []string `json:"PhoneNumberSet,omitempty"`
	SmsSdkAppId      string   `json:"SmsSdkAppId,omitempty"`
	SignName         string   `json:"SignName,omitempty"`
	TemplateId       string   `json:"TemplateId,omitempty"`
	TemplateParamSet []string `json:"TemplateParamSet,omitempty"`
}

// Send 发送短信，接口签名与 aliyun 短信组件保持一致，便于切换供应商。
// phoneNumbers 为逗号分隔的手机号（腾讯云单次最多 200 个，国内短信可直接传
// 11 位手机号）；signName 为已审核的签名内容；templateCode 对应腾讯云
// TemplateId；templateParam 为 JSON 对象字符串（如 {"code":"1234"}），
// 各字段值按出现顺序映射为腾讯云的位置模板参数 TemplateParamSet。
// 任一手机号发送失败时返回错误，完整状态仍可通过返回的 Response 查看。
func (c *Client) Send(phoneNumbers, signName, templateCode string, templateParam string) (*Response, error) {
	phones := splitPhoneNumbers(phoneNumbers)
	if len(phones) == 0 {
		return nil, errors.New("sms: phone numbers is empty")
	}
	params, err := templateParams(templateParam)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(sendSmsRequest{
		PhoneNumberSet:   phones,
		SmsSdkAppId:      c.smsSdkAppId,
		SignName:         signName,
		TemplateId:       templateCode,
		TemplateParamSet: params,
	})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, c.scheme+"://"+c.host+"/", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")
	httpReq.Header.Set("X-TC-Action", c.action)
	httpReq.Header.Set("X-TC-Version", c.version)
	httpReq.Header.Set("X-TC-Region", c.region)
	httpReq.Header.Set("X-TC-Timestamp", strconv.FormatInt(now.Unix(), 10))
	httpReq.Header.Set("Authorization", c.authorization(string(payload), now))

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = httpResp.Body.Close()
	}()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sms: unexpected http status %d", httpResp.StatusCode)
	}
	var resp Response
	if err = json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Response.Error != nil {
		return &resp, fmt.Errorf("sms: %s: %s (request id: %s)",
			resp.Response.Error.Code, resp.Response.Error.Message, resp.Response.RequestId)
	}
	for _, status := range resp.Response.SendStatusSet {
		if status.Code != statusOk {
			return &resp, fmt.Errorf("sms: %s: %s (request id: %s)",
				status.Code, status.Message, resp.Response.RequestId)
		}
	}
	return &resp, nil
}

func splitPhoneNumbers(phoneNumbers string) []string {
	parts := strings.Split(phoneNumbers, ",")
	phones := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			phones = append(phones, p)
		}
	}
	return phones
}

// templateParams 将 JSON 对象字符串解析为按出现顺序排列的模板参数数组，
// 对应腾讯云位置参数模板（{1}、{2}…）；值为数字等非字符串类型时按原文输出。
func templateParams(templateParam string) ([]string, error) {
	if strings.TrimSpace(templateParam) == "" {
		return nil, nil
	}
	dec := json.NewDecoder(strings.NewReader(templateParam))
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("sms: invalid template param: %w", err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, errors.New("sms: template param must be a json object")
	}
	params := make([]string, 0, 4)
	for dec.More() {
		if _, err = dec.Token(); err != nil {
			return nil, fmt.Errorf("sms: invalid template param: %w", err)
		}
		var raw json.RawMessage
		if err = dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("sms: invalid template param: %w", err)
		}
		params = append(params, rawValueString(raw))
	}
	return params, nil
}

func rawValueString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return s
		}
	}
	return string(trimmed)
}
