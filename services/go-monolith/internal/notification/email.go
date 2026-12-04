package notification

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
)

type EmailSender struct {
	host     string
	port     int
	user     string
	pass     string
	from     string
	fromName string
}

func NewEmailSender(host string, port int, user, pass, from, fromName string) *EmailSender {
	return &EmailSender{host: host, port: port, user: user, pass: pass, from: from, fromName: fromName}
}

func (e *EmailSender) Enabled() bool {
	return strings.TrimSpace(e.host) != "" && strings.TrimSpace(e.from) != ""
}

func (e *EmailSender) Send(ctx context.Context, to, subject, body string) error {
	return e.send(ctx, to, subject, body, false)
}

func (e *EmailSender) SendSecure(ctx context.Context, to, subject, body string) error {
	return e.send(ctx, to, subject, body, true)
}

func (e *EmailSender) send(ctx context.Context, to, subject, body string, requireTLS bool) error {
	if !e.Enabled() {
		return fmt.Errorf("email not configured")
	}
	to = strings.TrimSpace(to)
	if to == "" {
		return fmt.Errorf("recipient required")
	}
	if strings.HasSuffix(strings.ToLower(to), "@studio.maxxpixels.com") {
		return fmt.Errorf("skipped non-routable studio address: %s", to)
	}

	from := e.from
	if e.fromName != "" {
		from = fmt.Sprintf("%s <%s>", e.fromName, e.from)
	}
	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s", from, to, subject, body))

	addr := fmt.Sprintf("%s:%d", e.host, e.port)
	auth := smtp.PlainAuth("", e.user, e.pass, e.host)
	deadline, _ := ctx.Deadline()
	d := net.Dialer{Deadline: deadline}

	// Try STARTTLS on 587, implicit TLS on 465
	if e.port == 465 {
		tlsCfg := &tls.Config{ServerName: e.host}
		conn, err := tls.DialWithDialer(&d, "tcp", addr, tlsCfg)
		if err != nil {
			return err
		}
		defer conn.Close()
		_ = conn.SetDeadline(deadline)
		c, err := smtp.NewClient(conn, e.host)
		if err != nil {
			return err
		}
		defer c.Close()
		if e.user != "" {
			if err := c.Auth(auth); err != nil {
				return err
			}
		}
		if err := c.Mail(e.from); err != nil {
			return err
		}
		if err := c.Rcpt(to); err != nil {
			return err
		}
		w, err := c.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write(msg); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		return c.Quit()
	}

	// STARTTLS / plain
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(deadline)
	c, err := smtp.NewClient(conn, e.host)
	if err != nil {
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: e.host}); err != nil {
			return err
		}
	} else if requireTLS {
		return fmt.Errorf("SMTP server does not support TLS")
	}
	if e.user != "" {
		if ok, _ := c.Extension("AUTH"); ok {
			if err := c.Auth(auth); err != nil {
				return err
			}
		}
	}
	if err := c.Mail(e.from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
