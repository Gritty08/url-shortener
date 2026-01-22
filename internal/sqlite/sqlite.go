package sqlite

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

var (
	ErrUrlExists     = errors.New("this url already in database")
	ErrAliasExists   = errors.New("this alias already in database")
	ErrDbInsertation = errors.New("database insertation error")
)

func Load(db_path string) (*Storage, error) {
	db, err := sql.Open("sqlite", db_path)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS urls (
			url TEXT NOT NULL UNIQUE,
			alias TEXT NOT NULL UNIQUE
		)
	`)
	if err != nil {
		return nil, err
	}

	return &Storage{db: db}, nil
}

func (db *Storage) SaveURL(alias string, url string) (string, error) {
	res := ""
	err := db.db.QueryRow(`SELECT url FROM urls WHERE url=?`, url).Scan(&res)

	if err == sql.ErrNoRows {
		res = ""
		err = db.db.QueryRow(`SELECT alias FROM urls WHERE alias=?`, alias).Scan(&res)
		if err != sql.ErrNoRows {
			return "", ErrAliasExists
		}

		_, err = db.db.Exec(`INSERT INTO urls (alias, url) VALUES (?, ?)`, alias, url)
		if err != nil {
			return "", ErrDbInsertation
		}
		return "", nil

	} else {
		res_new := ""
		db.db.QueryRow(`SELECT alias FROM urls WHERE url=?`, res).Scan(&res_new)
		return res_new, ErrUrlExists
	}
}

func (db *Storage) GetURL(alias string) (string, error) {
	res := ""
	err := db.db.QueryRow(`SELECT url FROM urls WHERE alias = ?`, alias).Scan(&res)
	if err != nil {
		return "", err
	} else if res == "" {
		return "", nil
	}
	return res, nil
}
