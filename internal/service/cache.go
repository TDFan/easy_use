// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/os/gcache"
)

type (
	IGfCache interface {
		// Set sets cache with <tagKey>-<value> pair, which is expired after <duration>.
		// It does not expire if <duration> <= 0.
		Set(ctx context.Context, key string, value interface{}, duration time.Duration, tag ...string)
		// SetIfNotExist sets cache with <tagKey>-<value> pair if <tagKey> does not exist in the cache,
		// which is expired after <duration>. It does not expire if <duration> <= 0.
		SetIfNotExist(ctx context.Context, key string, value interface{}, duration time.Duration, tag string) bool
		// Get returns the value of <tagKey>.
		// It returns nil if it does not exist or its value is nil.
		Get(ctx context.Context, key string) *gvar.Var
		// GetOrSet returns the value of <tagKey>,
		// or sets <tagKey>-<value> pair and returns <value> if <tagKey> does not exist in the cache.
		// The tagKey-value pair expires after <duration>.
		//
		// It does not expire if <duration> <= 0.
		GetOrSet(ctx context.Context, key string, value interface{}, duration time.Duration, tag string) *gvar.Var
		// GetOrSetFunc returns the value of <tagKey>, or sets <tagKey> with result of function <f>
		// and returns its result if <tagKey> does not exist in the cache. The tagKey-value pair expires
		// after <duration>. It does not expire if <duration> <= 0.
		GetOrSetFunc(ctx context.Context, key string, f gcache.Func, duration time.Duration, tag string) *gvar.Var
		// GetOrSetFuncLock returns the value of <tagKey>, or sets <tagKey> with result of function <f>
		// and returns its result if <tagKey> does not exist in the cache. The tagKey-value pair expires
		// after <duration>. It does not expire if <duration> <= 0.
		//
		// Note that the function <f> is executed within writing mutex lock.
		GetOrSetFuncLock(ctx context.Context, key string, f gcache.Func, duration time.Duration, tag string) *gvar.Var
		// Contains returns true if <tagKey> exists in the cache, or else returns false.
		Contains(ctx context.Context, key string) bool
		// Remove deletes the <tagKey> in the cache, and returns its value.
		Remove(ctx context.Context, key string) *gvar.Var
		// Removes deletes <keys> in the cache.
		Removes(ctx context.Context, keys []string)
		// RemoveByTag deletes the <tag> in the cache, and returns its value.
		RemoveByTag(ctx context.Context, tag string)
		// RemoveByTags deletes <tags> in the cache.
		RemoveByTags(ctx context.Context, tag []string)
		// Data returns a copy of all tagKey-value pairs in the cache as map type.
		Data(ctx context.Context) map[interface{}]interface{}
		// Keys returns all keys in the cache as slice.
		Keys(ctx context.Context) []interface{}
		// KeyStrings returns all keys in the cache as string slice.
		KeyStrings(ctx context.Context) []string
		// Values returns all values in the cache as slice.
		Values(ctx context.Context) []interface{}
		// Size returns the size of the cache.
		Size(ctx context.Context) int
	}
)

var (
	localGfCache IGfCache
)

func GfCache() IGfCache {
	if localGfCache == nil {
		panic("implement not found for interface IGfCache, forgot register?")
	}
	return localGfCache
}

func RegisterGfCache(i IGfCache) {
	localGfCache = i
}
