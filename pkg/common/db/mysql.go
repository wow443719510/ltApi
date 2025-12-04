package db

import (
    "fmt"
    "time"
    "ltApi/pkg/common/config"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

func NewMySQL(cfg *config.Config) (*gorm.DB, error) {
    d := cfg.Database
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
        d.Username, d.Password, d.Host, d.Port, d.Database, d.Charset)
    var gLogger logger.Interface = logger.Default
    if d.LogMode {
        gLogger = logger.Default.LogMode(logger.Info)
    } else {
        gLogger = logger.Default.LogMode(logger.Silent)
    }
    g, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: gLogger})
    if err != nil {
        return nil, err
    }
    sqlDB, err := g.DB()
    if err == nil {
        sqlDB.SetMaxIdleConns(d.MaxIdleConns)
        sqlDB.SetMaxOpenConns(d.MaxOpenConns)
        sqlDB.SetConnMaxLifetime(2 * time.Hour)
    }
    return g, nil
}

