package model

const PostTableName = "post"

type Post struct {
	ID         int64    `gorm:"column:id;primaryKey;autoIncrement;comment:帖子ID"`
	AuthorID   string   `gorm:"column:author_id;type:varchar(64);index:idx_author_status_pinned_private;not null;comment:作者ID"`
	Title      string   `gorm:"column:title;type:varchar(255);not null;comment:标题"`
	Content    string   `gorm:"column:content;type:text;comment:内容"`
	Media      []string `gorm:"column:media;type:json;comment:资源(图片或视频)"`
	CategoryID int      `gorm:"column:category_id;type:int;not null;comment:分类ID"`
	//Tags       string         `gorm:"column:tags;type:varchar(255);comment:标签"`
	Type       int    `gorm:"column:type;type:tinyint;not null;default:1;comment:文章类型"`
	Pinned     bool   `gorm:"column:pinned;type:tinyint;index:idx_author_status_pinned_private;not null;default:0;comment:是否置顶"`
	IsPrivate  bool   `gorm:"column:is_private;type:tinyint;index:idx_author_status_pinned_private;not null;default:0;comment:是否仅自己可见"`
	Status     string `gorm:"column:status;type:varchar(32);index:idx_author_status_pinned_private;not null;default:1;comment:状态 1未发布 2待审核 3审核不通过 4已发布 5封禁 6删除"`
	CreateTime int64  `gorm:"column:create_time;index:index_create;type:bigint;not null;comment:创建时间(时间戳)"`
	UpdateTime int64  `gorm:"column:update_time;type:bigint;not null;comment:修改时间(时间戳)"`
}

func (Post) TableName() string {
	return PostTableName
}

//func (p *Post) BeforeCreate(tx *gorm.DB) error {
//	startTime := time.Now()
//	tx.Set("start_time", startTime)
//	return nil
//}
//
//func (p *Post) AfterCreate(tx *gorm.DB) error {
//	val, _ := tx.Get("start_time")
//	startTime, ok := val.(time.Time)
//	if !ok {
//		return nil
//	}
//	duration := time.Since(startTime)
//	return nil
//}
