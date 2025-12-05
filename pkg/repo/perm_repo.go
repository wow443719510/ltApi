package repo

import (
	"context"
	"fmt"
	"ltApi/pkg/common/infra"
	"ltApi/pkg/model"

	"gorm.io/gorm"
)

type PermQuery struct {
	Keyword string
	MenuID  uint
	Type    string
	Status  int
	Limit   int
	Offset  int
}

func ListPerm(q PermQuery) (rows []model.Permission, total int64, err error) {
	g := infra.DB()
	if g == nil {
		return nil, 0, gorm.ErrInvalidDB
	}
	db := g.Model(&model.Permission{})
	if q.Keyword != "" {
		k := "%" + q.Keyword + "%"
		db = db.Where("name LIKE ? OR code LIKE ?", k, k)
	}
	if q.MenuID > 0 {
		db = db.Where("parent_id = ?", q.MenuID)
	}
	if q.Type != "" {
		db = db.Where("type = ?", q.Type)
	}
	if q.Status != 0 {
		db = db.Where("status = ?", q.Status)
	}
	_ = db.Count(&total).Error
	if q.Limit <= 0 || q.Limit > 200 {
		q.Limit = 20
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	err = db.Order("id DESC").Limit(q.Limit).Offset(q.Offset).Find(&rows).Error
	return rows, total, err
}

func SavePerm(m *model.Permission) error {
	g := infra.DB()
	if g == nil {
		return gorm.ErrInvalidDB
	}
	if m.ID == 0 {
		if err := g.Create(m).Error; err != nil {
			return err
		}
		_ = ClearPermCache()
		return nil
	}
	if err := g.Model(&model.Permission{}).Where("id = ?", m.ID).Updates(m).Error; err != nil {
		return err
	}
	_ = ClearPermCache()
	return nil
}

func DeletePerm(ids []uint) error {
	g := infra.DB()
	if g == nil {
		return gorm.ErrInvalidDB
	}
	if len(ids) == 0 {
		return nil
	}
	if err := g.Where("id IN ?", ids).Delete(&model.Permission{}).Error; err != nil {
		return err
	}
	_ = ClearPermCache()
	return nil
}

func RolesHavePerm(roleCodes []string, path, method string) (bool, error) {
	g := infra.DB()
	if g == nil {
		return false, gorm.ErrInvalidDB
	}
	var roleIDs []uint
	if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil {
		return false, err
	}
	if len(roleIDs) == 0 {
		return false, nil
	}
	var count int64
	err := g.Model(&model.RolePerm{}).
		Joins("JOIN lt_permission p ON p.id = lt_role_permission.permission_id").
		Where("lt_role_permission.role_id IN ? AND p.api_path = ? AND p.api_method = ? AND p.status = 1", roleIDs, path, method).
		Count(&count).Error
	return count > 0, err
}

func PermCodesByRoles(roleCodes []string) ([]string, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var roleIDs []uint
	if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []string{}, nil
	}
	var codes []string
	err := g.Model(&model.RolePerm{}).
		Joins("JOIN lt_permission p ON p.id = lt_role_permission.permission_id").
		Where("lt_role_permission.role_id IN ? AND p.status = 1", roleIDs).
		Pluck("p.code", &codes).Error
	return codes, err
}

func PermCodesByRolesAndMenu(roleCodes []string, menuID uint) ([]string, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var roleIDs []uint
	if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []string{}, nil
	}
	var codes []string
	err := g.Model(&model.RolePerm{}).
		Joins("JOIN lt_permission p ON p.id = lt_role_permission.permission_id").
		Where("lt_role_permission.role_id IN ? AND p.status = 1 AND p.parent_id = ?", roleIDs, menuID).
		Pluck("p.code", &codes).Error
	return codes, err
}

func AllowedRoutesByRoles(roleCodes []string) ([]string, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var roleIDs []uint
	if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []string{}, nil
	}
	type pair struct{ Method, Path string }
	var rows []pair
	err := g.Model(&model.RolePerm{}).
		Joins("JOIN lt_permission p ON p.id = lt_role_permission.permission_id").
		Where("lt_role_permission.role_id IN ? AND p.status = 1", roleIDs).
		Select("p.api_method as Method, p.api_path as Path").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	seen := map[string]struct{}{}
	for _, r := range rows {
		sig := fmt.Sprintf("%s %s", r.Method, r.Path)
		if _, ok := seen[sig]; !ok {
			seen[sig] = struct{}{}
			out = append(out, sig)
		}
	}
	return out, nil
}

