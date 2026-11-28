package main

import (
"context"
"fmt"
"time"

"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
client *redis.Client
}

func NewRateLimiter(addr string) *RateLimiter {
rdb := redis.NewClient(&redis.Options{
Addr:     addr,
PoolSize: 100,
})
return &RateLimiter{client: rdb}
}

var luaScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if tonumber(current) == 1 then
    redis.call("EXPIRE", KEYS[1], ARGV[1])
end
return current
`)

func (rl *RateLimiter) Allow(ctx context.Context, apiKey string, limit int) (bool, error) {
window := time.Now().Unix() / 60
key := fmt.Sprintf("rl:%s:%d", apiKey, window)
res, err := luaScript.Run(ctx, rl.client, []string{key}, 60).Int()
if err != nil {
return false, err
}
return res <= limit, nil
}
