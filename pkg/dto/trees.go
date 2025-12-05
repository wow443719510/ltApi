package dto

type DepartmentNode struct {
	ID         uint             `json:"id"`
	Name       string           `json:"name"`
	ParentID   uint             `json:"parent_id"`
	Status     int              `json:"status"`
	Code       string           `json:"code"`
	Type       string           `json:"type"`
	LeaderID   uint             `json:"leaderId"`
	LeaderName string           `json:"leaderName"`
	Sort       int              `json:"sort"`
	Children   []DepartmentNode `json:"children"`
}

type MenuNode struct {
	ID       uint       `json:"id"`
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	ParentID uint       `json:"parent_id"`
	OrderNo  int        `json:"order_no"`
	Status   int        `json:"status"`
	Hidden   bool       `json:"hidden"`
	Children []MenuNode `json:"children"`
}
