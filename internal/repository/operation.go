package repository

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/dto"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
	"github.com/yexuzz/ekit/slice"
)

type OperationRepository interface {
	CreatOperationRecord(ctx context.Context, or domain.OperationRecord) error
	GetOperationRecordByID(ctx context.Context, id int64) (domain.OperationRecord, error)
	GetOperationList(ctx context.Context, query dto.OperationListQuery) ([]domain.OperationRecord, int64, error)
}

type operationRepository struct {
	orDao dao.OperationRecordDao
	//pnlDao dao.OperationPnlDao
}

func NewOperationRepository(orDao dao.OperationRecordDao) OperationRepository {
	return &operationRepository{
		orDao: orDao,
		//pnlDao: pnlDao,
	}
}

// CreatOperationRecord 创建操作记录
func (r *operationRepository) CreatOperationRecord(ctx context.Context, or domain.OperationRecord) error {
	_, err := r.orDao.InsertOperationRecord(ctx, r.toRecordEntity(or))
	return err
}

// GetOperationList 获取主操作记录列表
func (r *operationRepository) GetOperationList(ctx context.Context, query dto.OperationListQuery) ([]domain.OperationRecord, int64, error) {
	ors, total, err := r.orDao.FindOperationRecords(ctx, query)
	if err != nil {
		return nil, 0, err
	}
	return slice.Map(ors, func(idx int, src model.OperationRecord) domain.OperationRecord {
		return r.toRecordDomain(src)
	}), total, nil
}

// GetOperationRecordByID 获取操作记录
func (r *operationRepository) GetOperationRecordByID(ctx context.Context, id int64) (domain.OperationRecord, error) {
	parentOR, err := r.orDao.FindOperationRecordByID(ctx, id)
	if err != nil {
		return domain.OperationRecord{}, err
	}
	res := r.toRecordDomain(parentOR)

	if parentOR.ParentID == 0 {
		childrenOR, err := r.orDao.FindOperationRecordsByParentID(ctx, id)
		if err != nil {
			return domain.OperationRecord{}, err
		}

		if len(childrenOR) > 0 {
			res.ChildrenORs = append(res.ChildrenORs, slice.Map(childrenOR, func(idx int, childrenOR model.OperationRecord) domain.OperationRecord {
				return r.toRecordDomain(childrenOR)
			})...)
		}
	}
	return res, nil
}

func (r *operationRepository) toRecordEntity(or domain.OperationRecord) model.OperationRecord {
	return model.OperationRecord{
		UserID:        or.User.UserID,
		ParentID:      or.ParentOR.ID,
		Symbol:        or.Symbol,
		OperationType: or.OperationType,
		Leverage:      or.Leverage,
		Side:          or.Side,
		Price:         or.Price,
		Amount:        or.Amount,
		TotalPrice:    or.TotalPrice,
		Status:        or.Status,
		TradeTime:     or.TradeTime,
	}
}

func (r *operationRepository) toRecordDomain(or model.OperationRecord) domain.OperationRecord {
	return domain.OperationRecord{
		User: domain.User{
			UserID: or.UserID,
		},
		ParentOR: &domain.OperationRecord{
			ID: or.ID,
		},
		Symbol:        or.Symbol,
		OperationType: or.OperationType,
		Leverage:      or.Leverage,
		Side:          or.Side,
		Price:         or.Price,
		Amount:        or.Amount,
		TotalPrice:    or.TotalPrice,
		Status:        or.Status,
		TradeTime:     or.TradeTime,
	}
}
