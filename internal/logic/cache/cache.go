package cache

import (
	"context"
	"easyuse/internal/service"
	"reflect"
	"sync"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/util/gconv"
)

func init() {
	service.RegisterGfCache(New())
}

type sGfCache struct {
	CachePrefix string //缓存前缀
	cache       *gcache.Cache
	tagLocks    [128]sync.Mutex
}

func New() *sGfCache {
	return &sGfCache{}
}

// getTagLock returns the mutex for the given tag
func (c *sGfCache) getTagLock(tag string) *sync.Mutex {
	var hash uint32
	for i := 0; i < len(tag); i++ {
		hash = hash*31 + uint32(tag[i])
	}
	return &c.tagLocks[hash%128]
}

// 设置tag缓存的keys
func (c *sGfCache) cacheTagKey(ctx context.Context, key interface{}, tag string) {
	tagKey := c.CachePrefix + c.setTagKey(tag)
	if tagKey != "" {
		tagValue := []interface{}{key}
		value, _ := c.cache.Get(ctx, tagKey)
		if !value.IsNil() {
			var keyValue []interface{}
			//若是字符串
			if kStr, ok := value.Val().(string); ok {
				js, err := gjson.DecodeToJson(kStr)
				if err != nil {
					g.Log().Error(ctx, err)
					return
				}
				keyValue = gconv.SliceAny(js.Interface())
			} else {
				keyValue = gconv.SliceAny(value)
			}
			for _, v := range keyValue {
				if !reflect.DeepEqual(key, v) {
					tagValue = append(tagValue, v)
				}
			}
		}
		c.cache.Set(ctx, tagKey, tagValue, 0)
	}
}

// 获取带标签的键名
func (c *sGfCache) setTagKey(tag string) string {
	if tag != "" {
		tag = "tag_" + tag
	}
	return tag
}

// Set sets cache with <tagKey>-<value> pair, which is expired after <duration>.
// It does not expire if <duration> <= 0.
func (c *sGfCache) Set(ctx context.Context, key string, value interface{}, duration time.Duration, tag ...string) {
	if len(tag) > 0 && tag[0] != "" {
		mu := c.getTagLock(tag[0])
		mu.Lock()
		c.cacheTagKey(ctx, key, tag[0])
		mu.Unlock()
	}
	err := c.cache.Set(ctx, c.CachePrefix+key, value, duration)
	if err != nil {
		g.Log().Error(ctx, err)
	}
}

// SetIfNotExist sets cache with <tagKey>-<value> pair if <tagKey> does not exist in the cache,
// which is expired after <duration>. It does not expire if <duration> <= 0.
func (c *sGfCache) SetIfNotExist(ctx context.Context, key string, value interface{}, duration time.Duration, tag string) bool {
	if tag != "" {
		mu := c.getTagLock(tag)
		mu.Lock()
		c.cacheTagKey(ctx, key, tag)
		mu.Unlock()
	}
	v, _ := c.cache.SetIfNotExist(ctx, c.CachePrefix+key, value, duration)
	return v
}

// Get returns the value of <tagKey>.
// It returns nil if it does not exist or its value is nil.
func (c *sGfCache) Get(ctx context.Context, key string) *gvar.Var {
	v, err := c.cache.Get(ctx, c.CachePrefix+key)
	if err != nil {
		g.Log().Error(ctx, err)
	}
	return v
}

// GetOrSet returns the value of <tagKey>,
// or sets <tagKey>-<value> pair and returns <value> if <tagKey> does not exist in the cache.
// The tagKey-value pair expires after <duration>.
//
// It does not expire if <duration> <= 0.
func (c *sGfCache) GetOrSet(ctx context.Context, key string, value interface{}, duration time.Duration, tag string) *gvar.Var {
	if tag != "" {
		mu := c.getTagLock(tag)
		mu.Lock()
		c.cacheTagKey(ctx, key, tag)
		mu.Unlock()
	}
	v, _ := c.cache.GetOrSet(ctx, c.CachePrefix+key, value, duration)
	return v
}

