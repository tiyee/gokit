package sms

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSend(t *testing.T) {
	const phone = "18600000000,18600000001"
	const sign = "测试签名"
	const template = "SMS_001"
	const params = `{"code":"a+b & c"}`
	for _, tc := range []struct {
		name string
		body string
		want *Response
	}{
		{
			name: "accepted",
			body: `{"Message":"OK","Code":"OK","RequestId":"request-1","BizId":"batch-1"}`,
			want: &Response{Message: "OK", Code: "OK", RequestId: "request-1", BizId: "batch-1"},
		},
		{name: "truncated response", body: `{"Code":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/" {
					t.Errorf("request = %s %s, want POST /", r.Method, r.URL.Path)
				}
				for k, want := range map[string]string{
					"PhoneNumbers": phone, "SignName": sign, "TemplateCode": template, "TemplateParam": params,
				} {
					if got := r.URL.Query().Get(k); got != want {
						t.Errorf("query[%s] = %q, want %q", k, got, want)
					}
				}
				if got := r.Header.Get("X-Acs-Action"); got != "SendSms" {
					t.Errorf("X-Acs-Action = %q, want SendSms", got)
				}
				if got := r.Header.Get("X-Acs-Version"); got != "2017-05-25" {
					t.Errorf("X-Acs-Version = %q, want 2017-05-25", got)
				}
				if r.Header.Get("Authorization") == "" {
					t.Error("missing Authorization header")
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			client := New("test-id", "test-secret", func(c *Client) {
				c.scheme = "http"
				c.host = srv.Listener.Addr().String()
			})
			got, err := client.Send(phone, sign, template, params)
			if tc.want == nil {
				if got != nil || err == nil {
					t.Errorf("Send() = (%+v, %v), want nil response and decoding error", got, err)
				}
				return
			}
			if err != nil || got == nil || *got != *tc.want {
				t.Errorf("Send() = (%+v, %v), want (%+v, nil)", got, err, tc.want)
			}
		})
	}
}
