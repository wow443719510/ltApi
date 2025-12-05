package repo

import (
	"ltApi/pkg/common/infra"
	"ltApi/pkg/model"

	"gorm.io/gorm"
)

func GetPermByID(id uint) (*model.Permission, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var m model.Permission
	if err := g.Model(&model.Permission{}).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func GetRoleByID(id uint) (*model.Role, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var m model.Role
	if err := g.Model(&model.Role{}).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func GetMenuByID(id uint) (*model.Menu, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var m model.Menu
	if err := g.Model(&model.Menu{}).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func GetDepartmentByID(id uint) (*model.Department, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var m model.Department
	if err := g.Model(&model.Department{}).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func GetManageByID(id uint) (*model.Manage, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	var m model.Manage
	if err := g.Model(&model.Manage{}).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func ManageRealNamesByIDs(ids []uint) (map[uint]string, error) {
	g := infra.DB()
	if g == nil {
		return nil, gorm.ErrInvalidDB
	}
	if len(ids) == 0 {
		return map[uint]string{}, nil
	}
	type pair struct {
		ID       uint
		RealName string
	}
	var rows []pair
	if err := g.Model(&model.Manage{}).Where("id IN ?", ids).Select("id as ID, real_name as RealName").Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]string, len(rows))
	for _, r := range rows {
		out[r.ID] = r.RealName
	}
	return out, nil
}
