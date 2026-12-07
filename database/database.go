// Package database gère la connexion PostgreSQL (Neon) via GORM.
package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	maxAttempts    = 5
	attemptTimeout = 30 * time.Second // Neon peut mettre quelques secondes à se réveiller
	retryDelay     = 15 * time.Second // le réseau peut ne pas être prêt juste après l'ouverture de session
)

// Connect ouvre la connexion avec plusieurs tentatives et des délais d'attente.
func Connect(ctx context.Context, url string, lg *log.Logger) (*gorm.DB, error) {
	var lastErr error
	for i := 1; i <= maxAttempts; i++ {
		db, err := open(ctx, url)
		if err == nil {
			return db, nil
		}
		lastErr = err
		lg.Printf("ERREUR connexion PostgreSQL (tentative %d/%d) : %v", i, maxAttempts, err)
		if i == maxAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryDelay):
		}
	}
	return nil, fmt.Errorf("connexion PostgreSQL impossible après %d tentatives : %w", maxAttempts, lastErr)
}

func open(ctx context.Context, url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		Logger:         gormlogger.Default.LogMode(gormlogger.Silent), // évite de logger des données sensibles
		PrepareStmt:    false,
		TranslateError: true,
	})
	if err != nil {
		return nil, redact(err, url)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(2)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	pctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()
	if err := sqlDB.PingContext(pctx); err != nil {
		_ = sqlDB.Close()
		return nil, redact(err, url)
	}
	return db, nil
}

// Close ferme proprement le pool de connexions.
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// redact évite qu'une URL contenant des identifiants apparaisse dans les logs.
func redact(err error, url string) error {
	msg := err.Error()
	if url != "" {
		msg = strings.ReplaceAll(msg, url, "<DATABASE_URL>")
	}
	return errors.New(msg)
}
