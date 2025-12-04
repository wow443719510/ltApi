package dto

type DepartmentItem struct {
    ID       uint   `json:"id"`
    Name     string `json:"name"`
    ParentID uint   `json:"parent_id"`
    Status   int    `json:"status"`
    Remark   string `json:"remark"`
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
    Remark   string `json:"remark"`
}

type DepartmentDeleteReq struct {
    IDs []uint `json:"ids"`
}
