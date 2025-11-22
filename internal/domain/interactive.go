package domain

type Interactive struct {
	ID           int64  `json:"id"`
	Biz          string `json:"biz"`
	BizID        int64  `json:"bizId"`
	ReadCount    int64  `json:"readCount"`    //阅读数
	LikeCount    int64  `json:"likeCount"`    //点赞数
	CollectCount int64  `json:"collectCount"` //收藏数
	Liked        bool   `json:"liked"`
	Collected    bool   `json:"collected"`
	CreateTime   int64  `json:"createTime"`
	UpdateTime   int64  `json:"updateTime"`
}

type Like struct {
	ID         int64      `json:"id"`
	UserID     string     `json:"userId"` //用户id
	Biz        string     `json:"biz"`    //业务标识
	BizID      int64      `json:"bizId"`  //业务id
	Status     LikeStatus `json:"status"`
	CreateTime int64      `json:"createTime"`
	UpdateTime int64      `json:"updateTime"`
}

type Collect struct {
	ID         int64         `json:"id"`
	UserID     string        `json:"userId"` //用户id
	Biz        string        `json:"biz"`    //业务标识
	BizID      int64         `json:"bizId"`  //业务id
	Status     CollectStatus `json:"status"`
	CreateTime int64         `json:"createTime"`
	UpdateTime int64         `json:"updateTime"`
}

type LikeStatus int

const (
	LikeStatusLiked   LikeStatus = 1 //已点赞
	LikeStatusUnLiked LikeStatus = 2 //未点赞
)

func (l LikeStatus) Int() int {
	return int(l)
}

type CollectStatus int

const (
	CollectStatusCollected   CollectStatus = 1 //已收藏
	CollectStatusUnCollected CollectStatus = 2 //未收藏
)

func (c CollectStatus) Int() int {
	return int(c)
}
