package repository

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/LynxSumit/Clipr/utils"
)

type URLRepository struct {
	db *sql.DB
}

func NewURLRepository() *URLRepository {
	connectStr := utils.GoDotEnvVariable("NEON_DB_URL")
	if connectStr == "" {
		log.Fatalf("Error Loading Environment Variable")
	}
	database := NewPostgresDB(connectStr)

	return &URLRepository{
		db: database,
	}
}

func (u *URLRepository) Save(code, url string) error {
	_, err := u.db.Exec("INSERT INTO urls (code, original_url) VALUES ($1, $2)", code, url)
	if err != nil {
		log.Printf("Error saving URL: %v", err)
	}
	return err
}

func (u *URLRepository) Get(code string) (string, error) {
	var url string
	err := u.db.QueryRow("SELECT original_url FROM urls WHERE code = $1", code).Scan(&url)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("URL not found for code: %s", code)
		}
		log.Printf("Database error: %v", err)
		return "", err
	}
	return url, nil
}
