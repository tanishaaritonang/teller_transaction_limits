package data

import (
	"context"
	"database/sql"
	"strconv"

	"teller_transaction_limits/internal/biz"
	"teller_transaction_limits/internal/data/db"

	"github.com/go-kratos/kratos/v2/log"
)

type TellerTransactionLimitsRepo struct {
	data *Data
	log  *log.Helper
}

func NewTellerTransactionLimitsRepo(data *Data, logger log.Logger) biz.TellerTransactionLimitsRepo {
	return &TellerTransactionLimitsRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *TellerTransactionLimitsRepo) Create(ctx context.Context, t *biz.TellerTransactionLimit) (*biz.TellerTransactionLimit, error) {
	row, err := r.data.query.CreateTellerTransactionLimit(ctx, db.CreateTellerTransactionLimitParams{
		TellerID:          t.TellerID,
		TransactionTypeID: t.TransactionTypeID,
		SingleTxnLimit:    float64ToString(t.SingleTxnLimit),
		DailyLimit:        float64ToString(t.DailyLimit),
		EffectiveFrom:     t.EffectiveFrom,
		EffectiveTo:       sql.NullTime{Time: t.EffectiveTo, Valid: !t.EffectiveTo.IsZero()},
		SetBy:             t.SetBy,
	})
	if err != nil {
		return nil, err
	}

	t.ID = row.ID
	t.CreatedAt = row.CreatedAt
	return t, nil
}

func (r *TellerTransactionLimitsRepo) Update(ctx context.Context, t *biz.TellerTransactionLimit) (*biz.TellerTransactionLimit, error) {
	row, err := r.data.query.UpdateTellerTransactionLimit(ctx, db.UpdateTellerTransactionLimitParams{
		ID:             t.ID,
		SingleTxnLimit: float64ToString(t.SingleTxnLimit),
		DailyLimit:     float64ToString(t.DailyLimit),
		EffectiveTo:    sql.NullTime{Time: t.EffectiveTo, Valid: !t.EffectiveTo.IsZero()},
	})
	if err != nil {
		return nil, err
	}

	t.SingleTxnLimit = stringToFloat64(row.SingleTxnLimit)
	t.DailyLimit = stringToFloat64(row.DailyLimit)
	t.EffectiveTo = row.EffectiveTo.Time
	return t, nil
}

func (r *TellerTransactionLimitsRepo) GetByID(ctx context.Context, id int32) (*biz.TellerTransactionLimit, error) {
	row, err := r.data.query.GetTellerTransactionLimitByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toBizTellerTransactionLimit(row), nil
}

func (r *TellerTransactionLimitsRepo) GetActiveLimit(ctx context.Context, tellerID, transactionTypeID int32) (*biz.TellerTransactionLimit, error) {
	row, err := r.data.query.GetActiveLimit(ctx, db.GetActiveLimitParams{
		TellerID:          tellerID,
		TransactionTypeID: transactionTypeID,
	})
	if err != nil {
		return nil, err
	}

	return toBizTellerTransactionLimit(row), nil
}

func (r *TellerTransactionLimitsRepo) List(ctx context.Context) ([]*biz.TellerTransactionLimit, error) {
	rows, err := r.data.query.ListTellerTransactionLimits(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*biz.TellerTransactionLimit, len(rows))
	for i, row := range rows {
		result[i] = toBizTellerTransactionLimit(row)
	}
	return result, nil
}

func (r *TellerTransactionLimitsRepo) Delete(ctx context.Context, id int32) error {
	return r.data.query.DeleteTellerTransactionLimit(ctx, id)
}

func toBizTellerTransactionLimit(row db.TellerTransactionLimit) *biz.TellerTransactionLimit {
	t := &biz.TellerTransactionLimit{
		ID:                row.ID,
		TellerID:          row.TellerID,
		TransactionTypeID: row.TransactionTypeID,
		SingleTxnLimit:    stringToFloat64(row.SingleTxnLimit),
		DailyLimit:        stringToFloat64(row.DailyLimit),
		EffectiveFrom:     row.EffectiveFrom,
		SetBy:             row.SetBy,
		CreatedAt:         row.CreatedAt,
	}

	if row.EffectiveTo.Valid {
		t.EffectiveTo = row.EffectiveTo.Time
	}

	return t
}

func float64ToString(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}

func stringToFloat64(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
