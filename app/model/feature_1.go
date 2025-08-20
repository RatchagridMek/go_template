package model

import "time"

type DoSomethingRequest struct {
	UserId string `json:"userId" binding:"required,min=2,max=255"`
}

type UserModel struct {
	UserId    string    `json:"userId"`
	Name      string    `json:"Name"`
	Age       int       `json:"Age"`
	Email     string    `json:"Email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UserDataModel struct {
	Id        string    `json:"id" gorm:"column:id;primaryKey"`
	UserId    string    `json:"user_id" gorm:"column:user_id"`
	Name      string    `json:"name" gorm:"column:name"`
	Age       int       `json:"age" gorm:"column:age"`
	Email     string    `json:"email" gorm:"column:email"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func (UserDataModel) TableName() string {
	return "lcl_tbl_user"
}
