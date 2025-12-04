package dto

type MenuItem struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	ParentID uint   `json:"parent_id"`
	OrderNo  int    `json:"order_no"`
	Status   int    `json:"status"`
	Hidden   bool   `json:"hidden"`
}

type MenuListReq struct {
	Keyword  string `json:"keyword"`
	ParentID uint   `json:"parent_id"`
	Status   int    `json:"status"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

type MenuSaveReq struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Component string `json:"component"`
	Icon      string `json:"icon"`
	ParentID  uint   `json:"parent_id"`
	OrderNo   int    `json:"order_no"`
	Status    int    `json:"status"`
	Hidden    bool   `json:"hidden"`
	Remark    string `json:"remark"`
}

type MenuDeleteReq struct {
	IDs []uint `json:"ids"`
}
