package service

import (
    "errors"
    "ltApi/pkg/common/infra"
    "ltApi/pkg/dto"
    "ltApi/pkg/repo"
    "go.uber.org/zap"
)

type ManageService interface {
    AssignRoles(req dto.ManageRoleAssignReq) error
    RoleCheckList(manageID uint) ([]dto.RoleCheckItem, error)
}

type defaultManageService struct{}

func NewManageService() ManageService { return &defaultManageService{} }

func (s *defaultManageService) AssignRoles(req dto.ManageRoleAssignReq) error {
    if req.ManageID == 0 { return errors.New("invalid_param") }
    rr := repo.NewRoleRepository()
    if err := rr.AssignManageRole(req.ManageID, req.RoleIDs); err != nil { return err }
    if l := infra.Logger(); l != nil { l.Info("manage_role_assign", zap.Uint("manage_id", req.ManageID), zap.Int("role_count", len(req.RoleIDs))) }
    return nil
}

func (s *defaultManageService) RoleCheckList(manageID uint) ([]dto.RoleCheckItem, error) {
    rr := repo.NewRoleRepository()
    roles, err := rr.AllRoles()
    if err != nil { return nil, err }
    checked, err := rr.RoleIDsByManage(manageID)
    if err != nil { return nil, err }
    ck := map[uint]struct{}{}
    for _, id := range checked { ck[id] = struct{}{} }
    out := make([]dto.RoleCheckItem, 0, len(roles))
    for _, r := range roles {
        _, has := ck[r.ID]
        out = append(out, dto.RoleCheckItem{ID: r.ID, Name: r.Name, Code: r.Code, Checked: has})
    }
    return out, nil
}
