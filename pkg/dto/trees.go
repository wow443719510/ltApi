package dto

type DepartmentNode struct {
    ID       uint             `json:"id"`
    Name     string           `json:"name"`
    ParentID uint             `json:"parent_id"`
    Status   int              `json:"status"`
    Children []DepartmentNode `json:"children"`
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

