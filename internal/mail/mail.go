// Package mail sends plain-text email through any SMTP provider.
package mail

import (
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
)

// Sender is configured from SMTP_ADDR (host:port), SMTP_FROM, SMTP_USER and
// SMTP_PASSWORD. net/smtp upgrades to STARTTLS when the server offers it and
// refuses to send a password over an unencrypted remote connection.
type Sender struct{ Addr, From, User, Password string }

func (s Sender) Enabled() bool { return s.Addr != "" && s.From != "" }

func (s Sender) Send(to, subject, body string) error {
	if strings.ContainsAny(to+subject+s.From, "\r\n") {
		return errors.New("mail: header injection")
	}
	var auth smtp.Auth
	if s.User != "" {
		host, _, err := net.SplitHostPort(s.Addr)
		if err != nil {
			return err
		}
		auth = smtp.PlainAuth("", s.User, s.Password, host)
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		s.From, to, mime.QEncoding.Encode("utf-8", subject), body)
	return smtp.SendMail(s.Addr, auth, s.From, []string{to}, []byte(msg))
}
