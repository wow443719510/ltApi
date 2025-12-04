package dto

type RolePermAssignReq struct {
    RoleID  uint   `json:"role_id"`
    PermIDs []uint `json:"perm_ids"`
}

type ManageRoleAssignReq struct {
    ManageID uint   `json:"manage_id"`
    RoleIDs  []uint `json:"role_ids"`
}

