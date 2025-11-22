package domain

import "unicode/utf8"

type Post struct {
	ID          int64       `json:"id"`          //帖子ID
	Author      User        `json:"author"`      //作者
	Interactive Interactive `json:"interactive"` //互动信息
	Title       string      `json:"title"`       //标题
	Content     string      `json:"content"`     //内容
	Media       []string    `json:"media"`       //资源(图片或视频)
	CategoryID  int         `json:"categoryId"`  //分类ID
	Type        int         `json:"type"`        //文章类型
	IsPrivate   bool        `json:"is_private"`  //是否仅自己可见
	Status      PostStatus  `json:"status"`      //状态
	CreateTime  int64       `json:"createTime"`  //创建时间
	UpdateTime  int64       `json:"updateTime"`  //修改时间
	//Pinned      bool        `json:"pinned"`     //是否置顶
}

// PostStatus 帖子状态
type PostStatus string

const (
	PostStatusUnPublished    PostStatus = "UnPublish"      //未发布
	PostStatusPendingReview  PostStatus = "PendingReview"  //待审核
	PostStatusReviewRejected PostStatus = "ReviewRejected" //审核不通过
	PostStatusPublished      PostStatus = "Published"      //已发布
	PostStatusBanned         PostStatus = "Banned"         //封禁
	PostStatusDeleted        PostStatus = "Deleted"        //删除
)

func (p PostStatus) String() string {
	return string(p)
}

func (p Post) Abstract() string {
	const limit = 1024
	if len(p.Content) <= limit {
		return p.Content
	}
	// 找到能截取的最大合法位置
	i := limit
	for i > 0 && !utf8.ValidString(p.Content[:i]) {
		i--
	}
	return p.Content[:i]
}
