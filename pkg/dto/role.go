package dto

type RoleItem struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	Code          string `json:"code"`
	Status        int    `json:"status"`
	CreatedAt     string `json:"created_at"`
	DataScope     string `json:"dataScope"`
	Remark        string `json:"remark"`
	UpdatedAt     string `json:"updated_at"`
	PermissionIds []uint `json:"permissionIds"`
}

type RoleListReq struct {
	Keyword string `json:"keyword"`
	Status  int    `json:"status"`
	Limit   int    `json:"limit"`
	Offset  int    `json:"offset"`
}

type RoleSaveReq struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
	DataScope string `json:"dataScope"`
}

type RoleDeleteReq struct {
	IDs []uint `json:"ids"`
}
