// Package config charge la configuration depuis les variables d'environnement
// (et, en complément, depuis un fichier .env placé à côté de l'exécutable).
package config

import (
	"bufio"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config regroupe tous les paramètres de l'application.
type Config struct {
	BaseDir     string // dossier de l'exécutable (logs, sorties dry-run, .env)
	DatabaseURL string
	Location    *time.Location

	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     mail.Address

	LogDir    string
	DryRun    bool
	DryRunDir string

	Invoice Invoice
}

// Invoice contient le contenu personnalisable de la facture / du rappel.
// Aucun montant n'est inventé : InvoiceAmount n'apparaît que s'il est renseigné.
type Invoice struct {
	CompanyName    string
	CompanyAddress string
	CompanyContact string // téléphone / email affichés dans l'en-tête et l'email
	Title          string // ex. "Facture - Rappel d'échéance"
	Amount         string // texte libre, ex. "45 000 DZD" (optionnel)
	PaymentInfo    string // coordonnées de paiement / RIB (optionnel)
	Notes          string // mentions complémentaires (optionnel)
}

// Load lit le .env (sans écraser les variables déjà définies) puis l'environnement.
// dryRunFlag force le mode test.
func Load(baseDir string, dryRunFlag bool) (*Config, error) {
	loadDotEnv(filepath.Join(baseDir, ".env"))

	loc, err := time.LoadLocation("Africa/Algiers")
	if err != nil {
		return nil, fmt.Errorf("fuseau Africa/Algiers introuvable : %w", err)
	}

	c := &Config{
		BaseDir:     baseDir,
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Location:    loc,
		LogDir:      envOr("LOG_DIR", filepath.Join(baseDir, "logs")),
		DryRunDir:   envOr("DRY_RUN_DIR", filepath.Join(baseDir, "dry-run")),
		DryRun:      dryRunFlag || envBool("DRY_RUN"),
		Invoice: Invoice{
			CompanyName:    envOr("COMPANY_NAME", ""),
			CompanyAddress: os.Getenv("COMPANY_ADDRESS"),
			CompanyContact: os.Getenv("COMPANY_CONTACT"),
			Title:          envOr("INVOICE_TITLE", "Facture - Rappel d'échéance"),
			Amount:         os.Getenv("INVOICE_AMOUNT"),
			PaymentInfo:    os.Getenv("INVOICE_PAYMENT_INFO"),
			Notes:          os.Getenv("INVOICE_NOTES"),
		},
	}

	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL est obligatoire"))
	}

	// SMTP : obligatoire sauf en mode test (aucun envoi réel).
	c.SMTPHost = strings.TrimSpace(os.Getenv("SMTP_HOST"))
	c.SMTPUsername = os.Getenv("SMTP_USERNAME")
	c.SMTPPassword = os.Getenv("SMTP_PASSWORD")
	portStr := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if !c.DryRun {
		if c.SMTPHost == "" {
			errs = append(errs, errors.New("SMTP_HOST est obligatoire"))
		}
		if portStr == "" {
			errs = append(errs, errors.New("SMTP_PORT est obligatoire"))
		}
		if from == "" {
			errs = append(errs, errors.New("SMTP_FROM est obligatoire"))
		}
	}
	if portStr != "" {
		p, perr := strconv.Atoi(portStr)
		if perr != nil || p < 1 || p > 65535 {
			errs = append(errs, fmt.Errorf("SMTP_PORT invalide : %q", portStr))
		} else {
			c.SMTPPort = p
		}
	}
	if from != "" {
		a, ferr := mail.ParseAddress(from)
		if ferr != nil {
			errs = append(errs, fmt.Errorf("SMTP_FROM invalide : %w", ferr))
		} else {
			c.SMTPFrom = *a
		}
	} else if c.DryRun {
		c.SMTPFrom = mail.Address{Name: "Test", Address: "test@example.invalid"}
	}
	if c.Invoice.CompanyName == "" {
		c.Invoice.CompanyName = c.SMTPFrom.Name
	}
	if c.Invoice.CompanyName == "" {
		c.Invoice.CompanyName = "Votre prestataire"
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return c, nil
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envBool(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "oui":
		return true
	}
	return false
}

// loadDotEnv : mini-parseur KEY=VALUE (commentaires #, guillemets optionnels).
// Les variables déjà présentes dans l'environnement ne sont pas écrasées.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(k), "export "))
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
			v = strings.ReplaceAll(v, `\n`, "\n")
		}
		if _, exists := os.LookupEnv(k); !exists {
			_ = os.Setenv(k, v)
		}
	}
}
