package vo

import "github.com/yexuzz/coinhub-web/internal/domain"

type UserVo struct {
	UserID         string `json:"userId,omitempty"`         //用户id
	Nickname       string `json:"nickname,omitempty"`       //用户名称
	Phone          string `json:"phone,omitempty"`          //用户手机号码
	Age            int    `json:"age,omitempty"`            //性别
	Gender         int    `json:"gender,omitempty"`         //年龄
	IsRealNameAuth int    `json:"isRealNameAuth,omitempty"` //是否实名
}

func DomainToUserVo(src domain.User) UserVo {
	var u UserVo
	u.UserID = src.UserID
	u.Nickname = src.Nickname
	u.Phone = src.Phone
	u.Age = src.Age
	u.Gender = src.Gender
	u.IsRealNameAuth = src.IsRealNameAuth
	return u
}
