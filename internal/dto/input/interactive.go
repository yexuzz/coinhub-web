package input

// LikeReq 点赞取消点赞请求参数
type LikeReq struct {
	DoLike bool   `json:"doLike"` //true点赞 false取消攒点
	Biz    string `json:"biz"`
	BizID  int64  `json:"bizId"`
}

// CollectReq 收藏取消收藏请求参数
type CollectReq struct {
	DoCollect bool   `json:"doCollect"`
	Biz       string `json:"biz"`
	BizID     int64  `json:"bizId"`
}
