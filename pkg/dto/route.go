package dto

type RouteNode struct {
    Name      string        `json:"name"`
    Path      string        `json:"path"`
    Component string        `json:"component"`
    Icon      string        `json:"icon"`
    Hidden    bool          `json:"hidden"`
    Meta      RouteMeta     `json:"meta"`
    Children  []RouteNode   `json:"children"`
}

type RouteMeta struct {
    Title     string `json:"title"`
    Icon      string `json:"icon"`
    KeepAlive bool   `json:"keepAlive,omitempty"`
    PermCodes []string `json:"permCodes,omitempty"`
}
