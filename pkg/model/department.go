package model

type Department struct {
    ID       uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Name     string    `gorm:"column:name" json:"name"`
    ParentID uint      `gorm:"column:parent_id" json:"parent_id"`
    Status   int       `gorm:"column:status" json:"status"`
    Remark   string    `gorm:"column:remark" json:"remark"`
    CreatedAt Time      `gorm:"column:created_at" json:"created_at"`
    UpdatedAt Time      `gorm:"column:updated_at" json:"updated_at"`
    DeletedAt *Time     `gorm:"column:deleted_at" json:"-"`
}

func (Department) TableName() string { return "lt_department" }
