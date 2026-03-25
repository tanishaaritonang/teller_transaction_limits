package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// TellerTransactionLimit represents a teller's transaction limit configuration.
type TellerTransactionLimit struct {
	ID                int32
	TellerID          int32
	TransactionTypeID int32
	SingleTxnLimit    float64
	DailyLimit        float64
	EffectiveFrom     time.Time
	EffectiveTo       time.Time
	SetBy             int32
	CreatedAt         time.Time
}

// TellerTransactionLimitsRepo is the repository interface for teller transaction limits.
type TellerTransactionLimitsRepo interface {
	Create(ctx context.Context, t *TellerTransactionLimit) (*TellerTransactionLimit, error)
	Update(ctx context.Context, t *TellerTransactionLimit) (*TellerTransactionLimit, error)
	GetByID(ctx context.Context, id int32) (*TellerTransactionLimit, error)
	GetActiveLimit(ctx context.Context, tellerID, transactionTypeID int32) (*TellerTransactionLimit, error)
	List(ctx context.Context) ([]*TellerTransactionLimit, error)
	Delete(ctx context.Context, id int32) error
}

// TellerTransactionLimitsUsecase is the usecase for teller transaction limits.
type TellerTransactionLimitsUsecase struct {
	repo TellerTransactionLimitsRepo
	log  *log.Helper
}

// NewTellerTransactionLimitsUsecase creates a new teller transaction limits usecase.
func NewTellerTransactionLimitsUsecase(repo TellerTransactionLimitsRepo, logger log.Logger) *TellerTransactionLimitsUsecase {
	return &TellerTransactionLimitsUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// CreateTellerTransactionLimits creates a new teller transaction limit.
func (uc *TellerTransactionLimitsUsecase) CreateTellerTransactionLimits(ctx context.Context, t *TellerTransactionLimit) (*TellerTransactionLimit, error) {
	uc.log.WithContext(ctx).Infof("CreateTellerTransactionLimits: teller_id=%d, transaction_type_id=%d", t.TellerID, t.TransactionTypeID)

	saved, err := uc.repo.Create(ctx, t)
	if err != nil {
		return nil, err
	}

	return saved, nil
}

// UpdateTellerTransactionLimits updates an existing teller transaction limit.
func (uc *TellerTransactionLimitsUsecase) UpdateTellerTransactionLimits(ctx context.Context, t *TellerTransactionLimit) (*TellerTransactionLimit, error) {
	uc.log.WithContext(ctx).Infof("UpdateTellerTransactionLimits: id=%d", t.ID)
	return uc.repo.Update(ctx, t)
}

// GetTellerTransactionLimits gets a teller transaction limit by ID.
func (uc *TellerTransactionLimitsUsecase) GetTellerTransactionLimits(ctx context.Context, id int32) (*TellerTransactionLimit, error) {
	return uc.repo.GetByID(ctx, id)
}

// GetActiveLimit gets the active limit for a teller and transaction type.
func (uc *TellerTransactionLimitsUsecase) GetActiveLimit(ctx context.Context, tellerID, transactionTypeID int32) (*TellerTransactionLimit, error) {
	return uc.repo.GetActiveLimit(ctx, tellerID, transactionTypeID)
}

// ListTellerTransactionLimits lists all teller transaction limits.
func (uc *TellerTransactionLimitsUsecase) ListTellerTransactionLimits(ctx context.Context) ([]*TellerTransactionLimit, error) {
	return uc.repo.List(ctx)
}

// DeleteTellerTransactionLimit deletes a teller transaction limit.
func (uc *TellerTransactionLimitsUsecase) DeleteTellerTransactionLimit(ctx context.Context, id int32) error {
	uc.log.WithContext(ctx).Infof("DeleteTellerTransactionLimit: id=%d", id)
	return uc.repo.Delete(ctx, id)
}
