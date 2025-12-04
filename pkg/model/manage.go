package model

type Manage struct {
    ID         uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
    Username   string    `gorm:"column:username" json:"username"`
    Password   string    `gorm:"column:password" json:"-"`
    RealName   string    `gorm:"column:real_name" json:"real_name"`
    Mobile     string    `gorm:"column:mobile" json:"mobile"`
    Email      string    `gorm:"column:email" json:"email"`
    Avatar     string    `gorm:"column:avatar" json:"avatar"`
    Gender     int       `gorm:"column:gender" json:"gender"`
    IdCard     string    `gorm:"column:id_card" json:"id_card"`
    Status     int       `gorm:"column:status" json:"status"`
    DeptID     uint      `gorm:"column:dept_id" json:"dept_id"`
    EmployeeNo string    `gorm:"column:employee_no" json:"employee_no"`
    Remark     string    `gorm:"column:remark" json:"remark"`
    CreatedAt  Time      `gorm:"column:created_at" json:"created_at"`
    UpdatedAt  Time      `gorm:"column:updated_at" json:"updated_at"`
    DeletedAt  *Time     `gorm:"column:deleted_at" json:"-"`
}

func (Manage) TableName() string { return "lt_manage" }
