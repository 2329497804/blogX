package models

import (
	_ "embed"

	"github.com/2329497804/blogX-server/models/ctype"
)

// ArticleModel 文章表
type ArticleModel struct {
	Model
	Title        string     `gorm:"size:32" json:"title"`
	Abstract     string     `gorm:"size:256" json:"abstract"`
	Content      string     `json:"content"`
	CategoryID   uint       `json:"categoryID"`                   // 分类的id
	TagList      ctype.List `gorm:"type:longtext" json:"tagList"` // 标签列表
	Cover        string     `gorm:"size:256" json:"cover"`
	UserID       uint       `json:"userID"`
	UserModel    UserModel  `gorm:"foreignKey:UserID" json:"-"`
	LookCount    int        `json:"lookCount"`
	DiggCount    int        `json:"diggCount"`
	CommentCount int        `json:"commentCount"`
	CollectCount int        `json:"collectCount"`
	OpenComment  bool       `json:"openComment"` // 开启评论
	Status       int8       `json:"status"`      // 状态 草稿 审核中  已发布
}

//go:embed mappings/article_mapping.json
var articleMapping string

func (ArticleModel) Mapping() string {
	return articleMapping
}

func (ArticleModel) Index() string {
	return "article_index"
}

func (a ArticleModel) ToSearchDoc() ArticleSearchDoc {
	return ArticleSearchDoc{
		ID:           a.ID,
		CreatedAt:    a.CreatedAt.UTC().Format("2006-01-02 15:04:05"),
		UpdatedAt:    a.UpdatedAt.UTC().Format("2006-01-02 15:04:05"),
		Title:        a.Title,
		Abstract:     a.Abstract,
		Content:      a.Content,
		CategoryID:   a.CategoryID,
		TagList:      a.TagList,
		Cover:        a.Cover,
		UserID:       a.UserID,
		LookCount:    a.LookCount,
		DiggCount:    a.DiggCount,
		CommentCount: a.CommentCount,
		CollectCount: a.CollectCount,
		OpenComment:  a.OpenComment,
		Status:       a.Status,
	}
}

type ArticleSearchDoc struct {
	ID           uint     `json:"id"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
	Title        string   `json:"title"`
	Abstract     string   `json:"abstract"`
	Content      string   `json:"content"`
	CategoryID   uint     `json:"category_id"`
	TagList      []string `json:"tag_list"`
	Cover        string   `json:"cover"`
	UserID       uint     `json:"user_id"`
	LookCount    int      `json:"look_count"`
	DiggCount    int      `json:"digg_count"`
	CommentCount int      `json:"comment_count"`
	CollectCount int      `json:"collect_count"`
	OpenComment  bool     `json:"open_comment"`
	Status       int8     `json:"status"`
}
