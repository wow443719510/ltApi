package dto

type SystemMenuListReq struct {
	Page
	Keyword  string `json:"keyword"`
	ParentID uint   `json:"parentId"`
	Status   int    `json:"status"`
}

type SystemDepartmentListReq struct {
	Page
	Keyword  string `json:"keyword"`
	ParentID uint   `json:"parentId"`
	Status   int    `json:"status"`
}

type SystemRoleListReq struct {
	Page
	Keyword string `json:"keyword"`
	Status  int    `json:"status"`
}

type SystemPermListReq struct {
	Page
	Keyword string `json:"keyword"`
	MenuID  uint   `json:"menuId"`
	Type    string `json:"type"`
	Status  int    `json:"status"`
}
