package direct_mail

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/mail"
	"net/textproto"
	"testing"
	"time"
)

func TestSendEmail(t *testing.T) {
	const user = "sender@example.test"
	const body = "第一行\n.第二行"
	for _, tc := range []struct {
		name, mailType, contentType, wantFrom string
		clientOpts, sendOpts                  []Option
		rejectRecipient                       bool
	}{
		{name: "default sender", mailType: "text", contentType: "text/plain", wantFrom: user},
		{name: "recipient rejected", rejectRecipient: true},
		{name: "configured sender", mailType: "html", contentType: "text/html", wantFrom: "alias@example.test", clientOpts: []Option{From("alias@example.test")}},
		{name: "per-message sender", mailType: "HTML", contentType: "text/html", wantFrom: "override@example.test", clientOpts: []Option{From("alias@example.test")}, sendOpts: []Option{From("override@example.test")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			deadline := time.Now().Add(5 * time.Second)
			if err := listener.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}

			client := New(user, "password", listener.Addr().String(), tc.clientOpts...)
			result := make(chan error, 1)
			go func() {
				result <- client.SendEmail("测试", tc.mailType, body,
					[]string{"to@example.test"}, []string{"cc@example.test"}, []string{"bcc@example.test"}, tc.sendOpts...)
			}()

			conn, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if err := conn.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			smtp := textproto.NewConn(conn)
			reply := func(line string) {
				t.Helper()
				if err := smtp.PrintfLine("%s", line); err != nil {
					t.Fatal(err)
				}
			}
			expect := func(want string) {
				t.Helper()
				got, err := smtp.ReadLine()
				if err != nil || got != want {
					t.Fatalf("SMTP command = %q, %v; want %q", got, err, want)
				}
			}
			reply("220 localhost ready")
			expect("EHLO localhost")
			reply("250-localhost")
			reply("250 AUTH PLAIN")
			expect("AUTH PLAIN " + base64.StdEncoding.EncodeToString([]byte("\x00"+user+"\x00password")))
			reply("235 authenticated")
			expect("MAIL FROM:<" + user + ">")
			reply("250 ok")
			for _, recipient := range []string{"to@example.test", "cc@example.test", "bcc@example.test"} {
				expect("RCPT TO:<" + recipient + ">")
				if tc.rejectRecipient {
					reply("550 unknown recipient")
					var smtpErr *textproto.Error
					if err := <-result; !errors.As(err, &smtpErr) || smtpErr.Code != 550 {
						t.Errorf("SendEmail error = %v, want SMTP 550", err)
					}
					return
				}
				reply("250 ok")
			}
			expect("DATA")
			reply("354 send message")
			data, err := smtp.ReadDotBytes()
			if err != nil {
				t.Fatal(err)
			}
			reply("250 accepted")
			expect("QUIT")
			reply("221 bye")
			if err := <-result; err != nil {
				t.Fatal(err)
			}

			msg, err := mail.ReadMessage(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			for header, want := range map[string]string{
				"From": tc.wantFrom, "Reply-To": user, "To": "to@example.test", "Cc": "cc@example.test",
				"Subject": "测试", "Content-Type": tc.contentType + "; charset=UTF-8",
			} {
				if got := msg.Header.Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}
			if _, err := msg.Header.Date(); err != nil {
				t.Errorf("Date: %v", err)
			}
			got, err := io.ReadAll(msg.Body)
			if err != nil || string(got) != body+"\n" {
				t.Errorf("body = %q, %v; want %q", got, err, body+"\n")
			}
		})
	}
}
