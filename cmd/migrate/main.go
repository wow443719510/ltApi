package main

import (
    "os"
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/db"
)

func main() {
    cfg := config.Load()
    g, err := db.NewMySQL(cfg)
    if err != nil {
        return
    }
    p := os.Getenv("LANTUN_SQL_PATH")
    if p != "" {
        _ = db.ImportSQL(g, p, "lt_")
    }
}
