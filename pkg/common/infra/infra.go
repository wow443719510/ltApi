package infra

import (
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
    "gorm.io/gorm"
)

var gdb *gorm.DB
var rds *redis.Client
var lg  *zap.Logger

func SetDB(d *gorm.DB) { gdb = d }
func DB() *gorm.DB { return gdb }
func SetRedis(c *redis.Client) { rds = c }
func Redis() *redis.Client { return rds }
func SetLogger(l *zap.Logger) { lg = l }
func Logger() *zap.Logger { return lg }
