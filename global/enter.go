package global

import (
	"imgindex/conf"
	cache2 "imgindex/utils/cache"
)

var (
	Config *conf.Config
	Cache  = &cache2.CacheMap{}
)
