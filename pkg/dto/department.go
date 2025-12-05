package dto

type DepartmentItem struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	ParentID   uint   `json:"parent_id"`
	Status     int    `json:"status"`
	Code       string `json:"code"`
	Type       string `json:"type"`
	LeaderName string `json:"leader_name"`
	Sort       int    `json:"sort"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type DepartmentListReq struct {
	Keyword  string `json:"keyword"`
	ParentID uint   `json:"parent_id"`
	Status   int    `json:"status"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

type DepartmentSaveReq struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	ParentID uint   `json:"parent_id"`
	Status   int    `json:"status"`
	Code     string `json:"code"`
	Type     string `json:"type"`
	Sort     int    `json:"sort"`
	LeaderID uint   `json:"leader_id"`
}

type DepartmentDeleteReq struct {
	IDs []uint `json:"ids"`
}
