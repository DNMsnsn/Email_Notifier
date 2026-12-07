package mailer

import (
	"fmt"
	"html"
	"net/mail"
	"strings"
	"time"

	"payment-notifier/config"
	"payment-notifier/models"
)

// Reminder rassemble les données d'un rappel de paiement.
type Reminder struct {
	Client   models.Client
	Level    int // 1, 2 ou 3
	DaysLeft int
	ExpDate  time.Time
	Today    time.Time
	Invoice  config.Invoice
}

func (r Reminder) service() string {
	if p := strings.TrimSpace(r.Client.Plan); p != "" {
		return p
	}
	return "Hébergement et nom de domaine"
}

func (r Reminder) expFR() string { return r.ExpDate.Format("02/01/2006") }

// Reference est un identifiant de document (pas un numéro de facture comptable).
func (r Reminder) Reference() string {
	return fmt.Sprintf("RAPPEL-%d-N%d-%s", r.Client.ID, r.Level, r.Today.Format("20060102"))
}

func (r Reminder) daysText() string {
	switch r.DaysLeft {
	case 0:
		return "aujourd'hui"
	case 1:
		return "demain"
	}
	return fmt.Sprintf("dans %d jours", r.DaysLeft)
}

// BuildMessage génère l'email (texte + HTML) et la facture PDF en pièce jointe.
func BuildMessage(r Reminder) (Message, error) {
	r.Client = sanitize(r.Client)
	to, err := mail.ParseAddress(strings.TrimSpace(r.Client.Mail1))
	if err != nil {
		return Message{}, fmt.Errorf("adresse email client invalide (%q) : %w", r.Client.Mail1, err)
	}
	to.Name = oneLine(r.Client.Entreprise)

	var subject, intro, closing string
	switch r.Level {
	case 1:
		subject = fmt.Sprintf("Rappel : échéance de paiement le %s - %s", r.expFR(), r.Client.Entreprise)
		intro = fmt.Sprintf("Nous vous informons que l'échéance de votre service arrive le %s, soit %s. Afin d'assurer la continuité de votre service, nous vous invitons à procéder au règlement.", r.expFR(), r.daysText())
		closing = "Vous trouverez en pièce jointe la facture correspondante."
	case 2:
		subject = fmt.Sprintf("Deuxième rappel : paiement à effectuer avant le %s - %s", r.expFR(), r.Client.Entreprise)
		intro = fmt.Sprintf("Sauf erreur de notre part, nous n'avons pas encore reçu le règlement de votre service, qui arrive à échéance le %s (%s). Nous vous remercions de bien vouloir régulariser votre situation dans les meilleurs délais.", r.expFR(), r.daysText())
		closing = "La facture est jointe à ce message. Si votre paiement a été effectué entre-temps, nous vous prions de ne pas tenir compte de ce rappel."
	default:
		subject = fmt.Sprintf("Dernier rappel : échéance le %s - %s", r.expFR(), r.Client.Entreprise)
		intro = fmt.Sprintf("Votre service arrive à échéance le %s (%s) et nous n'avons toujours pas reçu votre règlement. Il s'agit de notre dernier rappel : sans paiement avant cette date, la continuité de votre service ne pourra plus être garantie.", r.expFR(), r.daysText())
		closing = "La facture est jointe à ce message. Si votre paiement a été effectué entre-temps, nous vous prions de ne pas tenir compte de ce rappel et nous vous en remercions."
	}

	pdf, err := BuildInvoicePDF(r)
	if err != nil {
		return Message{}, fmt.Errorf("génération de la facture PDF : %w", err)
	}

	type line struct{ k, v string }
	lines := []line{
		{"Entreprise", r.Client.Entreprise},
		{"Service / plan", r.service()},
	}
	if d := strings.TrimSpace(r.Client.DNS); d != "" {
		lines = append(lines, line{"Nom de domaine (DNS)", d})
	}
	lines = append(lines, line{"Date d'expiration", r.expFR()})
	if a := strings.TrimSpace(r.Invoice.Amount); a != "" {
		lines = append(lines, line{"Montant", a})
	}

	var tx, hb strings.Builder
	fmt.Fprintf(&tx, "Bonjour,\n\n%s\n\n", intro)
	hb.WriteString(`<div style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#222;line-height:1.5">`)
	fmt.Fprintf(&hb, "<p>Bonjour,</p><p>%s</p>", html.EscapeString(intro))
	hb.WriteString(`<table style="border-collapse:collapse;margin:12px 0">`)
	for _, l := range lines {
		fmt.Fprintf(&tx, "- %s : %s\n", l.k, l.v)
		fmt.Fprintf(&hb, `<tr><td style="padding:4px 12px 4px 0;color:#555">%s</td><td style="padding:4px 0"><strong>%s</strong></td></tr>`,
			html.EscapeString(l.k), html.EscapeString(l.v))
	}
	hb.WriteString("</table>")
	fmt.Fprintf(&tx, "\n%s\n", closing)
	fmt.Fprintf(&hb, "<p>%s</p>", html.EscapeString(closing))
	if p := strings.TrimSpace(r.Invoice.PaymentInfo); p != "" {
		fmt.Fprintf(&tx, "\nModalités de paiement :\n%s\n", p)
		fmt.Fprintf(&hb, "<p><strong>Modalités de paiement :</strong><br>%s</p>", strings.ReplaceAll(html.EscapeString(p), "\n", "<br>"))
	}
	sign := r.Invoice.CompanyName
	if c := strings.TrimSpace(r.Invoice.CompanyContact); c != "" {
		sign += "\n" + c
	}
	fmt.Fprintf(&tx, "\nCordialement,\n%s\n", sign)
	fmt.Fprintf(&hb, "<p>Cordialement,<br>%s</p></div>", strings.ReplaceAll(html.EscapeString(sign), "\n", "<br>"))

	return Message{
		To:      *to,
		Subject: subject,
		Text:    tx.String(),
		HTML:    hb.String(),
		Attachments: []Attachment{{
			Filename:    r.Reference() + ".pdf",
			ContentType: "application/pdf",
			Data:        pdf,
		}},
	}, nil
}

// sanitize ramène les champs texte du client sur une seule ligne (pas de retour chariot dans un email).
func sanitize(c models.Client) models.Client {
	c.Entreprise = oneLine(c.Entreprise)
	c.Adresse1 = oneLine(c.Adresse1)
	c.Adresse2 = oneLine(c.Adresse2)
	c.DNS = oneLine(c.DNS)
	c.Plan = oneLine(c.Plan)
	c.Mail1 = oneLine(c.Mail1)
	return c
}
