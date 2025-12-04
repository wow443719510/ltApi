package dto

type ManageItem struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	RealName  string `json:"real_name"`
	Mobile    string `json:"mobile"`
	Email     string `json:"email"`
	DeptID    uint   `json:"dept_id"`
	Status    int    `json:"status"`
	CreatedAt string `json:"created_at"`
}

type ManageItemResp struct {
    ID         uint     `json:"id"`
    Username   string   `json:"username"`
    RealName   string   `json:"realName"`
    Mobile     string   `json:"mobile"`
    Email      string   `json:"email"`
    DeptID     uint     `json:"deptId"`
    Status     int      `json:"status"`
    EmployeeNo string   `json:"employeeNo"`
    CreatedAt  string   `json:"createdAt"`
    RoleNames  []string `json:"roleNames"`
}

type ManageDetailResp struct {
    ID         uint   `json:"id"`
    Username   string `json:"username"`
    RealName   string `json:"realName"`
    Mobile     string `json:"mobile"`
    Email      string `json:"email"`
    DeptID     uint   `json:"deptId"`
    Status     int    `json:"status"`
    EmployeeNo string `json:"employeeNo"`
    RoleId     uint   `json:"roleId"`
}

type ManageListReq struct {
	Keyword string `json:"keyword"`
	DeptID  uint   `json:"dept_id"`
	Status  int    `json:"status"`
	Limit   int    `json:"limit"`
	Offset  int    `json:"offset"`
}

type ManageSaveReq struct {
	ID         uint   `json:"id"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	RealName   string `json:"real_name"`
	Mobile     string `json:"mobile"`
	Email      string `json:"email"`
	Avatar     string `json:"avatar"`
	Gender     int    `json:"gender"`
	IdCard     string `json:"id_card"`
	Status     int    `json:"status"`
	DeptID     uint   `json:"dept_id"`
	EmployeeNo string `json:"employee_no"`
	Remark     string `json:"remark"`
}

type ManageDeleteReq struct {
	IDs []uint `json:"ids"`
}
