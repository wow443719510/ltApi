package model

type ManageRole struct {
	ID        uint `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ManageID  uint `gorm:"column:manage_id" json:"manage_id"`
	RoleID    uint `gorm:"column:role_id" json:"role_id"`
	CreatedAt Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (ManageRole) TableName() string { return "lt_manage_role" }
