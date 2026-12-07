package mailer

import (
	"bytes"
	"strings"

	"github.com/go-pdf/fpdf"
)

// BuildInvoicePDF génère la facture / le document de rappel (PDF A4).
// Aucun montant n'est inventé : la ligne « Montant » n'apparaît que si INVOICE_AMOUNT est défini.
func BuildInvoicePDF(r Reminder) ([]byte, error) {
	r.Client = sanitize(r.Client)
	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("") // accents français avec les polices standard
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AddPage()

	// En-tête : entreprise émettrice
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 8, tr(r.Invoice.CompanyName), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(90, 90, 90)
	if a := strings.TrimSpace(r.Invoice.CompanyAddress); a != "" {
		pdf.MultiCell(0, 5, tr(a), "", "L", false)
	}
	if c := strings.TrimSpace(r.Invoice.CompanyContact); c != "" {
		pdf.MultiCell(0, 5, tr(c), "", "L", false)
	}
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(6)
	pdf.SetDrawColor(180, 180, 180)
	pdf.Line(18, pdf.GetY(), 192, pdf.GetY())
	pdf.Ln(6)

	// Titre + références
	pdf.SetFont("Helvetica", "B", 15)
	pdf.CellFormat(0, 9, tr(r.Invoice.Title), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 6, tr("Référence : "+r.Reference()), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 6, tr("Date d'émission : "+r.Today.Format("02/01/2006")), "", 1, "L", false, 0, "")
	pdf.Ln(4)

	// Client
	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 6, "Client", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	for _, s := range []string{r.Client.Entreprise, r.Client.Adresse1, r.Client.Adresse2, r.Client.Mail1} {
		if s = strings.TrimSpace(s); s != "" {
			pdf.CellFormat(0, 5.5, tr(s), "", 1, "L", false, 0, "")
		}
	}
	pdf.Ln(6)

	// Tableau du service
	rows := [][2]string{{"Service / plan", r.service()}}
	if d := strings.TrimSpace(r.Client.DNS); d != "" {
		rows = append(rows, [2]string{"Nom de domaine (DNS)", d})
	}
	rows = append(rows, [2]string{"Date d'expiration / échéance", r.expFR()})
	if a := strings.TrimSpace(r.Invoice.Amount); a != "" {
		rows = append(rows, [2]string{"Montant", a})
	}
	pdf.SetFillColor(240, 240, 240)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(70, 8, tr("Désignation"), "1", 0, "L", true, 0, "")
	pdf.CellFormat(104, 8, tr("Détail"), "1", 1, "L", true, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	for _, row := range rows {
		pdf.CellFormat(70, 8, tr(row[0]), "1", 0, "L", false, 0, "")
		pdf.CellFormat(104, 8, tr(row[1]), "1", 1, "L", false, 0, "")
	}
	pdf.Ln(6)

	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5.5, tr("Statut : en attente de paiement. Merci de régler cette facture avant le "+r.expFR()+"."), "", "L", false)
	if p := strings.TrimSpace(r.Invoice.PaymentInfo); p != "" {
		pdf.Ln(3)
		pdf.SetFont("Helvetica", "B", 10)
		pdf.CellFormat(0, 6, tr("Modalités de paiement"), "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 10)
		pdf.MultiCell(0, 5.5, tr(p), "", "L", false)
	}
	if n := strings.TrimSpace(r.Invoice.Notes); n != "" {
		pdf.Ln(3)
		pdf.SetFont("Helvetica", "I", 9)
		pdf.MultiCell(0, 5, tr(n), "", "L", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
