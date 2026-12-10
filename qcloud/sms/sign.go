package sms

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 签名过程参考腾讯云官方 demo（signature-process-demo，signature-v3/golang），
// 说明文档见 https://cloud.tencent.com/document/api/382/52072
const algorithm = "TC3-HMAC-SHA256"

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(s string, key []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(s))
	return h.Sum(nil)
}

// authorization 按签名方法 v3 生成 Authorization 请求头，
// payload 为 JSON 请求体原文，t 为请求发起时间。
// 本组件固定 POST 且无 query string，签名参与项只有 content-type 与 host。
func (c *Client) authorization(payload string, t time.Time) string {
	service := strings.SplitN(c.host, ".", 2)[0]
	date := t.UTC().Format("2006-01-02")
	canonicalHeaders := "content-type:application/json; charset=utf-8\nhost:" + c.host + "\n"
	signedHeaders := "content-type;host"
	canonicalRequest := strings.Join([]string{
		http.MethodPost, "/", "", canonicalHeaders, signedHeaders, sha256Hex(payload),
	}, "\n")
	credentialScope := date + "/" + service + "/tc3_request"
	stringToSign := strings.Join([]string{
		algorithm, strconv.FormatInt(t.Unix(), 10), credentialScope, sha256Hex(canonicalRequest),
	}, "\n")
	secretDate := hmacSHA256(date, []byte("TC3"+c.secretKey))
	secretService := hmacSHA256(service, secretDate)
	secretSigning := hmacSHA256("tc3_request", secretService)
	signature := hex.EncodeToString(hmacSHA256(stringToSign, secretSigning))
	return algorithm + " Credential=" + c.secretId + "/" + credentialScope +
		", SignedHeaders=" + signedHeaders + ", Signature=" + signature
}
