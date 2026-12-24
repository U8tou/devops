package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrLoginLocked = errors.New("account is locked")

type LoginLockedError struct {
	TTL time.Duration
}

func (e *LoginLockedError) Error() string {
	return fmt.Sprintf("%v, remaining %.0f seconds", ErrLoginLocked, e.TTL.Seconds())
}

func (e *LoginLockedError) Unwrap() error { return ErrLoginLocked }

type TryLoginResult struct {
	TryCount  int64
	MaxCount  int64
	Remaining int64
	IsLocked  bool
	LockTTL   time.Duration
}

const maxAccountLenForTryLogin = 256

func (m *AuthOpt) TryLogin(ctx context.Context, account string) (*TryLoginResult, error) {
	key, ok := m.tryLoginKey(account)
	if !ok {
		return &TryLoginResult{MaxCount: m.RetryCount}, errors.New("invalid account length")
	}
	lockDuration := time.Duration(m.retryTime) * time.Second

	result := &TryLoginResult{
		MaxCount: m.RetryCount,
	}

	if m.rds != nil {
		return m.tryLoginRedis(ctx, key, lockDuration, result)
	}
	return m.tryLoginCache(ctx, key, lockDuration, result)
}

func (m *AuthOpt) tryLoginRedis(ctx context.Context, key string, lockDuration time.Duration, result *TryLoginResult) (*TryLoginResult, error) {
	tryCount, err := m.rds.Get(ctx, key).Int64()
	if err == nil {
		if tryCount >= m.RetryCount {
			ttl, _ := m.rds.TTL(ctx, key).Result()
			result.TryCount = tryCount
			result.IsLocked = true
			result.LockTTL = ttl
			result.Remaining = 0
			return result, &LoginLockedError{TTL: ttl}
		}
	} else if err != redis.Nil {
		return result, err
	}

	tryCount, err = m.rds.Incr(ctx, key).Result()
	if err != nil {
		return result, err
	}
	if tryCount == 1 {
		_ = m.rds.Expire(ctx, key, lockDuration).Err()
	}

	result.TryCount = tryCount
	result.Remaining = m.RetryCount - tryCount
	if result.Remaining < 0 {
		result.Remaining = 0
	}

	if tryCount >= m.RetryCount {
		_ = m.rds.Expire(ctx, key, lockDuration).Err()
		ttl, _ := m.rds.TTL(ctx, key).Result()
		result.IsLocked = true
		result.LockTTL = ttl
		return result, &LoginLockedError{TTL: ttl}
	}
	return result, nil
}

func (m *AuthOpt) tryLoginCache(ctx context.Context, key string, lockDuration time.Duration, result *TryLoginResult) (*TryLoginResult, error) {
	_ = ctx
	now := time.Now()

	val, expireAt, has := m.cac.GetWithExpiration(key)
	var tryCount int64

	if has {
		if c, ok := val.(int64); ok {
			tryCount = c
		}
		if tryCount >= m.RetryCount {
			ttl := time.Until(expireAt)
			if ttl < 0 {
				ttl = 0
			}
			result.TryCount = tryCount
			result.IsLocked = true
			result.LockTTL = ttl
			result.Remaining = 0
			return result, &LoginLockedError{TTL: ttl}
		}
	}

	tryCount++

	var ttl time.Duration
	if has && !expireAt.IsZero() {
		ttl = expireAt.Sub(now)
		if ttl < 0 {
			ttl = lockDuration
		}
	} else {
		ttl = lockDuration
	}

	m.cac.Set(key, tryCount, ttl)

	result.TryCount = tryCount
	result.Remaining = m.RetryCount - tryCount
	if result.Remaining < 0 {
		result.Remaining = 0
	}

	if tryCount >= m.RetryCount {
		m.cac.Set(key, tryCount, lockDuration)
		result.IsLocked = true
		result.LockTTL = lockDuration
		return result, &LoginLockedError{TTL: lockDuration}
	}
	return result, nil
}

func (m *AuthOpt) IsLoginLocked(ctx context.Context, account string) (bool, time.Duration) {
	key, ok := m.tryLoginKey(account)
	if !ok {
		return false, 0
	}

	if m.rds != nil {
		tryCount, err := m.rds.Get(ctx, key).Int64()
		if err != nil {
			return false, 0
		}
		if tryCount >= m.RetryCount {
			ttl, _ := m.rds.TTL(ctx, key).Result()
			return true, ttl
		}
		return false, 0
	}

	val, expireAt, has := m.cac.GetWithExpiration(key)
	if !has {
		return false, 0
	}
	tryCount, _ := val.(int64)
	if tryCount >= m.RetryCount {
		return true, time.Until(expireAt)
	}
	return false, 0
}

func (m *AuthOpt) GetTryCount(ctx context.Context, account string) int64 {
	key, ok := m.tryLoginKey(account)
	if !ok {
		return 0
	}

	if m.rds != nil {
		count, err := m.rds.Get(ctx, key).Int64()
		if err != nil {
			return 0
		}
		return count
	}

	val, has := m.cac.Get(key)
	if !has {
		return 0
	}
	count, _ := val.(int64)
	return count
}

func (m *AuthOpt) GetRemainingTries(ctx context.Context, account string) int64 {
	count := m.GetTryCount(ctx, account)
	remaining := m.RetryCount - count
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (m *AuthOpt) TryClean(ctx context.Context, account string) error {
	key, ok := m.tryLoginKey(account)
	if !ok {
		return nil
	}
	if m.rds != nil {
		return m.rds.Del(ctx, key).Err()
	}
	m.cac.Delete(key)
	return nil
}

func (m *AuthOpt) UnlockAccount(ctx context.Context, account string) error {
	return m.TryClean(ctx, account)
}

func (m *AuthOpt) LockAccount(ctx context.Context, account string, duration time.Duration) error {
	key, ok := m.tryLoginKey(account)
	if !ok {
		return errors.New("invalid account length")
	}
	if duration <= 0 {
		duration = time.Duration(m.retryTime) * time.Second
	}

	if m.rds != nil {
		pipe := m.rds.Pipeline()
		pipe.Set(ctx, key, m.RetryCount, duration)
		_, err := pipe.Exec(ctx)
		return err
	}

	m.cac.Set(key, m.RetryCount, duration)
	return nil
}

func (m *AuthOpt) tryLoginKey(account string) (string, bool) {
	account = strings.ToLower(strings.TrimSpace(account))
	if len(account) == 0 || len(account) > maxAccountLenForTryLogin {
		return "", false
	}
	sum := sha256.Sum256([]byte(account))
	return m.keyPrefix + ":tryLogin:" + hex.EncodeToString(sum[:]), true
}
