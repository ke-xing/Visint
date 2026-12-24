// Package migrations owns schema changes. Serving requests never applies DDL.
package migrations

import (
	"embed"
	"fmt"
	"sort"

	"gorm.io/gorm"
)

//go:embed *.sql
var files embed.FS

func Check(db *gorm.DB) error {
	entries, err := files.ReadDir(".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		var n int64
		if err := db.Table("visint_migrations").Where("name = ?", entry.Name()).Count(&n).Error; err != nil || n != 1 {
			return fmt.Errorf("migration %s is missing; run backend migrate", entry.Name())
		}
	}
	return nil
}

func Apply(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, q := range []string{
			"SELECT pg_advisory_xact_lock(843761022)",
			"CREATE TABLE IF NOT EXISTS visint_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())",
		} {
			if err := tx.Exec(q).Error; err != nil {
				return err
			}
		}
		entries, err := files.ReadDir(".")
		if err != nil {
			return err
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
		for _, entry := range entries {
			name := entry.Name()
			var count int64
			if err := tx.Table("visint_migrations").Where("name = ?", name).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				continue
			}
			sql, err := files.ReadFile(name)
			if err != nil {
				return err
			}
			if err := tx.Exec(string(sql)).Error; err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			if err := tx.Exec("INSERT INTO visint_migrations(name) VALUES (?)", name).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
