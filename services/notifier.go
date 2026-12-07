// Package services contient le traitement des clients et des notifications.
package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"

	"payment-notifier/config"
	"payment-notifier/mailer"
	"payment-notifier/models"
)

// Notifier parcourt les clients et envoie les rappels.
type Notifier struct {
	DB     *gorm.DB
	Sender mailer.Sender
	Cfg    *config.Config
	Log    *log.Logger
}

// Summary résume une exécution.
type Summary struct{ Total, Sent, Ignored, Failed int }

const dbTimeout = 30 * time.Second

// Run traite tous les clients non payés.
func (n *Notifier) Run(ctx context.Context) (Summary, error) {
	var s Summary
	today := Today(time.Now(), n.Cfg.Location)
	n.Log.Printf("Date de référence : %s (%s)%s", today.Format("02/01/2006"), n.Cfg.Location, map[bool]string{true: " - MODE TEST (aucun envoi, aucune modification en base)"}[n.Cfg.DryRun])

	qctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	var clients []models.Client
	// Seuls les clients non payés peuvent recevoir un rappel.
	if err := n.DB.WithContext(qctx).Where("paid = ?", false).Order("id").Find(&clients).Error; err != nil {
		return s, fmt.Errorf("lecture des clients : %w", err)
	}
	s.Total = len(clients)
	n.Log.Printf("%d client(s) non payé(s) à examiner", s.Total)

	for _, c := range clients {
		if err := ctx.Err(); err != nil {
			return s, err
		}
		n.processClient(ctx, c, today, &s)
	}
	n.Log.Printf("Terminé : %d envoyé(s), %d ignoré(s), %d échec(s) sur %d client(s)", s.Sent, s.Ignored, s.Failed, s.Total)
	return s, nil
}

func (n *Notifier) processClient(ctx context.Context, c models.Client, today time.Time, s *Summary) {
	id := fmt.Sprintf("client #%d (%s)", c.ID, c.Entreprise)

	exp, err := ParseExpiry(c.DNSDtExp, n.Cfg.Location)
	if err != nil {
		n.Log.Printf("IGNORÉ  %s : %v", id, err)
		s.Ignored++
		return
	}
	days := DaysLeft(exp, today)
	if days < 0 {
		n.Log.Printf("IGNORÉ  %s : échéance dépassée (%s, %d jour(s))", id, exp.Format("02/01/2006"), -days)
		s.Ignored++
		return
	}
	level := DueLevel(c, days)
	if level == 0 {
		n.Log.Printf("IGNORÉ  %s : rien à envoyer (J-%d, Not1=%q Not2=%q Not3=%q)", id, days, c.Not1, c.Not2, c.Not3)
		s.Ignored++
		return
	}
	if strings.TrimSpace(c.Mail1) == "" {
		n.Log.Printf("ÉCHEC   %s : notification %d due (J-%d) mais Mail1 est vide", id, level, days)
		s.Failed++
		return
	}

	msg, err := mailer.BuildMessage(mailer.Reminder{
		Client: c, Level: level, DaysLeft: days, ExpDate: exp, Today: today, Invoice: n.Cfg.Invoice,
	})
	if err != nil {
		n.Log.Printf("ÉCHEC   %s : notification %d : %v", id, level, err)
		s.Failed++
		return
	}

	tag := fmt.Sprintf("client%d_N%d_%s", c.ID, level, today.Format("20060102"))
	n.Log.Printf("ENVOI   %s : notification %d (J-%d, échéance %s) -> %s", id, level, days, exp.Format("02/01/2006"), msg.To.Address)
	if err := n.Sender.Send(ctx, msg, tag); err != nil {
		// Échec : l'état n'est pas modifié, un nouvel essai aura lieu au prochain lancement.
		n.Log.Printf("ÉCHEC   %s : envoi de la notification %d : %v (état conservé)", id, level, err)
		s.Failed++
		return
	}
	if n.Cfg.DryRun {
		n.Log.Printf("TEST    %s : notification %d écrite dans %s, base inchangée", id, level, n.Cfg.DryRunDir)
		s.Sent++
		return
	}
	n.Log.Printf("OK      %s : notification %d envoyée", id, level)
	s.Sent++
	n.markDone(ctx, c, level, id)
}

// markDone passe NotX à « fait » APRÈS un envoi confirmé.
// La mise à jour est conditionnelle (NotX <> 'fait') : jamais d'écrasement concurrent.
func (n *Notifier) markDone(ctx context.Context, c models.Client, level int, id string) {
	col := column(level)
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		qctx, cancel := context.WithTimeout(ctx, dbTimeout)
		res := n.DB.WithContext(qctx).Model(&models.Client{}).
			Where("id = ? AND paid = ? AND "+col+" <> ?", c.ID, false, Done).
			Updates(map[string]any{col: Done, "updated_at": time.Now()})
		cancel()
		if res.Error == nil {
			if res.RowsAffected == 0 {
				n.Log.Printf("ATTENTION %s : Not%d déjà à « fait » ou client payé entre-temps", id, level)
			}
			return
		}
		lastErr = res.Error
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	n.Log.Printf("CRITIQUE %s : email %d envoyé MAIS Not%d non mis à jour (%v). Corrigez manuellement pour éviter un doublon.", id, level, level, lastErr)
}
