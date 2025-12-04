package model

type Menu struct {
    ID        uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Name      string    `gorm:"column:name" json:"name"`
    Path      string    `gorm:"column:path" json:"path"`
    Component string    `gorm:"column:component" json:"component"`
    Icon      string    `gorm:"column:icon" json:"icon"`
    ParentID  uint      `gorm:"column:parent_id" json:"parent_id"`
    OrderNo   int       `gorm:"column:order_no" json:"order_no"`
    Status    int       `gorm:"column:status" json:"status"`
    Hidden    bool      `gorm:"column:hidden" json:"hidden"`
    Remark    string    `gorm:"column:remark" json:"remark"`
    CreatedAt Time      `gorm:"column:created_at" json:"created_at"`
    UpdatedAt Time      `gorm:"column:updated_at" json:"updated_at"`
    DeletedAt *Time     `gorm:"column:deleted_at" json:"-"`
}

func (Menu) TableName() string { return "lt_menu" }
