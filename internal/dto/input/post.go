package input

type Post struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Pinned    bool   `json:"pinned"`    //是否置顶
	IsPrivate bool   `json:"isPrivate"` //是否仅自己可见
}

type EditPostReq struct {
	Post
}

type PublishPostReq struct {
	Post
}

type AuthorPostListReq struct {
	AuthorID string `json:"authorId"`
	Status   string `json:"status"`
	Pagination
}

type PostDetailReq struct {
	ID int64 `json:"id"`
}
