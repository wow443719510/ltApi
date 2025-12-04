package repo

import (
    "ltApi/pkg/common/infra"
    "ltApi/pkg/model"
    "gorm.io/gorm"
)

type ManageQuery struct {
    Keyword string
    DeptID  uint
    Status  int
    Limit   int
    Offset  int
}

func withDB() *gorm.DB { return infra.DB() }

func ListManage(q ManageQuery) (rows []model.Manage, total int64, err error) {
    g := withDB()
    if g == nil { return nil, 0, gorm.ErrInvalidDB }
    db := g.Model(&model.Manage{})
    if q.Keyword != "" {
        k := "%" + q.Keyword + "%"
        db = db.Where("username LIKE ? OR real_name LIKE ? OR mobile LIKE ?", k, k, k)
    }
    if q.DeptID > 0 {
        db = db.Where("dept_id = ?", q.DeptID)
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

func SaveManage(m *model.Manage) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if m.ID == 0 { return g.Create(m).Error }
    return g.Model(&model.Manage{}).Where("id = ?", m.ID).Updates(m).Error
}

func DeleteManage(ids []uint) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if len(ids) == 0 { return nil }
    return g.Where("id IN ?", ids).Delete(&model.Manage{}).Error
}

func GetManageByUsername(username string) (*model.Manage, error) {
    g := infra.DB()
    if g == nil { return nil, gorm.ErrInvalidDB }
    var m model.Manage
    err := g.Where("username = ?", username).First(&m).Error
    if err != nil { return nil, err }
    return &m, nil
}
