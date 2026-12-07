package mailer

import (
	"bytes"
	"net/mail"
	"os"
	"strings"
	"testing"
	"time"

	"payment-notifier/config"
	"payment-notifier/models"
)

func sample(level int) Reminder {
	loc, _ := time.LoadLocation("UTC")
	return Reminder{
		Client:   models.Client{ID: 7, Entreprise: "Société Éphémère\r\nBcc: x@y.z", Mail1: "client@example.com", DNS: "exemple.dz", Plan: "Plan Pro"},
		Level:    level,
		DaysLeft: 5,
		ExpDate:  time.Date(2026, 4, 1, 0, 0, 0, 0, loc),
		Today:    time.Date(2026, 3, 27, 0, 0, 0, 0, loc),
		Invoice:  config.Invoice{CompanyName: "Ma Société", Title: "Facture - Rappel d'échéance"},
	}
}

func TestBuildMessageAndPDF(t *testing.T) {
	for lvl := 1; lvl <= 3; lvl++ {
		m, err := BuildMessage(sample(lvl))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(m.Attachments[0].Data, []byte("%PDF")) {
			t.Fatal("PDF invalide")
		}
		raw, err := m.Build(mail.Address{Name: "Ma Société", Address: "no-reply@example.com"}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		// Pas d'injection d'en-tête via le nom de l'entreprise
		if strings.Contains(string(raw), "\r\nBcc:") {
			t.Fatal("injection d'en-tête possible")
		}
		if lvl == 3 {
			_ = os.WriteFile("/tmp/sample.eml", raw, 0o644)
			_ = os.WriteFile("/tmp/sample.pdf", m.Attachments[0].Data, 0o644)
		}
	}
	bad := sample(1)
	bad.Client.Mail1 = "pas-un-email"
	if _, err := BuildMessage(bad); err == nil {
		t.Fatal("email invalide accepté")
	}
}
