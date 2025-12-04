package service

import (
	"errors"
	"ltApi/pkg/common/infra"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"
	"strings"

	"go.uber.org/zap"
)

type MenuService interface {
	List(req dto.MenuListReq) ([]dto.MenuItem, int, error)
	Save(req dto.MenuSaveReq) (dto.MenuItem, error)
	Delete(req dto.MenuDeleteReq) error
	Tree() ([]dto.MenuNode, error)
}

type defaultMenuService struct{}

func NewMenuService() MenuService { return &defaultMenuService{} }

func (s *defaultMenuService) List(req dto.MenuListReq) ([]dto.MenuItem, int, error) {
	rows, total, err := repo.ListPerm(repo.PermQuery{Keyword: req.Keyword, MenuID: 0, Type: "menu", Status: req.Status, Limit: req.Limit, Offset: req.Offset})
	if err != nil {
		return nil, 0, err
	}
	list := make([]dto.MenuItem, 0, len(rows))
	for _, p := range rows {
		list = append(list, dto.MenuItem{ID: p.ID, Name: p.Name, Path: p.Path, ParentID: p.ParentID, OrderNo: 0, Status: p.Status, Hidden: false})
	}
	return list, int(total), nil
}

func (s *defaultMenuService) Save(req dto.MenuSaveReq) (dto.MenuItem, error) {
	if req.Name == "" {
		return dto.MenuItem{}, errors.New("invalid_param")
	}
	var p model.Permission
	p.Type = "menu"
	p.Name = req.Name
	p.Path = req.Path
	p.ParentID = req.ParentID
	p.Status = req.Status
	p.Remark = req.Remark
	p.Component = req.Component
	p.Icon = req.Icon
	p.Sort = req.OrderNo
	if p.Path != "" {
		path := p.Path
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		path = strings.ReplaceAll(path, "//", "/")
		p.Path = path
	}
	if ok, err := repo.ExistsPermPath(p.Path, p.ID); err != nil {
		return dto.MenuItem{}, err
	} else if ok {
		return dto.MenuItem{}, errors.New("duplicate_path")
	}
	if err := repo.SavePerm(&p); err != nil {
		return dto.MenuItem{}, err
	}
	if l := infra.Logger(); l != nil {
		l.Info("menu_save", zap.Uint("id", p.ID), zap.String("name", p.Name), zap.String("path", p.Path))
	}
	var out dto.MenuItem
	out = dto.MenuItem{ID: p.ID, Name: p.Name, Path: p.Path, ParentID: p.ParentID, OrderNo: p.Sort, Status: p.Status, Hidden: false}
	return out, nil
}

func (s *defaultMenuService) Delete(req dto.MenuDeleteReq) error {
	if len(req.IDs) == 0 {
		return errors.New("invalid_param")
	}
	if err := repo.DeletePerm(req.IDs); err != nil {
		return err
	}
	if l := infra.Logger(); l != nil {
		l.Info("menu_delete", zap.Any("ids", req.IDs))
	}
	return nil
}

func (s *defaultMenuService) Tree() ([]dto.MenuNode, error) {
	rows, err := repo.AllPerms()
	if err != nil {
		return nil, err
	}
	byParent := map[uint][]model.Permission{}
	for _, p := range rows {
		if p.Type != "menu" || p.Status != 1 {
			continue
		}
		byParent[p.ParentID] = append(byParent[p.ParentID], p)
	}
	var mk func(uint) []dto.MenuNode
	mk = func(pid uint) []dto.MenuNode {
		out := []dto.MenuNode{}
		for _, p := range byParent[pid] {
			n := dto.MenuNode{ID: p.ID, Name: p.Name, Path: p.Path, ParentID: p.ParentID, OrderNo: 0, Status: p.Status, Hidden: false}
			n.Children = mk(p.ID)
			out = append(out, n)
		}
		return out
	}
	return mk(0), nil
}
