package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/application"
	"github.com/CaioLeo01/sezzle-calculator-api/internal/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Save(ctx context.Context, calculation *domain.Calculation) error {
	operands, err := json.Marshal(calculation.Operands)
	if err != nil {
		return fmt.Errorf("encode operands: %w", err)
	}
	query := `INSERT INTO calculations (operation, operands, result) VALUES ($1, $2::jsonb, $3) RETURNING id, created_at`
	if err := r.db.QueryRowContext(ctx, query, calculation.Operation, operands, calculation.Result).Scan(&calculation.ID, &calculation.CreatedAt); err != nil {
		return fmt.Errorf("insert calculation: %w", err)
	}
	return nil
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]domain.Calculation, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM calculations`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count calculations: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id, operation, operands, result, created_at FROM calculations ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query calculations: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Calculation, 0, limit)
	for rows.Next() {
		var item domain.Calculation
		var operands []byte
		if err := rows.Scan(&item.ID, &item.Operation, &operands, &item.Result, &item.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan calculation: %w", err)
		}
		if err := json.Unmarshal(operands, &item.Operands); err != nil {
			return nil, 0, fmt.Errorf("decode calculation operands: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate calculations: %w", err)
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int64) (domain.Calculation, error) {
	var item domain.Calculation
	var operands []byte
	err := r.db.QueryRowContext(ctx, `SELECT id, operation, operands, result, created_at FROM calculations WHERE id = $1`, id).Scan(&item.ID, &item.Operation, &operands, &item.Result, &item.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Calculation{}, application.ErrNotFound
	}
	if err != nil {
		return domain.Calculation{}, fmt.Errorf("select calculation: %w", err)
	}
	if err := json.Unmarshal(operands, &item.Operands); err != nil {
		return domain.Calculation{}, fmt.Errorf("decode calculation operands: %w", err)
	}
	return item, nil
}
