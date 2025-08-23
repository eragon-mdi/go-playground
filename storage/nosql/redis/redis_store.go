package redisstore

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Storage = *redis.Client

type storage struct {
	s   Storage
	on  sync.Once
	err error
}

var store = &storage{}

func Conn(ctx context.Context, cfg cfgStorage, timeout time.Duration) (Storage, error) {
	store.on.Do(func() {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		store.s, store.err = conn(ctx, cfg)
	})

	if store.err != nil {
		return nil, store.err
	}

	return store.s, nil
}

func conn(ctx context.Context, cfg cfgStorage) (Storage, error) {
	conn := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host(), cfg.Port()),
		Password: cfg.Password(),
		DB:       cfg.DBNumber(),
	})

	if err := conn.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return conn, nil
}

type cfgStorage interface {
	Host() string
	Port() string
	Password() string
	DBNumber() int
}
