package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Sender envoie (ou simule l'envoi d') un message. Nil signifie « envoi confirmé ».
type Sender interface {
	Send(ctx context.Context, m Message, tag string) error
}

// SMTPSender envoie via SMTP avec TLS obligatoire (STARTTLS ou TLS implicite sur 465).
type SMTPSender struct {
	Host     string
	Port     int
	Username string
	Password string
	From     mail.Address
}

const (
	dialTimeout = 20 * time.Second
	sessTimeout = 90 * time.Second
)

func (s *SMTPSender) Send(ctx context.Context, m Message, _ string) error {
	raw, err := m.Build(s.From, time.Now())
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	tlsCfg := &tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12}
	d := &net.Dialer{Timeout: dialTimeout}

	var conn net.Conn
	if s.Port == 465 {
		conn, err = tls.DialWithDialer(d, "tcp", addr, tlsCfg)
	} else {
		conn, err = d.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("connexion SMTP : %w", err)
	}
	_ = conn.SetDeadline(time.Now().Add(sessTimeout))

	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("session SMTP : %w", err)
	}
	defer c.Close()

	if s.Port != 465 {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return fmt.Errorf("le serveur SMTP ne propose pas STARTTLS (connexion non chiffrée refusée)")
		}
		if err := c.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("STARTTLS : %w", err)
		}
	}
	if s.Username != "" {
		if err := c.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return fmt.Errorf("authentification SMTP : %w", err)
		}
	}
	if err := c.Mail(s.From.Address); err != nil {
		return fmt.Errorf("MAIL FROM : %w", err)
	}
	if err := c.Rcpt(m.To.Address); err != nil {
		return fmt.Errorf("RCPT TO : %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("DATA : %w", err)
	}
	if _, err := w.Write(raw); err != nil {
		return fmt.Errorf("écriture du message : %w", err)
	}
	// Close() renvoie nil seulement si le serveur a répondu 250 : c'est la confirmation d'envoi.
	if err := w.Close(); err != nil {
		return fmt.Errorf("message refusé par le serveur : %w", err)
	}
	_ = c.Quit()
	return nil
}

// FileSender (mode test) : écrit le .eml dans un dossier, n'envoie rien.
type FileSender struct {
	Dir  string
	From mail.Address
}

func (f *FileSender) Send(_ context.Context, m Message, tag string) error {
	raw, err := m.Build(f.From, time.Now())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(f.Dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(f.Dir, tag+".eml"), raw, 0o644)
}
