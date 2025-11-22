package model

import "database/sql"

const (
	UserTableName = "user"
)

// User 用户表
type User struct {
	BaseModel
	UserID         string         `gorm:"column:user_id;type:varchar(64);uniqueIndex:udx_user;not null;comment:用户ID"`
	Phone          sql.NullString `gorm:"column:phone;type:varchar(20);uniqueIndex:udx_phone;comment:手机号码"`
	Email          sql.NullString `gorm:"column:email;type:varchar(32);uniqueIndex:udx_email;comment:邮箱"`
	Password       string         `gorm:"column:password;type:varchar(255);not null;comment:密码"`
	Nickname       string         `gorm:"column:nickname;type:varchar(50);not null;comment:用户昵称"`
	Avatar         string         `gorm:"column:avatar;type:text;not null;comment:用户头像"`
	Desc           string         `gorm:"column:desc;type:text;comment:用户简介"`
	Age            int            `gorm:"column:age;type:int;not null;default:0;comment:年龄"`
	Gender         int            `gorm:"column:gender;type:tinyint;default:0;comment:性别 0未知 1男 2女"`
	IsRealNameAuth int            `gorm:"column:is_real_name_auth;type:tinyint;default:2;comment:是否实名 1是 2否"`
	Status         int            `gorm:"column:status;type:tinyint;default:1;comment:状态 1正常 2封禁 3注销"`
}

func (User) TableName() string {
	return UserTableName
}
