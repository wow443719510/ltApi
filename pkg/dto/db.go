package dto

type DBTables struct {
    Tables []string `json:"tables"`
}

type DBRowsReq struct {
    Table  string `json:"table"`
    Limit  int    `json:"limit"`
    Offset int    `json:"offset"`
}

