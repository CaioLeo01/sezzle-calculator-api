package application

import (
	"context"
	"fmt"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/domain"
)

type CalculationService struct {
	history HistoryRepository
}

func NewCalculationService(history HistoryRepository) *CalculationService {
	return &CalculationService{history: history}
}

func (s *CalculationService) Calculate(ctx context.Context, operation domain.Operation, operands []float64) (domain.Calculation, error) {
	result, err := domain.Evaluate(operation, operands)
	if err != nil {
		return domain.Calculation{}, err
	}
	calculation := domain.Calculation{Operation: operation, Operands: append([]float64(nil), operands...), Result: result}
	if err := s.history.Save(ctx, &calculation); err != nil {
		return domain.Calculation{}, fmt.Errorf("save calculation: %w", err)
	}
	return calculation, nil
}

func (s *CalculationService) List(ctx context.Context, limit, offset int) ([]domain.Calculation, int64, error) {
	items, total, err := s.history.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list calculations: %w", err)
	}
	return items, total, nil
}

func (s *CalculationService) Get(ctx context.Context, id int64) (domain.Calculation, error) {
	item, err := s.history.Get(ctx, id)
	if err != nil {
		return domain.Calculation{}, fmt.Errorf("get calculation: %w", err)
	}
	return item, nil
}
