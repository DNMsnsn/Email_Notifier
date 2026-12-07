package services

import (
	"fmt"
	"math"
	"strings"
	"time"

	"payment-notifier/models"
)

// Done est la valeur qui marque une notification comme envoyée.
const Done = "fait"

// IsDone : la notification est-elle déjà envoyée ? (insensible à la casse et aux espaces)
func IsDone(v string) bool { return strings.EqualFold(strings.TrimSpace(v), Done) }

// ParseExpiry lit "AAAA-MM-JJ" (un horodatage ISO est toléré : seuls les 10 premiers caractères comptent)
// et renvoie minuit, dans le fuseau demandé.
func ParseExpiry(s string, loc *time.Location) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) > 10 {
		s = s[:10]
	}
	t, err := time.ParseInLocation("2006-01-02", s, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("date d'expiration invalide %q", s)
	}
	return t, nil
}

// Today renvoie la date du jour (minuit) dans le fuseau demandé.
func Today(now time.Time, loc *time.Location) time.Time {
	n := now.In(loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc)
}

// DaysLeft : nombre de jours calendaires entre aujourd'hui et l'expiration (négatif si dépassée).
func DaysLeft(exp, today time.Time) int {
	return int(math.Round(exp.Sub(today).Hours() / 24))
}

// LevelFor donne le niveau de rappel correspondant au nombre de jours restants :
//
//	16..30 -> 1 | 8..15 -> 2 | 0..7 -> 3 | autre (>30 ou dépassé) -> 0 (aucun envoi)
func LevelFor(days int) int {
	switch {
	case days < 0 || days > 30:
		return 0
	case days >= 16:
		return 1
	case days >= 8:
		return 2
	default:
		return 3
	}
}

// DueLevel combine toutes les règles : renvoie le niveau (1-3) à envoyer, ou 0.
// Un seul niveau est possible par exécution (celui de la fenêtre courante) et
// seulement s'il n'est pas déjà « fait ».
func DueLevel(c models.Client, days int) int {
	if c.Paid {
		return 0
	}
	lvl := LevelFor(days)
	var state string
	switch lvl {
	case 1:
		state = c.Not1
	case 2:
		state = c.Not2
	case 3:
		state = c.Not3
	default:
		return 0
	}
	if IsDone(state) {
		return 0
	}
	return lvl
}

// column renvoie la colonne SQL du niveau.
func column(level int) string {
	switch level {
	case 1:
		return "not1"
	case 2:
		return "not2"
	case 3:
		return "not3"
	}
	return ""
}
