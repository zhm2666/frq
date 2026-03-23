package locker

import (
	"context"
	"github.com/redis/go-redis/v9"
	"time"
	"tunnel/pkg/log"
)

type Locker interface {
	Lock(key string)
	Unlock(key string)
}

type redisLocker struct {
	client redis.UniversalClient
	ttl    time.Duration
}

func NewRedisLocker(client redis.UniversalClient, ttl time.Duration) Locker {
	return &redisLocker{
		client: client,
		ttl:    ttl,
	}
}

func (l *redisLocker) Lock(key string) {
	for {
		ok, err := l.client.SetNX(context.Background(), key, "", l.ttl).Result()
		if err != nil || !ok {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		break
	}
}
func (l *redisLocker) Unlock(key string) {
	err := l.client.Del(context.Background(), key).Err()
	if err != nil {
		log.Error(err)
	}
}
