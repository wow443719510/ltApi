package model

type Department struct {
	ID        uint   `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name      string `gorm:"column:name" json:"name"`
	ParentID  uint   `gorm:"column:parent_id" json:"parent_id"`
	Status    int    `gorm:"column:status" json:"status"`
	Code      string `gorm:"column:code" json:"code"`
	Type      string `gorm:"column:type" json:"type"`
	LeaderID  uint   `gorm:"column:leader_id" json:"leader_id"`
	Sort      int    `gorm:"column:sort" json:"sort"`
	CreatedAt Time   `gorm:"column:created_at" json:"created_at"`
	UpdatedAt Time   `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt *Time  `gorm:"column:deleted_at" json:"-"`
}

func (Department) TableName() string { return "lt_department" }
