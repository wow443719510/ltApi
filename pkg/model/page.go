package model

type PageRes struct {
	Data  interface{} `json:"list"`
	Total int64       `json:"total"`
}
