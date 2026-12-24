package notify

import (
	"context"
	"crypto/subtle"
	"sync"
	"time"

	"github.com/patrickmn/go-cache"
	"github.com/redis/go-redis/v9"
)

type codeStore struct {
	prefix string
	rds    *redis.Client
	mu     sync.Mutex
	local  *cache.Cache
}

func newCodeStore(prefix string, client *redis.Client) *codeStore {
	s := &codeStore{prefix: prefix + ":notify:", rds: client}
	if client == nil {
		s.local = cache.New(Lifetime, time.Minute)
	}
	return s
}

const maxPerHour = 20

// 在同一原子操作内执行接收地址冷却和 IP 小时限额。
var reserveScript = redis.NewScript(`
 if redis.call("EXISTS",KEYS[1])==1 then return 0 end
 if tonumber(redis.call("GET",KEYS[2]) or 0)>=tonumber(ARGV[2]) then return 0 end
 if redis.call("INCR",KEYS[2])==1 then redis.call("EXPIRE",KEYS[2],3600) end
 redis.call("SET",KEYS[1],1,"EX",ARGV[1])
 return 1`)

func (s *codeStore) reserve(ctx context.Context, recipient, ip string) error {
	target := s.prefix + "cooldown:" + recipient
	source := s.prefix + "ip:" + ip
	if s.rds != nil {
		ok, err := reserveScript.Run(ctx, s.rds, []string{target, source}, int(Cooldown.Seconds()), maxPerHour).Int()
		if err != nil {
			return ErrUnavailable
		}
		if ok == 0 {
			return ErrLimited
		}
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.local.Get(target); found {
		return ErrLimited
	}
	if value, found := s.local.Get(source); found {
		if value.(int) >= maxPerHour {
			return ErrLimited
		}
		if err := s.local.Increment(source, 1); err != nil {
			return ErrLimited
		}
	} else {
		s.local.Set(source, 1, time.Hour)
	}
	s.local.Set(target, true, Cooldown)
	return nil
}

type entry struct {
	hash     string
	attempts int
}

var putScript = redis.NewScript(`
 redis.call("HSET",KEYS[1],"hash",ARGV[1],"attempts",0)
 return redis.call("EXPIRE",KEYS[1],ARGV[2])`)

func (s *codeStore) put(ctx context.Context, key, hash string) error {
	key = s.prefix + "code:" + key
	if s.rds != nil {
		if err := putScript.Run(ctx, s.rds, []string{key}, hash, int(Lifetime.Seconds())).Err(); err != nil {
			return ErrUnavailable
		}
	} else {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.local.Set(key, &entry{hash: hash}, Lifetime)
	}
	return nil
}

var consumeScript = redis.NewScript(`
 local h=redis.call("HGET",KEYS[1],"hash")
 if not h then return 0 end
 if h==ARGV[1] then redis.call("DEL",KEYS[1]); return 1 end
 if redis.call("HINCRBY",KEYS[1],"attempts",1)>=tonumber(ARGV[2]) then redis.call("DEL",KEYS[1]) end
 return 0`)

func (s *codeStore) consume(ctx context.Context, key, hash string) error {
	key = s.prefix + "code:" + key
	if s.rds != nil {
		ok, err := consumeScript.Run(ctx, s.rds, []string{key}, hash, maxAttempts).Int()
		if err != nil {
			return ErrUnavailable
		}
		if ok == 0 {
			return ErrInvalid
		}
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, found := s.local.Get(key)
	if !found {
		return ErrInvalid
	}
	item := value.(*entry)
	if subtle.ConstantTimeCompare([]byte(hash), []byte(item.hash)) == 1 {
		s.local.Delete(key)
		return nil
	}
	item.attempts++
	if item.attempts >= maxAttempts {
		s.local.Delete(key)
	}
	return ErrInvalid
}