// GetOrSetFunc returns the value of <tagKey>, or sets <tagKey> with result of function <f>
// and returns its result if <tagKey> does not exist in the cache. The tagKey-value pair expires
// after <duration>. It does not expire if <duration> <= 0.
func (c *sGfCache) GetOrSetFunc(ctx context.Context, key string, f gcache.Func, duration time.Duration, tag string) *gvar.Var {
	if tag != "" {
		mu := c.getTagLock(tag)
		mu.Lock()
		c.cacheTagKey(ctx, key, tag)
		mu.Unlock()
	}
	v, _ := c.cache.GetOrSetFunc(ctx, c.CachePrefix+key, f, duration)
	return v
}

// GetOrSetFuncLock returns the value of <tagKey>, or sets <tagKey> with result of function <f>
// and returns its result if <tagKey> does not exist in the cache. The tagKey-value pair expires
// after <duration>. It does not expire if <duration> <= 0.
//
// Note that the function <f> is executed within writing mutex lock.
func (c *sGfCache) GetOrSetFuncLock(ctx context.Context, key string, f gcache.Func, duration time.Duration, tag string) *gvar.Var {
	if tag != "" {
		mu := c.getTagLock(tag)
		mu.Lock()
		c.cacheTagKey(ctx, key, tag)
		mu.Unlock()
	}
	v, _ := c.cache.GetOrSetFuncLock(ctx, c.CachePrefix+key, f, duration)
	return v
}

// Contains returns true if <tagKey> exists in the cache, or else returns false.
func (c *sGfCache) Contains(ctx context.Context, key string) bool {
	v, _ := c.cache.Contains(ctx, c.CachePrefix+key)
	return v
}

// Remove deletes the <tagKey> in the cache, and returns its value.
func (c *sGfCache) Remove(ctx context.Context, key string) *gvar.Var {
	v, _ := c.cache.Remove(ctx, c.CachePrefix+key)
	return v
}

// Removes deletes <keys> in the cache.
func (c *sGfCache) Removes(ctx context.Context, keys []string) {
	keysWithPrefix := make([]interface{}, len(keys))
	for k, v := range keys {
		keysWithPrefix[k] = c.CachePrefix + v
	}
	c.cache.Remove(ctx, keysWithPrefix...)
}

// RemoveByTag deletes the <tag> in the cache, and returns its value.
func (c *sGfCache) RemoveByTag(ctx context.Context, tag string) {
	mu := c.getTagLock(tag)
	mu.Lock()
	defer mu.Unlock()
	tagKey := c.setTagKey(tag)
	//删除tagKey 对应的 key和值
	keys := c.Get(ctx, tagKey)
	if !keys.IsNil() {
		//如果是字符串
		if kStr, ok := keys.Val().(string); ok {
			js, err := gjson.DecodeToJson(kStr)
			if err != nil {
				g.Log().Error(ctx, err)
				return
			}
			ks := gconv.SliceStr(js.Interface())
			c.Removes(ctx, ks)
		} else {
			ks := gconv.SliceStr(keys.Val())
			c.Removes(ctx, ks)
		}
	}
	c.Remove(ctx, tagKey)
}

// RemoveByTags deletes <tags> in the cache.
func (c *sGfCache) RemoveByTags(ctx context.Context, tag []string) {
	for _, v := range tag {
		c.RemoveByTag(ctx, v)
	}
}

// Data returns a copy of all tagKey-value pairs in the cache as map type.
func (c *sGfCache) Data(ctx context.Context) map[interface{}]interface{} {
	v, _ := c.cache.Data(ctx)
	return v
}

// Keys returns all keys in the cache as slice.
func (c *sGfCache) Keys(ctx context.Context) []interface{} {
	v, _ := c.cache.Keys(ctx)
	return v
}

// KeyStrings returns all keys in the cache as string slice.
func (c *sGfCache) KeyStrings(ctx context.Context) []string {
	v, _ := c.cache.KeyStrings(ctx)
	return v
}

// Values returns all values in the cache as slice.
func (c *sGfCache) Values(ctx context.Context) []interface{} {
	v, _ := c.cache.Values(ctx)
	return v
}

// Size returns the size of the cache.
func (c *sGfCache) Size(ctx context.Context) int {
	v, _ := c.cache.Size(ctx)
	return v
}
