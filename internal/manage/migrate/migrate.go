package migrate

import (
    "ltApi/pkg/common/infra"
    "ltApi/pkg/model"
    "gorm.io/gorm"
)

func AutoMigrateAll() error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    return g.AutoMigrate(
        &model.Manage{},
        &model.Role{},
        &model.Permission{},
        &model.RolePerm{},
        &model.Menu{},
        &model.Department{},
        &model.ManageRole{},
    )
}

