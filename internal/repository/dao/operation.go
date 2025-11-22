package dao

import (
	"context"
	"fmt"
	"github.com/yexuzz/coinhub-web/internal/domain"
	"github.com/yexuzz/coinhub-web/internal/dto"
	"github.com/yexuzz/coinhub-web/internal/model"
	"gorm.io/gorm"
	"time"
)

type OperationRecordDao interface {
	InsertOperationRecord(ctx context.Context, or model.OperationRecord) (model.OperationRecord, error)
	FindOperationRecordByID(ctx context.Context, id int64) (model.OperationRecord, error)
	FindOperationRecordsByParentID(ctx context.Context, parentID int64) ([]model.OperationRecord, error)
	FindOperationRecords(ctx context.Context, query dto.OperationListQuery) ([]model.OperationRecord, int64, error)
}

type OperationPnlDao interface {
	InsertOperationPnl(ctx context.Context, op model.OperationPnl) (model.OperationPnl, error)
	FindOperationPnlByOperationRecordID(ctx context.Context, operationRecordID int64) (model.OperationPnl, error)
}

type operationRecordDao struct {
	db *gorm.DB
}

func NewOperationRecordDao(db *gorm.DB) OperationRecordDao {
	return &operationRecordDao{
		db: db,
	}
}

func (d *operationRecordDao) InsertOperationRecord(ctx context.Context, or model.OperationRecord) (model.OperationRecord, error) {
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UnixMilli()
		or.CreateTime = now
		or.UpdateTime = now
		err := tx.Create(&or).Error
		if err == nil && or.Status == domain.OperationRecordStatusCompleted.Int() && or.ParentID != 0 {
			return d.updateOperationRecordStatusByPIDTX(tx, or.ParentID)
		}
		return err
	})
	return or, err
}

func (d *operationRecordDao) updateOperationRecordStatusByPIDTX(tx *gorm.DB, parentID int64) error {
	return tx.Where("id = ? or parent_id = ?", parentID, parentID).Update("status", domain.OperationRecordStatusCompleted).Error
}

func (d *operationRecordDao) FindOperationRecords(ctx context.Context, query dto.OperationListQuery) ([]model.OperationRecord, int64, error) {
	var (
		res   []model.OperationRecord
		total int64
	)

	db := d.db.WithContext(ctx).Model(model.OperationRecord{}).Where("user_id = ?", query.UserID)
	// 定义映射表: key 是数据库字段，value 是查询值
	conditions := map[string]interface{}{
		"operation_type =": query.OperationType,
		"status =":         query.Status,
		"trade_time >":     query.StartTime,
		"trade_time <":     query.EndTime,
	}

	// 动态判断值是否为零值
	for col, val := range conditions {
		if !isZero(val) {
			db = db.Where(fmt.Sprintf("%s ?", col), val)
			fmt.Println("1")
		}
	}

	err := db.Order("create_time asc").Offset((query.Page - 1) * query.Size).Count(&total).Limit(query.Size).Find(&res).Error
	return res, total, err
}

// 判断是否为零值（支持 string, int, float64, bool 等）
func isZero(val interface{}) bool {
	switch v := val.(type) {
	case int, int64, float64:
		return fmt.Sprintf("%v", v) == "0"
	case string:
		return v == ""
	case bool:
		return !v
	default:
		return v == nil
	}
}

func (d *operationRecordDao) FindOperationRecordByID(ctx context.Context, id int64) (model.OperationRecord, error) {
	var res model.OperationRecord
	err := d.db.WithContext(ctx).Where("id = ?", id).First(&res).Error
	return res, err
}

func (d *operationRecordDao) FindOperationRecordsByParentID(ctx context.Context, parentID int64) ([]model.OperationRecord, error) {
	var res []model.OperationRecord
	err := d.db.WithContext(ctx).Where("parent_id = ?", parentID).Find(&res).Error
	return res, err
}

type operationPnlDao struct {
	db *gorm.DB
}

func NewOperationPnlDao(db *gorm.DB) OperationPnlDao {
	return &operationPnlDao{
		db: db,
	}
}

func (d *operationPnlDao) InsertOperationPnl(ctx context.Context, op model.OperationPnl) (model.OperationPnl, error) {
	err := d.db.WithContext(ctx).Create(&op).Error
	return op, err
}

func (d *operationPnlDao) FindOperationPnlByOperationRecordID(ctx context.Context, operationRecordID int64) (model.OperationPnl, error) {
	var res model.OperationPnl
	err := d.db.WithContext(ctx).Where("operation_record_id = ?", operationRecordID).First(&res).Error
	return res, err
}
