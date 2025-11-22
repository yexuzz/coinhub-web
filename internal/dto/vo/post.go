package vo

type PostVo struct {
	ID      int64  `json:"id"`
	Author  UserVo `json:"author"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Intr    IntrVo `json:"intr"`
}

type IntrVo struct {
	LikeCount    int64 `json:"likeCount"`
	ReadCount    int64 `json:"readCount"`
	CollectCount int64 `json:"collectCount"`
	Liked        bool  `json:"liked"`
	Collected    bool  `json:"collected"`
}

type AuthorPostListResponse struct {
	List []PostVo `json:"list"`
	PaginationResponse
}
