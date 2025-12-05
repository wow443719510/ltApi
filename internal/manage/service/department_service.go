package service

import (
    "errors"
    "ltApi/pkg/common/conv"
    "ltApi/pkg/dto"
    "ltApi/pkg/model"
    "ltApi/pkg/repo"
)

type DepartmentService interface {
    List(req dto.DepartmentListReq) ([]dto.DepartmentItem, int, error)
    Save(req dto.DepartmentSaveReq) (dto.DepartmentItem, error)
    Delete(req dto.DepartmentDeleteReq) error
    Tree() ([]dto.DepartmentNode, error)
}

type defaultDepartmentService struct{}

func NewDepartmentService() DepartmentService { return &defaultDepartmentService{} }

func (s *defaultDepartmentService) List(req dto.DepartmentListReq) ([]dto.DepartmentItem, int, error) {
    rows, total, err := repo.ListDepartment(repo.DepartmentQuery{Keyword: req.Keyword, ParentID: req.ParentID, Status: req.Status, Limit: req.Limit, Offset: req.Offset})
    if err != nil { return nil, 0, err }
    list := make([]dto.DepartmentItem, 0, len(rows))
    _ = conv.Scan(&list, &rows)
    return list, int(total), nil
}

func (s *defaultDepartmentService) Save(req dto.DepartmentSaveReq) (dto.DepartmentItem, error) {
    if req.Name == "" { return dto.DepartmentItem{}, errors.New("invalid_param") }
    var m model.Department
    _ = conv.Struct(&m, &req)
    if err := repo.SaveDepartment(&m); err != nil { return dto.DepartmentItem{}, err }
    var out dto.DepartmentItem
    _ = conv.Struct(&out, &m)
    return out, nil
}

func (s *defaultDepartmentService) Delete(req dto.DepartmentDeleteReq) error {
    if len(req.IDs) == 0 { return errors.New("invalid_param") }
    return repo.DeleteDepartment(req.IDs)
}

func (s *defaultDepartmentService) Tree() ([]dto.DepartmentNode, error) {
    rows, err := repo.AllDepartments()
    if err != nil { return nil, err }
    leaderIDs := make([]uint, 0, len(rows))
    seenLeader := map[uint]struct{}{}
    for _, d := range rows { if d.LeaderID > 0 { if _, ok := seenLeader[d.LeaderID]; !ok { seenLeader[d.LeaderID] = struct{}{}; leaderIDs = append(leaderIDs, d.LeaderID) } } }
    leaderNames := map[uint]string{}
    if len(leaderIDs) > 0 {
        names, _ := repo.ManageRealNamesByIDs(leaderIDs)
        leaderNames = names
    }
    byParent := map[uint][]model.Department{}
    for _, d := range rows { byParent[d.ParentID] = append(byParent[d.ParentID], d) }
    var mk func(uint) []dto.DepartmentNode
    mk = func(pid uint) []dto.DepartmentNode {
        out := []dto.DepartmentNode{}
        for _, d := range byParent[pid] {
            n := dto.DepartmentNode{ID: d.ID, Name: d.Name, ParentID: d.ParentID, Status: d.Status, Code: d.Code, Type: d.Type, LeaderID: d.LeaderID, Sort: d.Sort}
            if d.LeaderID > 0 { if v, ok := leaderNames[d.LeaderID]; ok { n.LeaderName = v } }
            n.Children = mk(d.ID)
            out = append(out, n)
        }
        return out
    }
    return mk(0), nil
}
