package domain

import (
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type User struct {
	ID             int64  //主键id
	UserID         string //用户id
	Phone          string //手机号码
	Email          string //邮箱
	Password       string //密码
	Nickname       string //用户昵称
	Avatar         string //用户头像
	Desc           string //用户简介
	Age            int    //年龄
	Gender         int    //性别 0未知 1男 2女
	IsRealNameAuth int    //是否实名 1是 2否
	Status         int    //状态 1正常 2封禁 3注销
	CreateTime     int64  //创建时间
	UpdateTime     int64  //更新时间
}

// Encryption 密码加密
func (u *User) Encryption() error {
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}

// CheckPwd 校验密码
func (u *User) CheckPwd(pwd string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(pwd))
}

// SetDefaultValue 设置用户默认值
func (u *User) SetDefaultValue() {
	u.Nickname = "小白_" + time.Now().Format("2006-01-02 15:04:05")
	u.Avatar = "https://avatar.com"
	u.UserID = uuid.NewString()
}
