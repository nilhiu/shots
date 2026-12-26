package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // pgx driver

	"github.com/nilhiu/shots/id"
)

type persistentStore struct {
	db *sql.DB
}

func (p *persistentStore) initDB(ctx context.Context) error {
	_, err := p.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS urls (
		id TEXT PRIMARY KEY,
		url TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	return err
}

func (p *persistentStore) GetLongURL(ctx context.Context, id string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	var url string
	if err := p.db.QueryRowContext(
		ctx,
		"SELECT url FROM urls WHERE id = $1",
		id,
	).Scan(&url); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrLongURLNotFound
		}
		return "", err
	}

	return url, nil
}

func (p *persistentStore) PutLongURL(ctx context.Context, url string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	code, err := id.Base62()
	if err != nil {
		return "", err
	}

	_, err = p.db.ExecContext(
		ctx,
		"INSERT INTO urls (id, url) VALUES ($1, $2)",
		code,
		url,
	)
	if err != nil {
		return "", err
	}

	return code, nil
}

func (p *persistentStore) Close() error {
	return p.db.Close()
}

func NewPersistentStore(dsn string) (Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	p := &persistentStore{db}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	if err := p.initDB(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return p, nil
}
