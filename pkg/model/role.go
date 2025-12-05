package model

type Role struct {
	ID        uint   `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name      string `gorm:"column:name" json:"name"`
	Code      string `gorm:"column:code" json:"code"`
	Status    int    `gorm:"column:status" json:"status"`
	Remark    string `gorm:"column:remark" json:"remark"`
	DataScope string `gorm:"column:data_scope" json:"data_scope"`
	CreatedAt Time   `gorm:"column:created_at" json:"created_at"`
	UpdatedAt Time   `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt *Time  `gorm:"column:deleted_at" json:"-"`
}

func (Role) TableName() string { return "lt_role" }
