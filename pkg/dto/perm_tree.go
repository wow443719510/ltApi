package dto

type PermNode struct {
    ID     uint   `json:"id"`
    Code   string `json:"code"`
    Name   string `json:"name"`
    Method string `json:"method"`
    Path   string `json:"path"`
    Checked bool  `json:"checked"`
}

type MenuPermNode struct {
    ID       uint        `json:"id"`
    Name     string      `json:"name"`
    Path     string      `json:"path"`
    ParentID uint        `json:"parent_id"`
    Children []MenuPermNode `json:"children"`
    Perms    []PermNode     `json:"perms"`
}
