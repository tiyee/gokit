package sms

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// golden 值由腾讯云官方 signature-v3/golang demo 算法对固定输入离线计算得出，
// 用于锁定本组件签名实现与官方算法一致。
func TestAuthorizationGolden(t *testing.T) {
	c := New("AKIDtest", "ktest", "1400006666")
	payload := `{"PhoneNumberSet":["18600000000","18600000001"],"SmsSdkAppId":"1400006666","SignName":"腾讯云","TemplateId":"1110","TemplateParamSet":["4370"]}`
	got := c.authorization(payload, time.Unix(1700000000, 0))
	want := "TC3-HMAC-SHA256 Credential=AKIDtest/2023-11-14/sms/tc3_request, " +
		"SignedHeaders=content-type;host, " +
		"Signature=4044a6f576a58b00c365771d3c6fa5c88972c933fb6fe50b59ef3faccb62d227"
	if got != want {
		t.Fatalf("authorization mismatch:\ngot  %s\nwant %s", got, want)
	}
}

func TestSend(t *testing.T) {
	type captured struct {
		method        string
		authorization string
		contentType   string
		action        string
		version       string
		region        string
		timestamp     string
		body          sendSmsRequest
		rawBody       string
	}
	capturedReq := new(captured)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bs, _ := io.ReadAll(r.Body)
		capturedReq.method = r.Method
		capturedReq.authorization = r.Header.Get("Authorization")
		capturedReq.contentType = r.Header.Get("Content-Type")
		capturedReq.action = r.Header.Get("X-TC-Action")
		capturedReq.version = r.Header.Get("X-TC-Version")
		capturedReq.region = r.Header.Get("X-TC-Region")
		capturedReq.timestamp = r.Header.Get("X-TC-Timestamp")
		capturedReq.rawBody = string(bs)
		_ = json.Unmarshal(bs, &capturedReq.body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Response":{"SendStatusSet":[{"SerialNo":"5000:1","PhoneNumber":"+8618600000000","Fee":1,"Code":"Ok","Message":"send success","IsoCode":"CN"}],"RequestId":"req-1"}}`))
	}))
	defer srv.Close()

	client := New("AKIDtest", "ktest", "1400006666", WithRegion("ap-shanghai"), WithEndpoint(srv.URL))
	resp, err := client.Send("18600000000, 18600000001", "腾讯云", "1110", `{"code":"4370"}`)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	if resp.Response.RequestId != "req-1" {
		t.Errorf("RequestId = %q, want req-1", resp.Response.RequestId)
	}
	if len(resp.Response.SendStatusSet) != 1 || resp.Response.SendStatusSet[0].Code != statusOk {
		t.Errorf("SendStatusSet = %+v", resp.Response.SendStatusSet)
	}

	req := *capturedReq
	if req.method != http.MethodPost {
		t.Errorf("method = %q, want POST", req.method)
	}
	if req.contentType != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", req.contentType)
	}
	if req.action != "SendSms" || req.version != "2021-01-11" || req.region != "ap-shanghai" {
		t.Errorf("X-TC headers = %q %q %q", req.action, req.version, req.region)
	}
	if ts, err := strconv.ParseInt(req.timestamp, 10, 64); err != nil || time.Now().Unix()-ts > 60 {
		t.Errorf("X-TC-Timestamp = %q, err = %v", req.timestamp, err)
	}
	if !strings.HasPrefix(req.authorization, "TC3-HMAC-SHA256 Credential=AKIDtest/") ||
		!strings.Contains(req.authorization, "SignedHeaders=content-type;host, ") {
		t.Errorf("Authorization = %q", req.authorization)
	}
	if signature := strings.TrimPrefix(req.authorization[strings.LastIndex(req.authorization, " ")+1:], "Signature="); len(signature) != 64 {
		t.Errorf("Signature = %q, want 64 hex chars", signature)
	}

	var wantBody sendSmsRequest
	if err := json.Unmarshal([]byte(`{"PhoneNumberSet":["18600000000","18600000001"],"SmsSdkAppId":"1400006666","SignName":"腾讯云","TemplateId":"1110","TemplateParamSet":["4370"]}`), &wantBody); err != nil {
		t.Fatal(err)
	}
	if req.body.SmsSdkAppId != wantBody.SmsSdkAppId || req.body.SignName != wantBody.SignName ||
		req.body.TemplateId != wantBody.TemplateId {
		t.Errorf("body = %+v, raw = %s", req.body, req.rawBody)
	}
	if strings.Join(req.body.PhoneNumberSet, ",") != strings.Join(wantBody.PhoneNumberSet, ",") {
		t.Errorf("PhoneNumberSet = %v, want %v", req.body.PhoneNumberSet, wantBody.PhoneNumberSet)
	}
	if strings.Join(req.body.TemplateParamSet, ",") != strings.Join(wantBody.TemplateParamSet, ",") {
		t.Errorf("TemplateParamSet = %v, want %v", req.body.TemplateParamSet, wantBody.TemplateParamSet)
	}
}

