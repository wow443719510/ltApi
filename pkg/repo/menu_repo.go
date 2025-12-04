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
    if m.ID == 0 { if err := g.Create(m).Error; err != nil { return err }; _ = ClearPermCache(); return nil }
    if err := g.Model(&model.Menu{}).Where("id = ?", m.ID).Updates(m).Error; err != nil { return err }
    _ = ClearPermCache()
    return nil
}

func DeleteMenu(ids []uint) error {
    g := infra.DB()
    if g == nil { return gorm.ErrInvalidDB }
    if len(ids) == 0 { return nil }
    if err := g.Where("id IN ?", ids).Delete(&model.Menu{}).Error; err != nil { return err }
    _ = ClearPermCache()
    return nil
}

func AllowedMenusByRoles(roleCodes []string) ([]model.Menu, error) {
    g := infra.DB()
    if g == nil { return nil, gorm.ErrInvalidDB }
    if !g.Migrator().HasTable("lt_menu") || !g.Migrator().HasTable("lt_perm") || !g.Migrator().HasTable("lt_role_perm") {
        return []model.Menu{}, nil
    }
    var roleIDs []uint
    if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil { return nil, err }
    if len(roleIDs) == 0 { return []model.Menu{}, nil }
    var menus []model.Menu
    err := g.Model(&model.RolePerm{}).
        Joins("JOIN lt_perm p ON p.id = lt_role_perm.perm_id").
        Joins("JOIN lt_menu m ON m.id = p.menu_id").
        Where("lt_role_perm.role_id IN ?", roleIDs).
        Where("p.deleted_at IS NULL AND m.deleted_at IS NULL").
        Select("m.*").
        Scan(&menus).Error
    if err != nil { return nil, err }
    // dedupe by id
    seen := map[uint]struct{}{}
    out := make([]model.Menu, 0, len(menus))
    for _, m := range menus {
        if _, ok := seen[m.ID]; ok { continue }
        seen[m.ID] = struct{}{}
        out = append(out, m)
    }
    if len(out) == 0 {
        var all []model.Menu
        if err := g.Model(&model.Menu{}).Where("deleted_at IS NULL").Find(&all).Error; err == nil { out = all }
    }
    return out, nil
}

func AllMenus() ([]model.Menu, error) {
    g := infra.DB()
    if g == nil { return nil, gorm.ErrInvalidDB }
    var rows []model.Menu
    if !g.Migrator().HasTable("lt_menu") { return []model.Menu{}, nil }
    if err := g.Model(&model.Menu{}).Order("id ASC").Find(&rows).Error; err != nil { return nil, err }
    return rows, nil
}

func ExistsMenuPath(path string, excludeID uint) (bool, error) {
    g := infra.DB()
    if g == nil { return false, gorm.ErrInvalidDB }
    var count int64
    db := g.Model(&model.Menu{}).Where("path = ?", path)
    if excludeID != 0 { db = db.Where("id <> ?", excludeID) }
    if err := db.Count(&count).Error; err != nil { return false, err }
    return count > 0, nil
}
