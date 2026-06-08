package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/der-api/internal/config"
	"github.com/redis/go-redis/v9"
)

const (
	deviceTTL    = 24 * time.Hour
	StreamMaxLen = int64(200_000)
)

// dataClassSuffix maps data_class → stream key suffix (without prefix)
var dataClassSuffix = map[string]string{
	"MMXU":   "stream:mmxu",
	"MSQI":   "stream:msqi",
	"MHAN":   "stream:mhan",
	"ENERGY": "stream:energy",
	"MMET":   "stream:mmet",
	"XCBR":   "stream:xcbr",
	"DPST":   "stream:dpst",
}

// streamSuffix lists all stream suffixes in order (for worker startup)
var streamSuffix = []string{
	"stream:mmxu", "stream:msqi", "stream:mhan",
	"stream:energy", "stream:mmet",
	"stream:xcbr", "stream:dpst",
}

type Client struct {
	rdb    *redis.Client
	prefix string // e.g. "der" → keys become "der:device:xxx", "der:stream:mmxu"
}

func New(cfg config.RedisConfig) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Username: cfg.User,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping %s:%d: %w", cfg.Host, cfg.Port, err)
	}
	return &Client{rdb: rdb, prefix: cfg.Prefix}, nil
}

func (c *Client) Close() error { return c.rdb.Close() }

// key builds a namespaced key: "<prefix>:<suffix>"
func (c *Client) key(suffix string) string {
	return c.prefix + ":" + suffix
}

// streamKey returns the full stream key for a data_class.
// Returns ("", false) if the data_class is unknown.
func (c *Client) streamKey(dataClass string) (string, bool) {
	suffix, ok := dataClassSuffix[dataClass]
	if !ok {
		return "", false
	}
	return c.key(suffix), true
}

// AllStreamKeys returns all stream keys with this client's prefix.
func (c *Client) AllStreamKeys() []string {
	keys := make([]string, len(streamSuffix))
	for i, s := range streamSuffix {
		keys[i] = c.key(s)
	}
	return keys
}

// DeviceKnown returns true if this device_id has been registered recently (cache hit).
func (c *Client) DeviceKnown(ctx context.Context, deviceID string) bool {
	n, _ := c.rdb.Exists(ctx, c.key("device:"+deviceID)).Result()
	return n > 0
}

// TouchDevice refreshes the device's TTL in the cache.
func (c *Client) TouchDevice(ctx context.Context, deviceID string) {
	c.rdb.Set(ctx, c.key("device:"+deviceID), "1", deviceTTL)
}

// Publish serialises payload and appends it to the stream for dataClass.
func (c *Client) Publish(ctx context.Context, dataClass string, payload any) error {
	stream, ok := c.streamKey(dataClass)
	if !ok {
		return fmt.Errorf("unknown data_class: %s", dataClass)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	return c.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		MaxLen: StreamMaxLen,
		Approx: true,
		Values: map[string]any{"d": string(data)},
	}).Err()
}

// EnsureGroup creates the consumer group for the stream (idempotent).
func (c *Client) EnsureGroup(ctx context.Context, stream, group string) error {
	err := c.rdb.XGroupCreateMkStream(ctx, stream, group, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}
	return nil
}

// Read reads up to count new messages for the consumer (non-blocking).
func (c *Client) Read(ctx context.Context, stream, group, consumer string, count int64) ([]redis.XMessage, error) {
	res, err := c.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    group,
		Consumer: consumer,
		Streams:  []string{stream, ">"},
		Count:    count,
		Block:    0,
	}).Result()
	if err != nil && err != redis.Nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, nil
	}
	return res[0].Messages, nil
}

// Ack acknowledges processed message IDs.
func (c *Client) Ack(ctx context.Context, stream, group string, ids ...string) {
	c.rdb.XAck(ctx, stream, group, ids...)
}
