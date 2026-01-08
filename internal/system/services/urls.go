package services

import (
	"cortyco/internal/system/models"
	"database/sql"

	"github.com/gofrs/uuid/v5"
	"github.com/leapkit/core/db"
)

type urlService struct {
	conn db.ConnFn
}

func NewURLService(con db.ConnFn) *urlService {
	return &urlService{
		conn: con,
	}
}

func (s *urlService) Save(url *models.URL) error {
	db, err := s.conn()
	if err != nil {
		return err
	}

	if url.ID == uuid.Nil {
		url.ID = uuid.Must(uuid.NewV7())
	}

	query := `INSERT INTO urls (id, original, short, expire_at, created_at, updated_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`

	_, err = db.Exec(query, url.ID, url.Original, url.Shorten, nil)
	if err != nil {
		return err
	}

	return nil
}

func (s *urlService) FindByCode(code string) (models.URL, error) {
	db, err := s.conn()
	if err != nil {
		return models.URL{}, err
	}

	var url models.URL
	query := `SELECT id, original, short FROM urls WHERE short = ? LIMIT 1`

	err = db.QueryRow(query, code).Scan(&url.ID, &url.Original, &url.Shorten)
	if err != nil && err != sql.ErrNoRows {
		return models.URL{}, err
	}

	return url, nil
}
