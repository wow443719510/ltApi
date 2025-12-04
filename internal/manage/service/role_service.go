package service

import (
	"errors"
	"ltApi/pkg/common/conv"
	"ltApi/pkg/common/infra"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"

	"go.uber.org/zap"
)

type RoleService interface {
	List(req dto.RoleListReq) ([]dto.RoleItem, int, error)
	Save(req dto.RoleSaveReq) (dto.RoleItem, error)
	Delete(req dto.RoleDeleteReq) error
	AssignPerms(req dto.RolePermAssignReq) error
	PermTree(roleID uint) ([]dto.MenuPermNode, error)
}

type defaultRoleService struct{}

func NewRoleService() RoleService { return &defaultRoleService{} }

func (s *defaultRoleService) List(req dto.RoleListReq) ([]dto.RoleItem, int, error) {
	rows, total, err := repo.ListRole(repo.RoleQuery{Keyword: req.Keyword, Status: req.Status, Limit: req.Limit, Offset: req.Offset})
	if err != nil {
		return nil, 0, err
	}
	list := make([]dto.RoleItem, 0, len(rows))
	_ = conv.Scan(&list, &rows)
	return list, int(total), nil
}

func (s *defaultRoleService) Save(req dto.RoleSaveReq) (dto.RoleItem, error) {
	if req.Name == "" || req.Code == "" {
		return dto.RoleItem{}, errors.New("invalid_param")
	}
	if ok, err := repo.ExistsRoleCode(req.Code, req.ID); err != nil {
		return dto.RoleItem{}, err
	} else if ok {
		return dto.RoleItem{}, errors.New("duplicate_code")
	}
	var m model.Role
	_ = conv.Struct(&m, &req)
	if err := repo.SaveRole(&m); err != nil {
		return dto.RoleItem{}, err
	}
	if l := infra.Logger(); l != nil {
		l.Info("role_save", zap.Uint("id", m.ID), zap.String("name", m.Name), zap.String("code", m.Code))
	}
	var out dto.RoleItem
	_ = conv.Struct(&out, &m)
	return out, nil
}

func (s *defaultRoleService) Delete(req dto.RoleDeleteReq) error {
	if len(req.IDs) == 0 {
		return errors.New("invalid_param")
	}
	if err := repo.DeleteRole(req.IDs); err != nil {
		return err
	}
	if l := infra.Logger(); l != nil {
		l.Info("role_delete", zap.Any("ids", req.IDs))
	}
	return nil
}

func (s *defaultRoleService) AssignPerms(req dto.RolePermAssignReq) error {
	if req.RoleID == 0 {
		return errors.New("invalid_param")
	}
	if err := repo.AssignRolePerm(req.RoleID, req.PermIDs); err != nil {
		return err
	}
	if l := infra.Logger(); l != nil {
		l.Info("role_perm_assign", zap.Uint("role_id", req.RoleID), zap.Int("perm_count", len(req.PermIDs)))
	}
	return nil
}

func (s *defaultRoleService) PermTree(roleID uint) ([]dto.MenuPermNode, error) {
	permsAll, err := repo.AllPerms()
	if err != nil {
		return nil, err
	}
	checked, err := repo.PermIDsByRole(roleID)
	if err != nil {
		return nil, err
	}
	ck := map[uint]struct{}{}
	for _, id := range checked {
		ck[id] = struct{}{}
	}
	// 构建菜单与其子权限的映射
	byMenu := map[uint][]dto.PermNode{}
	menus := make([]model.Permission, 0)
	for _, p := range permsAll {
		if p.Type == "menu" && p.Status == 1 {
			menus = append(menus, p)
			continue
		}
		_, has := ck[p.ID]
		method := p.ApiMethod
		path := p.ApiPath
		byMenu[p.ParentID] = append(byMenu[p.ParentID], dto.PermNode{ID: p.ID, Code: p.Code, Name: p.Name, Method: method, Path: path, Checked: has})
	}
	byParent := map[uint][]model.Permission{}
	for _, m := range menus {
		byParent[m.ParentID] = append(byParent[m.ParentID], m)
	}
	var mk func(uint) []dto.MenuPermNode
	mk = func(pid uint) []dto.MenuPermNode {
		out := []dto.MenuPermNode{}
		for _, m := range byParent[pid] {
			n := dto.MenuPermNode{ID: m.ID, Name: m.Name, Path: m.Path, ParentID: m.ParentID}
			n.Perms = byMenu[m.ID]
			n.Children = mk(m.ID)
			out = append(out, n)
		}
		return out
	}
	return mk(0), nil
}
