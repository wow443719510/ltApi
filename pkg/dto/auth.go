package dto

type AuthToken struct {
    Token string `json:"token"`
}

type ProfileData struct {
    RouteTree []any    `json:"routeTree"`
    PermCodes []string `json:"permCodes"`
    Roles     []string `json:"roles"`
    DataScope string   `json:"dataScope"`
}

type LoginReq struct {
    TenantID string `json:"tenant_id"`
    Username string `json:"username"`
    Password string `json:"password"`
}

type MiniLoginReq struct {
    Code     string `json:"code"`
    TenantID string `json:"tenant_id"`
}
