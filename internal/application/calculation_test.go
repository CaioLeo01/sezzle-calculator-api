package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/domain"
)

type fakeHistory struct {
	items      []domain.Calculation
	saved      int
	saveErr    error
	getErr     error
	listErr    error
	lastLimit  int
	lastOffset int
}

func (f *fakeHistory) Save(ctx context.Context, c *domain.Calculation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.saved++
	if f.saveErr != nil {
		return f.saveErr
	}
	c.ID = 42
	c.CreatedAt = time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	f.items = append(f.items, *c)
	return nil
}

func (f *fakeHistory) List(_ context.Context, limit, offset int) ([]domain.Calculation, int64, error) {
	f.lastLimit, f.lastOffset = limit, offset
	return f.items, int64(len(f.items)), f.listErr
}

func (f *fakeHistory) Get(_ context.Context, _ int64) (domain.Calculation, error) {
	if f.getErr != nil {
		return domain.Calculation{}, f.getErr
	}
	if len(f.items) == 0 {
		return domain.Calculation{}, ErrNotFound
	}
	return f.items[0], nil
}

func TestCalculatePersistsOnlySuccessfulResult(t *testing.T) {
	store := &fakeHistory{}
	service := NewCalculationService(store)
	got, err := service.Calculate(context.Background(), domain.Add, []float64{2, 3})
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}
	if got.ID != 42 || got.Result != 5 || store.saved != 1 {
		t.Fatalf("Calculate() = %+v, saved = %d", got, store.saved)
	}

	_, err = service.Calculate(context.Background(), domain.Divide, []float64{1, 0})
	if !errors.Is(err, domain.ErrDivisionByZero) {
		t.Fatalf("Calculate() error = %v, want divide by zero", err)
	}
	if store.saved != 1 {
		t.Fatalf("repository Save called %d times after domain failure, want 1", store.saved)
	}
}

func TestCalculatePropagatesRepositoryError(t *testing.T) {
	want := errors.New("storage unavailable")
	service := NewCalculationService(&fakeHistory{saveErr: want})
	_, err := service.Calculate(context.Background(), domain.Add, []float64{1, 2})
	if !errors.Is(err, want) {
		t.Fatalf("Calculate() error = %v, want wrapped repository error", err)
	}
}

func TestHistoryQueries(t *testing.T) {
	item := domain.Calculation{ID: 7, Operation: domain.Add, Operands: []float64{1, 2}, Result: 3}
	store := &fakeHistory{items: []domain.Calculation{item}}
	service := NewCalculationService(store)

	items, total, err := service.List(context.Background(), 12, 24)
	if err != nil || total != 1 || len(items) != 1 || store.lastLimit != 12 || store.lastOffset != 24 {
		t.Fatalf("List() = %v, %d, %v (last args %d/%d)", items, total, err, store.lastLimit, store.lastOffset)
	}
	got, err := service.Get(context.Background(), 7)
	if err != nil || got.ID != 7 {
		t.Fatalf("Get() = %+v, %v", got, err)
	}
}

func TestGetNotFoundAndRepositoryFailure(t *testing.T) {
	service := NewCalculationService(&fakeHistory{})
	if _, err := service.Get(context.Background(), 10); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() error = %v, want ErrNotFound", err)
	}
	want := errors.New("read failed")
	service = NewCalculationService(&fakeHistory{getErr: want})
	if _, err := service.Get(context.Background(), 10); !errors.Is(err, want) {
		t.Fatalf("Get() error = %v, want wrapped repository error", err)
	}
}

func TestListRepositoryFailure(t *testing.T) {
	want := errors.New("list failed")
	service := NewCalculationService(&fakeHistory{listErr: want})
	if _, _, err := service.List(context.Background(), 10, 0); !errors.Is(err, want) {
		t.Fatalf("List() error = %v, want wrapped repository error", err)
	}
}

func TestCalculatePropagatesCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	service := NewCalculationService(&fakeHistory{})
	if _, err := service.Calculate(ctx, domain.Add, []float64{1, 2}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Calculate() error = %v, want context.Canceled", err)
	}
}
