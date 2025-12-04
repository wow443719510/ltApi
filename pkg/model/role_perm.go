package model

type RolePerm struct {
    ID      uint  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    RoleID  uint  `gorm:"column:role_id" json:"role_id"`
    PermID  uint  `gorm:"column:perm_id" json:"perm_id"`
    CreatedAt Time `gorm:"column:created_at" json:"created_at"`
    UpdatedAt Time `gorm:"column:updated_at" json:"updated_at"`
}

func (RolePerm) TableName() string { return "lt_role_perm" }

