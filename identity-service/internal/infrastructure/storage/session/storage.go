package session

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
	"github.com/redis/go-redis/v9"
)

const (
	sessionPrefix   = "identity:session:"
	userPrefix      = "identity:user_sessions:"
	blacklistPrefix = "identity:blacklist:"
)

type Storage struct {
	rdb *redis.Client
}

func NewStorage(rdb *redis.Client) *Storage { return &Storage{rdb: rdb} }

// One Redis operation creates a complete session and enforces the per-user limit.
// Missing members can remain in the index after independent session expirations.
var createSession = redis.NewScript(`
local index, session = KEYS[1], KEYS[2]
local ids = redis.call('ZRANGE', index, 0, -1)
local live = {}
for _, id in ipairs(ids) do
    if redis.call('EXISTS', ARGV[1] .. id) == 1 then
        table.insert(live, id)
    else
        redis.call('ZREM', index, id)
    end
end
for n = 1, #live - tonumber(ARGV[9]) + 1 do
    redis.call('DEL', ARGV[1] .. live[n])
    redis.call('ZREM', index, live[n])
end
redis.call('HSET', session,
    'user_id', ARGV[3], 'fingerprint_hash', ARGV[4], 'ip_address', ARGV[5],
    'user_agent', ARGV[6], 'created_at', ARGV[7], 'last_seen_at', ARGV[7],
    'expires_at', ARGV[8], 'current', ARGV[10])
redis.call('PEXPIREAT', session, ARGV[8])
redis.call('ZADD', index, ARGV[7], ARGV[2])
local expiry = redis.call('PEXPIRETIME', index)
if expiry < tonumber(ARGV[8]) then
    redis.call('PEXPIREAT', index, ARGV[8])
end
return 1
`)

func (s *Storage) Create(ctx context.Context, session *entity.Session, refreshHash string, limit int) error {
	return createSession.Run(ctx, s.rdb,
		[]string{userPrefix + session.UserID, sessionPrefix + session.ID},
		sessionPrefix, session.ID, session.UserID, session.FingerprintHash,
		session.IPAddress, session.UserAgent, session.CreatedAt.UnixMilli(),
		session.ExpiresAt.UnixMilli(), limit, refreshHash,
	).Err()
}

func (s *Storage) Get(ctx context.Context, id string) (*entity.Session, error) {
	data, err := s.rdb.HGetAll(ctx, sessionPrefix+id).Result()
	if err != nil {
		return nil, fmt.Errorf("read session: %w", err)
	}
	if len(data) == 0 {
		return nil, terror.NewNotFoundErr("session not found", nil)
	}
	return &entity.Session{
		ID: id, UserID: data["user_id"], Status: entity.SessionStatusActive,
		FingerprintHash: data["fingerprint_hash"], IPAddress: data["ip_address"], UserAgent: data["user_agent"],
		CreatedAt: parseTime(data["created_at"]), LastSeenAt: parseTime(data["last_seen_at"]), ExpiresAt: parseTime(data["expires_at"]),
	}, nil
}

func parseTime(value string) time.Time {
	ms, _ := strconv.ParseInt(value, 10, 64)
	return time.UnixMilli(ms).UTC()
}

func (s *Storage) GetByUserID(ctx context.Context, userID string) ([]*entity.Session, error) {
	ids, err := s.rdb.ZRange(ctx, userPrefix+userID, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	result := make([]*entity.Session, 0, len(ids))
	for _, id := range ids {
		session, err := s.Get(ctx, id)
		if terror.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if session.UserID == userID && session.IsActive() {
			result = append(result, session)
		}
	}
	return result, nil
}

var revokeSession = redis.NewScript(`
if redis.call('HGET', KEYS[1], 'user_id') == ARGV[1] then
    redis.call('DEL', KEYS[1])
    redis.call('ZREM', KEYS[2], ARGV[2])
    return 1
end
return 0
`)

func (s *Storage) Revoke(ctx context.Context, sessionID, userID string) error {
	return revokeSession.Run(ctx, s.rdb, []string{sessionPrefix + sessionID, userPrefix + userID}, userID, sessionID).Err()
}

var revokeAll = redis.NewScript(`
local ids = redis.call('ZRANGE', KEYS[1], 0, -1)
for _, id in ipairs(ids) do
    redis.call('DEL', ARGV[1] .. id)
end
redis.call('DEL', KEYS[1])
return 1
`)

func (s *Storage) RevokeAllByUserID(ctx context.Context, userID string) error {
	return revokeAll.Run(ctx, s.rdb, []string{userPrefix + userID}, sessionPrefix).Err()
}

// The grace retry changes only the current hash. It leaves the original
// previous hash and its deadline intact, matching the original Auth flow.
var rotateRefresh = redis.NewScript(`
local session = KEYS[1]
local current = redis.call('HGET', session, 'current')
if not current then
    return 'missing'
end
if redis.call('HGET', session, 'fingerprint_hash') ~= ARGV[2] then
    return 'fingerprint'
end
local clock = redis.call('TIME')
local now = tonumber(clock[1]) * 1000 + math.floor(tonumber(clock[2]) / 1000)
if current == ARGV[3] then
    redis.call('HSET', session, 'prev', current, 'prev_expires_at', now + tonumber(ARGV[5]))
elseif redis.call('HGET', session, 'prev') ~= ARGV[3]
    or tonumber(redis.call('HGET', session, 'prev_expires_at') or '0') <= now then
    redis.call('DEL', session)
    redis.call('ZREM', KEYS[2], ARGV[1])
    return 'reuse'
end
redis.call('HSET', session, 'current', ARGV[4], 'last_seen_at', now)
return 'ok'
`)

func (s *Storage) RotateRefresh(ctx context.Context, session *entity.Session, fingerprint, incoming, next string, grace time.Duration) error {
	status, err := rotateRefresh.Run(ctx, s.rdb,
		[]string{sessionPrefix + session.ID, userPrefix + session.UserID},
		session.ID, fingerprint, incoming, next, grace.Milliseconds(),
	).Text()
	if err != nil {
		return fmt.Errorf("rotate refresh state: %w", err)
	}
	switch status {
	case "ok":
		return nil
	case "missing":
		return terror.NewNotFoundErr("session not found", nil)
	case "fingerprint":
		return terror.NewUnauthorizedErr("fingerprint mismatch", nil)
	case "reuse":
		return terror.NewUnauthorizedErr("token reuse detected", nil)
	default:
		return fmt.Errorf("unexpected refresh state: %q", status)
	}
}

func (s *Storage) BlacklistAccessToken(ctx context.Context, jti string, ttl int64) error {
	return s.rdb.Set(ctx, blacklistPrefix+jti, "1", time.Duration(ttl)*time.Second).Err()
}

func (s *Storage) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	exists, err := s.rdb.Exists(ctx, blacklistPrefix+jti).Result()
	return exists > 0, err
}
