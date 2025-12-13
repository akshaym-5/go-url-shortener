package shortener

import (
	"database/sql"

	"github.com/redis/go-redis/v9"
)

type Repo struct {
	db  *sql.DB
	rdb *redis.Client
}

func NewRepo(db *sql.DB, rdb *redis.Client) *Repo {
	return &Repo{db: db, rdb: rdb}
}

func (r *Repo) Save(shortID, original string) error {
	_, err := r.db.Exec(`INSERT INTO urls (short_id, original_url) VALUES ($1, $2)`, shortID, original)
	return err
}

func (r *Repo) Delete(shortID string) error {
	_, err := r.db.Exec(`UPDATE urls SET is_deleted = TRUE WHERE short_id = $1`, shortID)
	return err
}

func (r *Repo) Get(shortID string) (string, error) {
	var original string
	row := r.db.QueryRow(`SELECT original_url FROM urls WHERE short_id = $1 LIMIT 1`, shortID)
	err := row.Scan(&original)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return original, err
}
