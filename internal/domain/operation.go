package domain

import "github.com/shopspring/decimal"

type OperationRecord struct {
	ID            int64             `json:"id"`
	User          User              `json:"user"`
	ParentOR      *OperationRecord  `json:"parentOR"`
	ChildrenORs   []OperationRecord `json:"childrenORs"`
	Symbol        string            `json:"symbol"`
	OperationType int               `json:"operationType"`
	Leverage      int               `json:"leverage"`
	Side          int               `json:"side"`
	Price         decimal.Decimal   `json:"price"`
	Amount        decimal.Decimal   `json:"amount"`
	TotalPrice    decimal.Decimal   `json:"totalPrice"`
	Status        int               `json:"status"`
	TradeTime     int64             `json:"tradeTime"`
}

// OperationRecordStatus 操作记录状态
type OperationRecordStatus int

const (
	OperationRecordStatusTrading   OperationRecordStatus = 1 //交易中
	OperationRecordStatusCompleted OperationRecordStatus = 2 //交易完成
)

func (o OperationRecordStatus) Int() int {
	return int(o)
}

// OperationRecordSide 操作记录买卖方向
type OperationRecordSide int

const (
	OperationRecordSideBuy       OperationRecordSide = 1 //买入
	OperationRecordSideSell      OperationRecordSide = 2 //卖出(清仓)
	OperationRecordSideAdd       OperationRecordSide = 3 //补仓
	OperationRecordSideReduce    OperationRecordSide = 4 //减仓
	OperationRecordSideLiquidate OperationRecordSide = 5 //爆仓
)

func (o OperationRecordSide) Int() int {
	return int(o)
}

func (o OperationRecord) SetStatus() {
	switch o.Side {
	case OperationRecordSideBuy.Int():
		o.Status = OperationRecordStatusTrading.Int()
	case OperationRecordSideSell.Int():
		o.Status = OperationRecordStatusCompleted.Int()
	case OperationRecordSideAdd.Int():
		o.Status = OperationRecordStatusTrading.Int()
	case OperationRecordSideReduce.Int():
		o.Status = OperationRecordStatusTrading.Int()
	case OperationRecordSideLiquidate.Int():
		o.Status = OperationRecordStatusCompleted.Int()
	}
}
