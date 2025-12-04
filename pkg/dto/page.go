package dto

type Page struct {
    Page     int `json:"page"`
    PageSize int `json:"pageSize"`
}

func (p *Page) Normalize() {
    if p.Page <= 0 { p.Page = 1 }
    if p.PageSize <= 0 || p.PageSize > 200 { p.PageSize = 20 }
}

func (p Page) LimitOffset() (int, int) {
    return p.PageSize, (p.Page - 1) * p.PageSize
}