func ExistsPermCode(code string, excludeID uint) (bool, error) {
	g := infra.DB()
	if g == nil {
		return false, gorm.ErrInvalidDB
	}
	var count int64
	db := g.Model(&model.Permission{}).Where("code = ?", code)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	if err := db.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func ExistsPermRoute(method, path string, excludeID uint) (bool, error) {
	g := infra.DB()
	if g == nil {
		return false, gorm.ErrInvalidDB
	}
	var count int64
	db := g.Model(&model.Permission{}).Where("api_method = ? AND api_path = ?", method, path)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	if err := db.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func ExistsPermPath(path string, excludeID uint) (bool, error) {
	g := infra.DB()
	if g == nil {
		return false, gorm.ErrInvalidDB
	}
	var count int64
	db := g.Model(&model.Permission{}).Where("path = ? AND type = ?", path, "menu")
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	if err := db.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func AllPerms() ([]model.Permission, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var rows []model.Permission
	if !g.Migrator().HasTable("lt_permission") {
		return []model.Permission{}, nil
	}
	if err := g.Model(&model.Permission{}).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func PermIDsByRole(roleID uint) ([]uint, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	col := permColumn()
	var ids []uint
	if err := g.Model(&model.RolePerm{}).Where("role_id = ?", roleID).Pluck(col, &ids).Error; err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		ids = []uint{}
	}
	return ids, nil
}

func AssignRolePerm(roleID uint, permIDs []uint) error {
	g := infra.DB()
	if g == nil {
		return gorm.ErrInvalidDB
	}
	return g.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RolePerm{}).Error; err != nil {
			return err
		}
		if len(permIDs) == 0 {
			return nil
		}
		col := permColumn()
		rows := make([]map[string]any, 0, len(permIDs))
		for _, pid := range permIDs {
			rows = append(rows, map[string]any{"role_id": roleID, col: pid})
		}
		if err := tx.Table("lt_role_permission").Create(&rows).Error; err != nil {
			return err
		}
		_ = ClearPermCache()
		return nil
	})
}

func permColumn() string {
	g := infra.DB()
	if g == nil {
		return "permission_id"
	}
	if g.Migrator().HasColumn(&model.RolePerm{}, "permission_id") {
		return "permission_id"
	}
	if g.Migrator().HasColumn(&model.RolePerm{}, "perm_id") {
		return "perm_id"
	}
	return "permission_id"
}

func ClearPermCache() error {
	r := infra.Redis()
	if r == nil {
		return nil
	}
	ctx := context.Background()
	patterns := []string{"perm:routes:*", "perm:routes_tree:*"}
	for _, p := range patterns {
		var cursor uint64
		for {
			keys, c, err := r.Scan(ctx, cursor, p, 200).Result()
			if err != nil {
				break
			}
			cursor = c
			if len(keys) > 0 {
				_ = r.Del(ctx, keys...).Err()
			}
			if cursor == 0 {
				break
			}
		}
	}
	return nil
}
func AllowedMenuPermissionsByRoles(roleCodes []string) ([]model.Permission, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var roleIDs []uint
	if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []model.Permission{}, nil
	}
	var rows []model.Permission
	err := g.Model(&model.RolePerm{}).
		Joins("JOIN lt_permission p ON p.id = lt_role_permission.permission_id").
		Where("lt_role_permission.role_id IN ? AND p.status = 1 AND p.type = ?", roleIDs, "menu").
		Select("p.*").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	// dedupe by id
	seen := map[uint]struct{}{}
	out := make([]model.Permission, 0, len(rows))
	for _, r := range rows {
		if _, ok := seen[r.ID]; ok {
			continue
		}
		seen[r.ID] = struct{}{}
		out = append(out, r)
	}
	return out, nil
}

func PermCodesByRolesAndParent(roleCodes []string, parentID uint) ([]string, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var roleIDs []uint
	if err := g.Model(&model.Role{}).Where("code IN ?", roleCodes).Pluck("id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []string{}, nil
	}
	var codes []string
	err := g.Model(&model.RolePerm{}).
		Joins("JOIN lt_permission p ON p.id = lt_role_permission.permission_id").
		Where("lt_role_permission.role_id IN ? AND p.status = 1 AND p.parent_id = ? AND p.type <> ?", roleIDs, parentID, "menu").
		Pluck("p.code", &codes).Error
	return codes, err
}
