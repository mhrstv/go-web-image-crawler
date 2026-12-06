package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"imgcrawler/internal/model"
)

const searchLimit = 200

//go:embed schema.sql
var schema string

type Store struct {
	db *sql.DB
}

func Open(dsn string) (*Store, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Migrate() error {
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) Save(ctx context.Context, img model.Image) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO images (url_hash, url, page_url, filename, alt, title, width, height, format, thumbnail)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			page_url = VALUES(page_url),
			filename = VALUES(filename),
			alt = VALUES(alt),
			title = VALUES(title),
			width = VALUES(width),
			height = VALUES(height),
			format = VALUES(format),
			thumbnail = VALUES(thumbnail)`,
		img.Hash(), img.URL, img.PageURL, img.Filename, img.Alt, img.Title, img.Width, img.Height, img.Format, img.Thumbnail)
	return err
}

func (s *Store) Search(ctx context.Context, filter model.Filter) ([]model.Image, error) {
	var conds []string
	var args []any

	like := func(column, value string) {
		if value != "" {
			conds = append(conds, column+" LIKE ?")
			args = append(args, "%"+value+"%")
		}
	}
	number := func(cond string, value int) {
		if value > 0 {
			conds = append(conds, cond)
			args = append(args, value)
		}
	}

	like("url", filter.URL)
	like("page_url", filter.PageURL)
	like("filename", filter.Filename)
	like("alt", filter.Alt)
	like("title", filter.Title)
	if filter.Format != "" {
		conds = append(conds, "format = ?")
		args = append(args, strings.ToLower(filter.Format))
	}
	number("width >= ?", filter.MinWidth)
	number("width <= ?", filter.MaxWidth)
	number("height >= ?", filter.MinHeight)
	number("height <= ?", filter.MaxHeight)

	query := "SELECT id, url, page_url, filename, alt, title, width, height, format, thumbnail, created_at FROM images"
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY id DESC LIMIT ?"
	args = append(args, searchLimit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []model.Image
	for rows.Next() {
		var img model.Image
		err := rows.Scan(&img.ID, &img.URL, &img.PageURL, &img.Filename, &img.Alt, &img.Title, &img.Width, &img.Height, &img.Format, &img.Thumbnail, &img.CreatedAt)
		if err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, rows.Err()
}
