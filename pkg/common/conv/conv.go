package conv

import "github.com/gogf/gf/v2/util/gconv"

func Struct(dst any, src any) error { return gconv.Struct(src, dst) }
func Scan(dst any, src any) error   { return gconv.Scan(src, dst) }

