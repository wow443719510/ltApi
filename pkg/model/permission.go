package model

type Permission struct {
    ID       uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Code     string    `gorm:"column:code" json:"code"`
    Name     string    `gorm:"column:name" json:"name"`
    Type     string    `gorm:"column:type" json:"type"`
    ParentID uint      `gorm:"column:parent_id" json:"parent_id"`
    MenuID   uint      `gorm:"column:menu_id" json:"menu_id"`
    Method   string    `gorm:"column:method" json:"method"`
    Path     string    `gorm:"column:path" json:"path"`
    Status   int       `gorm:"column:status" json:"status"`
    Remark   string    `gorm:"column:remark" json:"remark"`
    CreatedAt Time      `gorm:"column:created_at" json:"created_at"`
    UpdatedAt Time      `gorm:"column:updated_at" json:"updated_at"`
    DeletedAt *Time     `gorm:"column:deleted_at" json:"-"`
}

func (Permission) TableName() string { return "lt_perm" }
