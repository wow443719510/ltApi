package service

import (
	"context"
	"encoding/json"
	"ltApi/pkg/common/auth"
	"ltApi/pkg/common/config"
	"ltApi/pkg/common/infra"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"
	"sort"
	"strings"
	"time"
)

type AuthService interface {
	Login(req dto.LoginReq) (dto.AuthToken, error)
	Profile(merchantID string, roles []string) (dto.ProfileData, error)
	Menus(merchantID string, roles []string) ([]dto.RouteNode, error)
	Userinfo(uid string, roles []string) (map[string]any, error)
}

type defaultAuthService struct{ cfg *config.Config }

func NewAuthService(cfg *config.Config) AuthService { return &defaultAuthService{cfg: cfg} }

func (s *defaultAuthService) Login(req dto.LoginReq) (dto.AuthToken, error) {
	u, err := repo.GetManageByUsername(req.Username)
	if err != nil || u == nil || u.Status != 1 {
		return dto.AuthToken{}, ErrInvalidCredentials
	}
	if u.Password == "" {
		if hpw, err := auth.HashPassword(req.Password); err == nil {
			u.Password = hpw
			_ = repo.SaveManage(u)
		}
	} else if !auth.CheckPassword(u.Password, req.Password) {
		return dto.AuthToken{}, ErrInvalidCredentials
	}
	roles, _ := repo.RoleCodesByManageUsername(req.Username)
	if len(roles) == 0 {
		roles = []string{"admin"}
	}
	cl := auth.Claims{TenantID: req.TenantID, MerchantID: req.TenantID, UID: req.Username, Roles: roles, DataScope: "all"}
	token, err := auth.CreateToken(s.cfg, cl)
	if err != nil {
		return dto.AuthToken{}, ErrTokenError
	}
	return dto.AuthToken{Token: token}, nil
}

func (s *defaultAuthService) Profile(merchantID string, roles []string) (dto.ProfileData, error) {
	var permCodes []string
	pc, err := repo.PermCodesByRoles(roles)
	if err == nil {
		permCodes = pc
	}
	if len(permCodes) == 0 {
		if allPerms, err2 := repo.AllPerms(); err2 == nil {
			tmp := make([]string, 0, len(allPerms))
			for _, p := range allPerms {
				if p.Type != "menu" && p.Status == 1 {
					tmp = append(tmp, p.Code)
				}
			}
			permCodes = tmp
		}
	}
	routeTree := s.buildRouteTreeCached(merchantID, roles)
	return dto.ProfileData{RouteTree: routeTree, PermCodes: permCodes, Roles: roles, DataScope: "all"}, nil
}

func (s *defaultAuthService) Menus(merchantID string, roles []string) ([]dto.RouteNode, error) {
	return s.buildRouteTreeCached(merchantID, roles), nil
}

func (s *defaultAuthService) Userinfo(uid string, roles []string) (map[string]any, error) {
	perms, _ := repo.PermCodesByRoles(roles)
	if len(perms) == 0 {
		if allPerms, err2 := repo.AllPerms(); err2 == nil {
			tmp := make([]string, 0, len(allPerms))
			for _, p := range allPerms {
				if p.Type != "menu" && p.Status == 1 {
					tmp = append(tmp, p.Code)
				}
			}
			perms = tmp
		}
	}
	if uid != "" {
		if u, err := repo.GetManageByUsername(uid); err == nil && u != nil {
			return map[string]any{"id": u.ID, "username": u.Username, "realName": u.RealName, "avatar": u.Avatar, "roles": roles, "permissions": perms}, nil
		}
	}
	return map[string]any{"id": 0, "username": uid, "roles": roles, "permissions": perms}, nil
}

func (s *defaultAuthService) buildRouteTreeCached(merchantID string, roles []string) []dto.RouteNode {
	var routeTree []dto.RouteNode
	if r := infra.Redis(); r != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		rs := append([]string(nil), roles...)
		sort.Strings(rs)
		key := "perm:routes_tree:" + merchantID + ":" + strings.Join(rs, ",")
		if s1, err := r.Get(ctx, key).Result(); err == nil && s1 != "" {
			_ = json.Unmarshal([]byte(s1), &routeTree)
		}
		if len(routeTree) == 0 {
			menus, err := repo.AllowedMenuPermissionsByRoles(roles)
			if err != nil || len(menus) == 0 {
				if allPerms, err2 := repo.AllPerms(); err2 == nil {
					tmp := make([]model.Permission, 0, len(allPerms))
					for _, p := range allPerms {
						if p.Type == "menu" && p.Status == 1 {
							tmp = append(tmp, p)
						}
					}
					menus = tmp
				}
			}
			routeTree = buildRouteTreeWithPerms(roles, menus)
			b, _ := json.Marshal(routeTree)
			_ = r.Set(ctx, key, string(b), 300*time.Second).Err()
		}
	} else {
		menus, err := repo.AllowedMenuPermissionsByRoles(roles)
		if err != nil || len(menus) == 0 {
			if allPerms, err2 := repo.AllPerms(); err2 == nil {
				tmp := make([]model.Permission, 0, len(allPerms))
				for _, p := range allPerms {
					if p.Type == "menu" && p.Status == 1 {
						tmp = append(tmp, p)
					}
				}
				menus = tmp
			}
		}
		routeTree = buildRouteTreeWithPerms(roles, menus)
	}
	return routeTree
}

func buildRouteTreeWithPerms(roles []string, menus []model.Permission) []dto.RouteNode {
	byParent := map[uint][]model.Permission{}
	for _, m := range menus {
		byParent[m.ParentID] = append(byParent[m.ParentID], m)
	}
	var mk func(uint) []dto.RouteNode
	mk = func(pid uint) []dto.RouteNode {
		children := []dto.RouteNode{}
		for _, m := range byParent[pid] {
			if m.Status != 1 || m.Type != "menu" {
				continue
			}
			perms, _ := repo.PermCodesByRolesAndParent(roles, m.ID)
			node := dto.RouteNode{Name: m.Name, Path: m.Path, Component: m.Component, Icon: m.Icon, Hidden: false, Meta: dto.RouteMeta{Title: m.Name, Icon: m.Icon, PermCodes: perms}}
			node.Children = mk(m.ID)
			children = append(children, node)
		}
		return children
	}
	return mk(0)
}

var ErrInvalidCredentials = errString("invalid_credentials")
var ErrTokenError = errString("token_error")

type errString string

func (e errString) Error() string { return string(e) }
