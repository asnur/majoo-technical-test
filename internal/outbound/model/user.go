package model

import "encoding/json"

type (
	Users struct {
		BaseModel
		ID       int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
		Username string `gorm:"column:username;type:varchar(50);unique;not null" json:"username"`
		Email    string `gorm:"column:email;type:varchar(100);unique;not null" json:"email"`
		Password string `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	}
)

func (Users) TableName() string {
	return "users"
}

func (u Users) MarshalBinary() (data []byte, err error) {
	return json.Marshal(u)
}

func (u *Users) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, u)
}