func TestSendApiError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Response":{"Error":{"Code":"AuthFailure.SignatureFailure","Message":"签名错误"},"RequestId":"req-2"}}`))
	}))
	defer srv.Close()

	client := New("AKIDtest", "ktest", "1400006666", WithEndpoint(srv.URL))
	resp, err := client.Send("18600000000", "腾讯云", "1110", `{"code":"4370"}`)
	if err == nil || !strings.Contains(err.Error(), "AuthFailure.SignatureFailure") {
		t.Fatalf("Send() error = %v, want AuthFailure.SignatureFailure", err)
	}
	if resp == nil || resp.Response.RequestId != "req-2" {
		t.Errorf("resp = %+v, want RequestId req-2", resp)
	}
}

func TestSendPhoneStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Response":{"SendStatusSet":[{"Code":"Ok"},{"Code":"FailedOperation.TemplateParamSetNotMatchApprovedTemplate","Message":"request content does not match the template content"}],"RequestId":"req-3"}}`))
	}))
	defer srv.Close()

	client := New("AKIDtest", "ktest", "1400006666", WithEndpoint(srv.URL))
	resp, err := client.Send("18600000000,18600000001", "腾讯云", "1110", `{"code":"4370"}`)
	if err == nil || !strings.Contains(err.Error(), "FailedOperation.TemplateParamSetNotMatchApprovedTemplate") {
		t.Fatalf("Send() error = %v, want phone status failure", err)
	}
	if resp == nil || len(resp.Response.SendStatusSet) != 2 || resp.Response.RequestId != "req-3" ||
		resp.Response.SendStatusSet[0].Code != "Ok" || resp.Response.SendStatusSet[1].Code != "FailedOperation.TemplateParamSetNotMatchApprovedTemplate" {
		t.Errorf("resp = %+v", resp)
	}
}

func TestSendHttpError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	client := New("AKIDtest", "ktest", "1400006666", WithEndpoint(srv.URL))
	if _, err := client.Send("18600000000", "腾讯云", "1110", ""); err == nil ||
		!strings.Contains(err.Error(), "502") {
		t.Fatalf("Send() error = %v, want http 502", err)
	}
}

func TestSendInvalidInput(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected request for invalid input")
	}))
	defer srv.Close()
	client := New("AKIDtest", "ktest", "1400006666", WithEndpoint(srv.URL))
	if _, err := client.Send("", "腾讯云", "1110", ""); err == nil {
		t.Error("Send() with empty phones should fail")
	}
	if _, err := client.Send("18600000000", "腾讯云", "1110", "not-json"); err == nil {
		t.Error("Send() with invalid template param should fail")
	}
	if _, err := client.Send("18600000000", "腾讯云", "1110", `["4370"]`); err == nil {
		t.Error("Send() with non-object template param should fail")
	}
	if _, err := client.Send("18600000000", "腾讯云", "1110", `{"code":}`); err == nil {
		t.Error("Send() with missing template value should fail")
	}
}

func TestTemplateParams(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"blank", "  ", nil},
		{"single", `{"code":"1234"}`, []string{"1234"}},
		{"order preserved", `{"b":"2","a":"1"}`, []string{"2", "1"}},
		{"number value", `{"code":1234}`, []string{"1234"}},
		{"mixed", `{"a":"x","b":2,"c":true}`, []string{"x", "2", "true"}},
	}
	for _, tt := range tests {
		got, err := templateParams(tt.in)
		if err != nil {
			t.Errorf("%s: templateParams(%q) error = %v", tt.name, tt.in, err)
			continue
		}
		if strings.Join(got, "\x00") != strings.Join(tt.want, "\x00") {
			t.Errorf("%s: templateParams(%q) = %v, want %v", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestSplitPhoneNumbers(t *testing.T) {
	got := splitPhoneNumbers("18600000000, 18600000001,,+8618600000002 ")
	want := []string{"18600000000", "18600000001", "+8618600000002"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("splitPhoneNumbers() = %v, want %v", got, want)
	}
	if phones := splitPhoneNumbers(",,"); len(phones) != 0 {
		t.Errorf("splitPhoneNumbers(,,) = %v, want empty", phones)
	}
}
