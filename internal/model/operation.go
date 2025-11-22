package model

import "github.com/shopspring/decimal"

// OperationRecord 操作记录表
type OperationRecord struct {
	BaseModel
	UserID        string          //用户id
	ParentID      int64           //父级ID
	Symbol        string          //交易的币种
	OperationType int             //操作类型 1现货 2合约
	Leverage      int             //合约倍数
	Side          int             //买卖方向 1买入 2卖出(全量) 3补仓 4减仓 5爆仓
	Price         decimal.Decimal //单价
	Amount        decimal.Decimal //数量
	TotalPrice    decimal.Decimal //总价
	Status        int             //状态 1交易中 2交易完成
	TradeTime     int64           //交易时间
}

func (or OperationRecord) TableName() string {
	return "operation_record"
}

// OperationPnl 操作盈亏表
type OperationPnl struct {
	ID                int64           //主键id
	UserID            int64           //用户id
	OperationRecordID int64           //操作记录id(记录表里一次操作的主记录)
	TotalBuyAmount    decimal.Decimal //总计买入价格
	TotalSellAmount   decimal.Decimal //总计卖出价格
	Qty               decimal.Decimal //最多持有数量
	AvgEntryPrice     decimal.Decimal //平均买入价格
	AvgExitPrice      decimal.Decimal //平均卖出价格
	Pnl               decimal.Decimal //盈亏价格
	PnlPercent        decimal.Decimal //盈亏百分比
	StartTime         int64           //此次操作开始时间
	EedTime           int64           //此次操作结束时间
}
