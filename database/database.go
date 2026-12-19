package database

import (
	"database/sql"
	_ "embed"
	"errors"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
	"os"
	"strings"
)

//go:embed schema.sql
var schema string

//go:embed seed.sql
var seed string

func Open() (*sql.DB, error) {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	if err = setup(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Начальные данные добавляем только при первом запуске на пустой БД.
func setup(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var fresh bool
	err = tx.QueryRow("SELECT to_regclass('public.users') IS NULL").Scan(&fresh)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(schema); err != nil {
		return err
	}
	if fresh {
		if _, err = tx.Exec(seed); err != nil {
			return err
		}
		for _, role := range []string{"admin", "user"} {
			password := os.Getenv("ARENA_" + strings.ToUpper(role))
			if len(password) < 8 {
				return errors.New("задай ARENA_ADMIN и ARENA_USER (8–72 байта)")
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			_, err = tx.Exec("INSERT INTO users(username,password_hash,role) VALUES($1,$2,$3)", role, string(hash), role)
			if err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec("DELETE FROM sessions WHERE expires_at <= now()")
	if err != nil {
		return err
	}
	return tx.Commit()
}
