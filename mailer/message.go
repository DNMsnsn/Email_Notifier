// Package mailer construit les emails (texte + HTML + facture PDF) et les envoie par SMTP.
package mailer

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"mime"
	"net/mail"
	"strings"
	"time"
)

// Attachment est une pièce jointe.
type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Message est un email prêt à être construit.
type Message struct {
	To          mail.Address
	Subject     string
	Text        string
	HTML        string
	Attachments []Attachment
}

func randomID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func wrap76(b []byte) string {
	enc := base64.StdEncoding.EncodeToString(b)
	var sb strings.Builder
	for len(enc) > 76 {
		sb.WriteString(enc[:76] + "\r\n")
		enc = enc[76:]
	}
	sb.WriteString(enc + "\r\n")
	return sb.String()
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.ReplaceAll(s, "\n", " ")
}

// Build produit le message MIME complet (RFC 5322) :
// multipart/mixed { multipart/alternative { text, html }, pièces jointes }.
func (m Message) Build(from mail.Address, now time.Time) ([]byte, error) {
	if m.To.Address == "" {
		return nil, fmt.Errorf("destinataire vide")
	}
	mixed, alt := "mix_"+randomID(), "alt_"+randomID()
	domain := "localhost"
	if i := strings.LastIndex(from.Address, "@"); i >= 0 {
		domain = from.Address[i+1:]
	}

	var b bytes.Buffer
	h := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	h("From", from.String())
	h("To", m.To.String())
	h("Subject", mime.QEncoding.Encode("utf-8", oneLine(m.Subject)))
	h("Date", now.Format(time.RFC1123Z))
	h("Message-ID", "<"+randomID()+"@"+domain+">")
	h("MIME-Version", "1.0")
	h("Content-Type", fmt.Sprintf("multipart/mixed; boundary=%q", mixed))
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n", mixed, alt)
	part := func(ct, body string) {
		fmt.Fprintf(&b, "--%s\r\nContent-Type: %s; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n%s", alt, ct, wrap76([]byte(body)))
	}
	part("text/plain", m.Text)
	part("text/html", m.HTML)
	fmt.Fprintf(&b, "--%s--\r\n", alt)

	for _, a := range m.Attachments {
		name := mime.QEncoding.Encode("utf-8", oneLine(a.Filename))
		fmt.Fprintf(&b, "--%s\r\nContent-Type: %s; name=%q\r\nContent-Transfer-Encoding: base64\r\nContent-Disposition: attachment; filename=%q\r\n\r\n%s",
			mixed, a.ContentType, name, name, wrap76(a.Data))
	}
	fmt.Fprintf(&b, "--%s--\r\n", mixed)
	return b.Bytes(), nil
}
