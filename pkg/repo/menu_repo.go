package repo

import (
    "ltApi/pkg/common/infra"
    "ltApi/pkg/model"
    "gorm.io/gorm"
)

type MenuQuery struct {
    Keyword  string
    ParentID uint
    Status   int
    Limit    int
    Offset   int
}

func ListMenu(q MenuQuery) (rows []model.Menu, total int64, err error) {
    g := infra.DB()
    if g == nil { return nil, 0, gorm.ErrInvalidDB }
    if !g.Migrator().HasTable("lt_menu") { return []model.Menu{}, 0, nil }
    db := g.Model(&model.Menu{})
    if q.Keyword != "" {
        k := "%" + q.Keyword + "%"
        db = db.Where("name LIKE ? OR path LIKE ?", k, k)
    }
    if q.ParentID > 0 {
        db = db.Where("parent_id = ?", q.ParentID)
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

func SaveMenu(m *model.Menu) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if m.ID == 0 { return g.Create(m).Error }
    return g.Model(&model.Menu{}).Where("id = ?", m.ID).Updates(m).Error
}

func DeleteMenu(ids []uint) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if len(ids) == 0 { return nil }
    return g.Where("id IN ?", ids).Delete(&model.Menu{}).Error
}
