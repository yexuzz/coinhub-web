package model

const TableNameLike = "like"

type Like struct {
	BaseModel
	UserID string `gorm:"column:biz;uniqueIndex:udx_uid_biz_bid;"` //用户id
	Biz    string `gorm:"column:biz;uniqueIndex:udx_uid_biz_bid;"` //业务标识
	BizID  int64  `gorm:"column:biz;uniqueIndex:udx_uid_biz_bid;"` //业务id
	Status int
}

func (Like) TableName() string {
	return TableNameLike
}
