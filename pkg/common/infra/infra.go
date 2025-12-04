package infra

import (
    "github.com/redis/go-redis/v9"
    "gorm.io/gorm"
)

var gdb *gorm.DB
var rds *redis.Client

func SetDB(d *gorm.DB) { gdb = d }
func DB() *gorm.DB { return gdb }
func SetRedis(c *redis.Client) { rds = c }
func Redis() *redis.Client { return rds }

