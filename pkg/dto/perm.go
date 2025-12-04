package dto

type PermItem struct {
    ID       uint   `json:"id"`
    Code     string `json:"code"`
    Name     string `json:"name"`
    Type     string `json:"type"`
    ParentID uint   `json:"parent_id"`
    MenuID   uint   `json:"menu_id"`
    Method   string `json:"method"`
    Path     string `json:"path"`
    Status   int    `json:"status"`
    Remark   string `json:"remark"`
    CreatedAt string `json:"created_at"`
}

type PermListReq struct {
    Keyword  string `json:"keyword"`
    MenuID   uint   `json:"menu_id"`
    Type     string `json:"type"`
    Status   int    `json:"status"`
    Limit    int    `json:"limit"`
    Offset   int    `json:"offset"`
}

type PermSaveReq struct {
    ID       uint   `json:"id"`
    Code     string `json:"code"`
    Name     string `json:"name"`
    Type     string `json:"type"`
    ParentID uint   `json:"parent_id"`
    MenuID   uint   `json:"menu_id"`
    Method   string `json:"method"`
    Path     string `json:"path"`
    Status   int    `json:"status"`
    Remark   string `json:"remark"`
}

type PermDeleteReq struct {
    IDs []uint `json:"ids"`
}

