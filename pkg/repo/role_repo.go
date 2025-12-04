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
	if g == nil {
		return nil, 0, gorm.ErrInvalidDB
	}
	db := g.Model(&model.Role{})
	if q.Keyword != "" {
		k := "%" + q.Keyword + "%"
		db = db.Where("name LIKE ? OR code LIKE ?", k, k)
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

func SaveRole(m *model.Role) error {
	g := infra.DB()
	if g == nil {
		return gorm.ErrInvalidDB
	}
	if m.ID == 0 {
		return g.Create(m).Error
	}
	return g.Model(&model.Role{}).Where("id = ?", m.ID).Updates(m).Error
}

func DeleteRole(ids []uint) error {
	g := infra.DB()
	if g == nil {
		return gorm.ErrInvalidDB
	}
	if len(ids) == 0 {
		return nil
	}
	return g.Where("id IN ?", ids).Delete(&model.Role{}).Error
}

func AssignManageRole(manageID uint, roleIDs []uint) error {
	g := infra.DB()
	if g == nil {
		return gorm.ErrInvalidDB
	}
	return g.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("manage_id = ?", manageID).Delete(&model.ManageRole{}).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}
		items := make([]model.ManageRole, 0, len(roleIDs))
		for _, rid := range roleIDs {
			items = append(items, model.ManageRole{ManageID: manageID, RoleID: rid})
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		_ = ClearPermCache()
		return nil
	})
}

func RoleCodesByManageUsername(username string) ([]string, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var mid uint
	if err := g.Model(&model.Manage{}).Where("username = ?", username).Pluck("id", &mid).Error; err != nil {
		return nil, err
	}
	if mid == 0 {
		return []string{}, nil
	}
	var codes []string
	err := g.Model(&model.ManageRole{}).
		Joins("JOIN lt_role r ON r.id = lt_manage_role.role_id").
		Where("lt_manage_role.manage_id = ?", mid).
		Pluck("r.code", &codes).Error
	return codes, err
}

func AllRoles() ([]model.Role, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var rows []model.Role
	if !g.Migrator().HasTable("lt_role") {
		return []model.Role{}, nil
	}
	if err := g.Model(&model.Role{}).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func RoleIDsByManage(manageID uint) ([]uint, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var ids []uint
	if err := g.Model(&model.ManageRole{}).Where("manage_id = ?", manageID).Pluck("role_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func RoleNamesByManage(manageID uint) ([]string, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var names []string
	err := g.Model(&model.ManageRole{}).
		Joins("JOIN lt_role r ON r.id = lt_manage_role.role_id").
		Where("lt_manage_role.manage_id = ?", manageID).
		Pluck("r.name", &names).Error
	return names, err
}

func ExistsRoleCode(code string, excludeID uint) (bool, error) {
	g := infra.DB()
	if g == nil {
		return false, gorm.ErrInvalidDB
	}
	var count int64
	db := g.Model(&model.Role{}).Where("code = ?", code)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	if err := db.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
