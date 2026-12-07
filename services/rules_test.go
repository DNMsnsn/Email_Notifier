package services

import (
	"testing"
	"time"

	"payment-notifier/models"
)

func TestLevelFor(t *testing.T) {
	cases := map[int]int{-5: 0, -1: 0, 0: 3, 1: 3, 7: 3, 8: 2, 15: 2, 16: 1, 30: 1, 31: 0, 90: 0}
	for days, want := range cases {
		if got := LevelFor(days); got != want {
			t.Errorf("LevelFor(%d)=%d, attendu %d", days, got, want)
		}
	}
}

func TestDueLevel(t *testing.T) {
	todo := models.Client{Not1: "pas encore", Not2: "pas encore", Not3: "pas encore"}
	if DueLevel(todo, 20) != 1 || DueLevel(todo, 10) != 2 || DueLevel(todo, 3) != 3 {
		t.Fatal("niveaux incorrects pour un client sans notification")
	}
	// Déjà envoyée -> jamais renvoyée (y compris variantes de casse / espaces)
	done := models.Client{Not1: "fait", Not2: " FAIT ", Not3: "Fait"}
	for _, d := range []int{20, 10, 3, 0} {
		if DueLevel(done, d) != 0 {
			t.Errorf("J-%d : renvoi alors que « fait »", d)
		}
	}
	// Seule la fenêtre courante compte : J-3 avec Not1 et Not2 non faits -> uniquement la 3.
	if DueLevel(todo, 3) != 3 {
		t.Error("J-3 doit déclencher uniquement la notification 3")
	}
	// Payé / dépassé / trop tôt -> rien
	paid := todo
	paid.Paid = true
	if DueLevel(paid, 20) != 0 || DueLevel(todo, -1) != 0 || DueLevel(todo, 45) != 0 {
		t.Error("aucun envoi attendu (payé / dépassé / >30 j)")
	}
	// Not2 fait mais Not1 non : à J-20 on envoie la 1 ; à J-10 rien.
	mix := models.Client{Not1: "pas encore", Not2: "fait", Not3: "pas encore"}
	if DueLevel(mix, 20) != 1 || DueLevel(mix, 10) != 0 {
		t.Error("cas mixte incorrect")
	}
}

func TestDaysLeftAlgiers(t *testing.T) {
	loc, err := time.LoadLocation("Africa/Algiers")
	if err != nil {
		t.Skip("tzdata indisponible")
	}
	// 23h30 UTC le 9 = 00h30 le 10 à Alger (UTC+1) : la date du jour est le 10.
	now := time.Date(2026, 3, 9, 23, 30, 0, 0, time.UTC)
	today := Today(now, loc)
	exp, _ := ParseExpiry("2026-03-26", loc)
	if d := DaysLeft(exp, today); d != 16 {
		t.Errorf("DaysLeft=%d, attendu 16", d)
	}
	if _, err := ParseExpiry("n'importe quoi", loc); err == nil {
		t.Error("date invalide acceptée")
	}
}
