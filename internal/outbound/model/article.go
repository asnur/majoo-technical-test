package model

import "encoding/json"

type (
	Articles struct {
		BaseModel
		ID       int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		Title    string `gorm:"column:title;type:varchar(255);not null" json:"title"`
		Content  string `gorm:"column:content;type:text;not null" json:"content"`
		AuthorID int64  `gorm:"column:author_id;not null" json:"author_id"`
		Author   Users  `gorm:"foreignKey:AuthorID" json:"author"`
		Tags     []Tags `gorm:"foreignKey:ArticleID" json:"tags"`
	}

	Tags struct {
		BaseModel
		ID        int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		Name      string `gorm:"column:name;type:varchar(100);not null" json:"name"`
		ArticleID int64  `gorm:"column:article_id;not null" json:"article_id"`
	}
)

func (Articles) TableName() string {
	return "articles"
}

func (a *Articles) MarshalBinary() (data []byte, err error) {
	return json.Marshal(a)
}

func (a *Articles) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, a)
}

func (Tags) TableName() string {
	return "tags"
}
