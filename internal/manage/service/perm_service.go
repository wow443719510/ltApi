package service

import (
	"errors"
	"ltApi/pkg/common/conv"
	"ltApi/pkg/common/infra"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"
	"strings"

	"go.uber.org/zap"
)

type PermService interface {
	List(req dto.PermListReq) ([]dto.PermItem, int, error)
	Save(req dto.PermSaveReq) (dto.PermItem, error)
	Delete(req dto.PermDeleteReq) error
}

type defaultPermService struct{}

func NewPermService() PermService { return &defaultPermService{} }

func (s *defaultPermService) List(req dto.PermListReq) ([]dto.PermItem, int, error) {
	rows, total, err := repo.ListPerm(repo.PermQuery{Keyword: req.Keyword, MenuID: req.MenuID, Type: req.Type, Status: req.Status, Limit: req.Limit, Offset: req.Offset})
	if err != nil {
		return nil, 0, err
	}
	list := make([]dto.PermItem, 0, len(rows))
	_ = conv.Scan(&list, &rows)
	return list, int(total), nil
}

func (s *defaultPermService) Save(req dto.PermSaveReq) (dto.PermItem, error) {
	if req.Code == "" || req.Name == "" {
		return dto.PermItem{}, errors.New("invalid_param")
	}
	if ok, err := repo.ExistsPermCode(req.Code, req.ID); err != nil {
		return dto.PermItem{}, err
	} else if ok {
		return dto.PermItem{}, errors.New("duplicate_code")
	}
	if req.Type == "api" {
		meth := strings.ToUpper(req.Method)
		path := req.Path
		if path != "" {
			if !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
			path = strings.ReplaceAll(path, "//", "/")
		}
		if ok, err := repo.ExistsPermRoute(meth, path, req.ID); err != nil {
			return dto.PermItem{}, err
		} else if ok {
			return dto.PermItem{}, errors.New("duplicate_route")
		}
		req.Method = meth
		req.Path = path
	}
	var m model.Permission
	_ = conv.Struct(&m, &req)
	// 映射 API 字段到实际列
	if m.Type == "api" {
		m.ApiMethod = req.Method
		m.ApiPath = req.Path
	} else {
		m.Path = req.Path
	}
	if err := repo.SavePerm(&m); err != nil {
		return dto.PermItem{}, err
	}
	if l := infra.Logger(); l != nil {
		l.Info("perm_save", zap.Uint("id", m.ID), zap.String("code", m.Code), zap.String("name", m.Name), zap.String("type", m.Type), zap.String("api_method", m.ApiMethod), zap.String("api_path", m.ApiPath), zap.String("path", m.Path))
	}
	var out dto.PermItem
	_ = conv.Struct(&out, &m)
	return out, nil
}

func (s *defaultPermService) Delete(req dto.PermDeleteReq) error {
	if len(req.IDs) == 0 {
		return errors.New("invalid_param")
	}
	if err := repo.DeletePerm(req.IDs); err != nil {
		return err
	}
	if l := infra.Logger(); l != nil {
		l.Info("perm_delete", zap.Any("ids", req.IDs))
	}
	return nil
}
