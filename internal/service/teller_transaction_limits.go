package service

import (
	"context"
	"strconv"

	v1 "teller_transaction_limits/api/teller_transaction_limits/v1"

	"teller_transaction_limits/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TellerTransactionLimitService is a teller transaction limit service.
type TellerTransactionLimitService struct {
	v1.UnimplementedTellerTransactionLimitServiceServer

	uc  *biz.TellerTransactionLimitsUsecase
	log *log.Helper
}

// NewTellerTransactionLimitService new a teller transaction limit service.
func NewTellerTransactionLimitService(uc *biz.TellerTransactionLimitsUsecase, logger log.Logger) *TellerTransactionLimitService {
	return &TellerTransactionLimitService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

// CreateTellerTransactionLimit creates a new teller transaction limit.
func (s *TellerTransactionLimitService) CreateTellerTransactionLimit(ctx context.Context, req *v1.CreateTellerTransactionLimitRequest) (*v1.CreateTellerTransactionLimitResponse, error) {
	t := &biz.TellerTransactionLimit{
		TellerID:          req.TellerId,
		TransactionTypeID: req.TransactionTypeId,
		SingleTxnLimit:    stringToFloat64(req.SingleTxnLimit),
		DailyLimit:        stringToFloat64(req.DailyLimit),
		EffectiveFrom:     req.EffectiveFrom.AsTime(),
		EffectiveTo:       req.EffectiveTo.AsTime(),
		SetBy:             req.SetBy,
	}

	created, err := s.uc.CreateTellerTransactionLimits(ctx, t)
	if err != nil {
		return nil, err
	}

	return &v1.CreateTellerTransactionLimitResponse{
		Limit: toProtoTellerTransactionLimit(created),
	}, nil
}

// GetTellerTransactionLimitByID gets a teller transaction limit by ID.
func (s *TellerTransactionLimitService) GetTellerTransactionLimitByID(ctx context.Context, req *v1.GetTellerTransactionLimitByIDRequest) (*v1.GetTellerTransactionLimitByIDResponse, error) {
	t, err := s.uc.GetTellerTransactionLimits(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.GetTellerTransactionLimitByIDResponse{
		Limit: toProtoTellerTransactionLimit(t),
	}, nil
}

// GetActiveLimit gets the active limit for a teller and transaction type.
func (s *TellerTransactionLimitService) GetActiveLimit(ctx context.Context, req *v1.GetActiveLimitRequest) (*v1.GetActiveLimitResponse, error) {
	t, err := s.uc.GetActiveLimit(ctx, req.TellerId, req.TransactionTypeId)
	if err != nil {
		return nil, err
	}

	return &v1.GetActiveLimitResponse{
		Limit: toProtoTellerTransactionLimit(t),
	}, nil
}

// ListTellerTransactionLimits lists all teller transaction limits.
func (s *TellerTransactionLimitService) ListTellerTransactionLimits(ctx context.Context, req *emptypb.Empty) (*v1.ListTellerTransactionLimitsResponse, error) {
	limits, err := s.uc.ListTellerTransactionLimits(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*v1.TellerTransactionLimit, len(limits))
	for i, t := range limits {
		result[i] = toProtoTellerTransactionLimit(t)
	}

	return &v1.ListTellerTransactionLimitsResponse{
		Limits: result,
	}, nil
}

// UpdateTellerTransactionLimit updates an existing teller transaction limit.
func (s *TellerTransactionLimitService) UpdateTellerTransactionLimit(ctx context.Context, req *v1.UpdateTellerTransactionLimitRequest) (*v1.UpdateTellerTransactionLimitResponse, error) {
	t := &biz.TellerTransactionLimit{
		ID:             req.Id,
		SingleTxnLimit: stringToFloat64(req.SingleTxnLimit),
		DailyLimit:     stringToFloat64(req.DailyLimit),
		EffectiveTo:    req.EffectiveTo.AsTime(),
	}

	updated, err := s.uc.UpdateTellerTransactionLimits(ctx, t)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateTellerTransactionLimitResponse{
		Limit: toProtoTellerTransactionLimit(updated),
	}, nil
}

// DeleteTellerTransactionLimit deletes a teller transaction limit.
func (s *TellerTransactionLimitService) DeleteTellerTransactionLimit(ctx context.Context, req *v1.DeleteTellerTransactionLimitRequest) (*emptypb.Empty, error) {
	err := s.uc.DeleteTellerTransactionLimit(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// toProtoTellerTransactionLimit converts biz.TellerTransactionLimit to proto TellerTransactionLimit
func toProtoTellerTransactionLimit(t *biz.TellerTransactionLimit) *v1.TellerTransactionLimit {
	res := &v1.TellerTransactionLimit{
		Id:                t.ID,
		TellerId:          t.TellerID,
		TransactionTypeId: t.TransactionTypeID,
		SingleTxnLimit:    float64ToString(t.SingleTxnLimit),
		DailyLimit:        float64ToString(t.DailyLimit),
		EffectiveFrom:     timestamppb.New(t.EffectiveFrom),
		SetBy:             t.SetBy,
		CreatedAt:         timestamppb.New(t.CreatedAt),
	}
	if !t.EffectiveTo.IsZero() {
		res.EffectiveTo = timestamppb.New(t.EffectiveTo)
	}
	return res
}

// float64ToString converts float64 to string with 2 decimal places
func float64ToString(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}

// stringToFloat64 converts string to float64
func stringToFloat64(s string) float64 {
	val, _ := strconv.ParseFloat(s, 64)
	return val
}
