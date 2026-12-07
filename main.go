// Application de rappels de paiement : lancée à l'ouverture de session Windows,
// elle envoie les rappels dus puis se termine.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "time/tzdata" // fuseau Africa/Algiers embarqué (Windows n'a pas de base IANA)

	"payment-notifier/config"
	"payment-notifier/database"
	"payment-notifier/instance"
	"payment-notifier/logger"
	"payment-notifier/mailer"
	"payment-notifier/services"
)

const globalTimeout = 20 * time.Minute

func main() { os.Exit(run()) }

func run() int {
	dry := flag.Bool("dry-run", false, "mode test : génère les emails dans ./dry-run sans les envoyer ni modifier la base")
	flag.Parse()

	// Dossier de l'exécutable : le Planificateur de tâches démarre dans System32.
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "chemin de l'exécutable introuvable :", err)
		return 1
	}
	baseDir := filepath.Dir(exe)
	if *dry { // en `go run` l'exécutable est temporaire : on préfère le dossier courant
		if wd, e := os.Getwd(); e == nil && fileExists(filepath.Join(wd, ".env")) {
			baseDir = wd
		}
	}

	cfg, err := config.Load(baseDir, *dry)
	if err != nil {
		// Pas encore de logger : on écrit un fichier d'erreur minimal.
		_ = os.MkdirAll(filepath.Join(baseDir, "logs"), 0o755)
		msg := fmt.Sprintf("%s ERREUR configuration : %v\n", time.Now().Format("2006/01/02 15:04:05"), err)
		_ = os.WriteFile(filepath.Join(baseDir, "logs", "config-error.log"), []byte(msg), 0o644)
		fmt.Fprint(os.Stderr, msg)
		return 2
	}

	lg, closer, err := logger.New(cfg.LogDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "impossible d'ouvrir le fichier de logs :", err)
		return 1
	}
	defer closer.Close()
	lg.Println("=== Démarrage de l'application de rappels de paiement ===")

	release, err := instance.Acquire("PaymentNotifier")
	if err != nil {
		lg.Printf("ARRÊT : %v", err)
		return 3
	}
	defer release()

	ctx, cancel := context.WithTimeout(context.Background(), globalTimeout)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DatabaseURL, lg)
	if err != nil {
		lg.Printf("ERREUR FATALE : %v", err)
		return 4
	}
	defer func() {
		if e := database.Close(db); e != nil {
			lg.Printf("ERREUR fermeture base : %v", e)
		} else {
			lg.Println("Connexion PostgreSQL fermée")
		}
	}()
	lg.Println("Connecté à PostgreSQL")

	var sender mailer.Sender
	if cfg.DryRun {
		sender = &mailer.FileSender{Dir: filepath.Join(cfg.DryRunDir, time.Now().Format("20060102_150405")), From: cfg.SMTPFrom}
	} else {
		sender = &mailer.SMTPSender{Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, From: cfg.SMTPFrom}
	}
	if fs, ok := sender.(*mailer.FileSender); ok {
		cfg.DryRunDir = fs.Dir
	}

	n := &services.Notifier{DB: db, Sender: sender, Cfg: cfg, Log: lg}
	sum, err := n.Run(ctx)
	if err != nil {
		lg.Printf("ERREUR : %v", err)
		return 5
	}
	if sum.Failed > 0 {
		return 6
	}
	return 0
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
