package repo

import (
    "ltApi/pkg/common/infra"
    "ltApi/pkg/model"
    "gorm.io/gorm"
)

type RoleQuery struct {
    Keyword string
    Status  int
    Limit   int
    Offset  int
}

func ListRole(q RoleQuery) (rows []model.Role, total int64, err error) {
    g := infra.DB()
    if g == nil { return nil, 0, gorm.ErrInvalidDB }
    db := g.Model(&model.Role{})
    if q.Keyword != "" {
        k := "%" + q.Keyword + "%"
        db = db.Where("name LIKE ? OR code LIKE ?", k, k)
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

func SaveRole(m *model.Role) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if m.ID == 0 { return g.Create(m).Error }
    return g.Model(&model.Role{}).Where("id = ?", m.ID).Updates(m).Error
}

func DeleteRole(ids []uint) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if len(ids) == 0 { return nil }
    return g.Where("id IN ?", ids).Delete(&model.Role{}).Error
}
