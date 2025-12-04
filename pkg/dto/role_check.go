package dto

type RoleCheckItem struct {
    ID      uint   `json:"id"`
    Name    string `json:"name"`
    Code    string `json:"code"`
    Checked bool   `json:"checked"`
}

