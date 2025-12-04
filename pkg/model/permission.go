package model

type Permission struct {
	ID        uint   `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Code      string `gorm:"column:code" json:"code"`
	Name      string `gorm:"column:name" json:"name"`
	Type      string `gorm:"column:type" json:"type"`
	ParentID  uint   `gorm:"column:parent_id" json:"parent_id"`
	Path      string `gorm:"column:path" json:"path"`
	ApiPath   string `gorm:"column:api_path" json:"api_path"`
	ApiMethod string `gorm:"column:api_method" json:"api_method"`
	Component string `gorm:"column:component" json:"component"`
	Icon      string `gorm:"column:icon" json:"icon"`
	Sort      int    `gorm:"column:sort" json:"sort"`
	Status    int    `gorm:"column:status" json:"status"`
	Remark    string `gorm:"column:remark" json:"remark"`
	CreatedAt Time   `gorm:"column:created_at" json:"created_at"`
	UpdatedAt Time   `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt *Time  `gorm:"column:deleted_at" json:"-"`
}

func (Permission) TableName() string { return "lt_permission" }
