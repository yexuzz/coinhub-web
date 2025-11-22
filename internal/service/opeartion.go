package service

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/dto"
	"github.com/yexuzz/coinhub-web/internal/repository"
)

type OperationService interface {
	CreateOperationRecord(ctx context.Context, or domain.OperationRecord) error
	GetOperationRecordList(ctx context.Context, query dto.OperationListQuery) ([]domain.OperationRecord, int64, error)
	GetOperationDetail(ctx context.Context, id int64) (domain.OperationRecord, error)
}
type operationService struct {
	opRepo repository.OperationRepository
}

func NewOperationService(opRepo repository.OperationRepository) OperationService {
	return &operationService{
		opRepo: opRepo,
	}
}

// CreateOperationRecord 创建操作记录
func (s *operationService) CreateOperationRecord(ctx context.Context, or domain.OperationRecord) error {
	or.SetStatus()
	return s.opRepo.CreatOperationRecord(ctx, or)
}

// GetOperationRecordList 获取操作记录列表
func (s *operationService) GetOperationRecordList(ctx context.Context, query dto.OperationListQuery) ([]domain.OperationRecord, int64, error) {
	return s.opRepo.GetOperationList(ctx, query)
}

// GetOperationDetail 获取操作记录详情
func (s *operationService) GetOperationDetail(ctx context.Context, id int64) (domain.OperationRecord, error) {
	or, err := s.opRepo.GetOperationRecordByID(ctx, id)
	if err != nil {
		return domain.OperationRecord{}, err
	}
	return or, nil
}
