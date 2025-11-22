package model

const CollectTableName = "collect"

type Collect struct {
	BaseModel
	Biz    string
	BizID  int64
	UserID string
	Status int
}

func (Collect) TableName() string {
	return CollectTableName
}
