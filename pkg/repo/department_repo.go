package repo

import (
    "ltApi/pkg/common/infra"
    "ltApi/pkg/model"
    "gorm.io/gorm"
)

type DepartmentQuery struct {
    Keyword  string
    ParentID uint
    Status   int
    Limit    int
    Offset   int
}

func ListDepartment(q DepartmentQuery) (rows []model.Department, total int64, err error) {
    g := infra.DB()
    if g == nil { return nil, 0, gorm.ErrInvalidDB }
    db := g.Model(&model.Department{})
    if q.Keyword != "" {
        k := "%" + q.Keyword + "%"
        db = db.Where("name LIKE ?", k)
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

func SaveDepartment(m *model.Department) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if m.ID == 0 { return g.Create(m).Error }
    return g.Model(&model.Department{}).Where("id = ?", m.ID).Select("*").Updates(m).Error
}

func DeleteDepartment(ids []uint) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if len(ids) == 0 { return nil }
    return g.Where("id IN ?", ids).Delete(&model.Department{}).Error
}

func AllDepartments() ([]model.Department, error) {
    g := infra.DB()
    if g == nil { return nil, gorm.ErrInvalidDB }
    var rows []model.Department
    if !g.Migrator().HasTable("lt_department") { return []model.Department{}, nil }
    if err := g.Model(&model.Department{}).Order("id ASC").Find(&rows).Error; err != nil { return nil, err }
    return rows, nil
}
