package application

import (
	"context"
	"errors"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/domain"
)

var ErrNotFound = errors.New("calculation not found")

type HistoryRepository interface {
	Save(context.Context, *domain.Calculation) error
	List(context.Context, int, int) ([]domain.Calculation, int64, error)
	Get(context.Context, int64) (domain.Calculation, error)
}

type ReadinessChecker interface {
	PingContext(context.Context) error
}
