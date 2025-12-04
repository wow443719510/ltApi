package repo

import (
    "ltApi/pkg/common/infra"
    "ltApi/pkg/model"
    "gorm.io/gorm"
)

type PermQuery struct {
    Keyword  string
    MenuID   uint
    Type     string
    Status   int
    Limit    int
    Offset   int
}

func ListPerm(q PermQuery) (rows []model.Permission, total int64, err error) {
    g := infra.DB()
    if g == nil { return nil, 0, gorm.ErrInvalidDB }
    db := g.Model(&model.Permission{})
    if q.Keyword != "" {
        k := "%" + q.Keyword + "%"
        db = db.Where("name LIKE ? OR code LIKE ?", k, k)
    }
    if q.MenuID > 0 {
        db = db.Where("menu_id = ?", q.MenuID)
    }
    if q.Type != "" {
        db = db.Where("type = ?", q.Type)
    }
    if q.Status != 0 {
        db = db.Where("status = ?", q.Status)
    }
    _ = db.Count(&total).Error
    if q.Limit <= 0 || q.Limit > 200 { q.Limit = 20 }
    if q.Offset < 0 { q.Offset = 0 }
    err = db.Order("id DESC").Limit(q.Limit).Offset(q.Offset).Find(&rows).Error
    return rows, total, err
}

func SavePerm(m *model.Permission) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if m.ID == 0 { return g.Create(m).Error }
    return g.Model(&model.Permission{}).Where("id = ?", m.ID).Updates(m).Error
}

func DeletePerm(ids []uint) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if len(ids) == 0 { return nil }
    return g.Where("id IN ?", ids).Delete(&model.Permission{}).Error
}

func RolesHavePerm(roleCodes []string, path, method string) (bool, error) {
    g := infra.DB()
    if g == nil { return false, gorm.ErrInvalidDB }
    var roleIDs []uint
    if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil { return false, err }
    if len(roleIDs) == 0 { return false, nil }
    var count int64
    err := g.Model(&model.RolePerm{}).
        Joins("JOIN lt_perm p ON p.id = lt_role_perm.perm_id").
        Where("lt_role_perm.role_id IN ? AND p.path = ? AND p.method = ? AND p.status = 1", roleIDs, path, method).
        Count(&count).Error
    return count > 0, err
}
