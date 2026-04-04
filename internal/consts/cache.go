package consts

const (
	CachePrefix = "APP:"

	CacheModelMem   = "memory"
	CacheModelRedis = "redis"
	CacheModelDist  = "dist"

	// CacheSysDict 字典缓存菜单KEY
	CacheSysDict = CachePrefix + "sysDict"

	// CacheSysDictTag 字典缓存标签
	CacheSysDictTag = CachePrefix + "sysDictTag"
	// CacheSysConfigTag 系统参数配置
	CacheSysConfigTag = CachePrefix + "sysConfigTag"

	// CacheSysAuthMenu 缓存菜单key
	CacheSysAuthMenu = CachePrefix + "sysAuthMenu"
	// CacheSysDept 缓存部门key
	CacheSysDept = CachePrefix + "sysDept"

	// CacheSysRole 角色缓存key
	CacheSysRole = CachePrefix + "sysRole"
	// CacheSysWebSet 站点配置缓存key
	CacheSysWebSet = CachePrefix + "sysWebSet"
	// CacheSysCmsMenu cms缓存key
	CacheSysCmsMenu = CachePrefix + "sysCmsMenu"

	// CacheSysAuthTag 权限缓存TAG标签
	CacheSysAuthTag = CachePrefix + "sysAuthTag"
	// CacheSysModelTag 模型缓存标签
	CacheSysModelTag = CachePrefix + "sysModelTag"
	// CacheSysCmsTag cms缓存标签
	CacheSysCmsTag = CachePrefix + "sysCmsTag"
)
