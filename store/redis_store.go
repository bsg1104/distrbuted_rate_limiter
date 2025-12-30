package store

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

const luaScript = `local key=KEYS[1]
local capacity=tonumber(ARGV[1])
local refill=tonumber(ARGV[2])
local now=tonumber(ARGV[3])
local requested=tonumber(ARGV[4])
local info=redis.call('HMGET', key, 'tokens', 'ts')
local tokens=tonumber(info[1]) or capacity
local ts=tonumber(info[2]) or now
local dt=(now - ts)/1000
if dt>0 then
 tokens = math.min(capacity, tokens + dt*refill)
 ts = now
end
local allowed=0
if tokens + 1e-9 >= requested then
 tokens = tokens - requested
 allowed=1
end
redis.call('HMSET', key, 'tokens', tokens, 'ts', ts)
redis.call('PEXPIRE', key, 3600000)
return {allowed, tokens}
`

type RedisStore struct {
	cli *redis.Client
	script *redis.Script
	stats StoreStats
}

func NewRedisStore(addr string) (*RedisStore, error) {
	cli := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := cli.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	rs := &RedisStore{cli: cli, script: redis.NewScript(luaScript)}
	return rs, nil
}

func (r *RedisStore) Acquire(key string, tokens int, capacity int, refillRate float64, now int64) (bool, float64, error) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	res, err := r.script.Run(ctx, r.cli, []string{key}, capacity, refillRate, now, tokens).Result()
	r.stats.LastOpLatency = time.Since(start)
	if err != nil {
		r.stats.Errors++
		return false, 0, err
	}
	arr, ok := res.([]interface{})
	if !ok || len(arr) < 2 {
		return false, 0, errors.New("unexpected redis script result")
	}
	allowed := arr[0].(int64) == 1
	tokensRemaining := 0.0
	switch v := arr[1].(type) {
	case string:
		// redis may return string
		_ = v
	case int64:
		tokensRemaining = float64(v)
	case float64:
		tokensRemaining = v
	}
	return allowed, tokensRemaining, nil
}

func (r *RedisStore) Close() error { return r.cli.Close() }

func (r *RedisStore) Stats() StoreStats { return r.stats }
