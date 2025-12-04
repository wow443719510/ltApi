package dto

type AuthToken struct {
	Token string `json:"token"`
}

type ProfileData struct {
	RouteTree []RouteNode `json:"routeTree"`
	PermCodes []string    `json:"permCodes"`
	Roles     []string    `json:"roles"`
	DataScope string      `json:"dataScope"`
}

type LoginReq struct {
	TenantID string `json:"tenant_id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginCompat struct {
	TenantID      string `form:"tenant_id" json:"tenant_id"`
	TenantIDCamel string `form:"tenantId" json:"tenantId"`
	MerchantID    string `form:"merchant_id" json:"merchant_id"`
	MerchantIDCam string `form:"merchantId" json:"merchantId"`
	Username      string `form:"username" json:"username"`
	UserName      string `form:"userName" json:"userName"`
	Account       string `form:"account" json:"account"`
	LoginName     string `form:"loginName" json:"loginName"`
	Password      string `form:"password" json:"password"`
	Pwd           string `form:"pwd" json:"pwd"`
}

func NormalizeLogin(in LoginCompat) LoginReq {
	t := in.MerchantID
	if t == "" {
		t = in.MerchantIDCam
	}
	if t == "" {
		t = in.TenantID
	}
	if t == "" {
		t = in.TenantIDCamel
	}
	u := in.Username
	if u == "" {
		u = in.UserName
	}
	if u == "" {
		u = in.Account
	}
	if u == "" {
		u = in.LoginName
	}
	p := in.Password
	if p == "" {
		p = in.Pwd
	}
	return LoginReq{TenantID: t, Username: u, Password: p}
}

type MiniLoginReq struct {
	Code     string `json:"code"`
	TenantID string `json:"tenant_id"`
}
