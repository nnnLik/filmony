package globalhead

import (
	"context"
	"strconv"
	"sync"

	platformredis "github.com/filmony/filmony/backend-go/internal/platform/redis"
)

const RedisKey = "filmony:feed:global:head"

// Broker tracks the global feed head version (Redis INCR/PUBLISH when available).
type Broker struct {
	redis *platformredis.Client

	mu      sync.Mutex
	version int
	subs    map[chan int]struct{}
}

// New creates a feed-head broker. When redis is nil, versions are in-process only.
func New(redis *platformredis.Client) *Broker {
	return &Broker{
		redis: redis,
		subs:  make(map[chan int]struct{}),
	}
}

// Current returns the latest head version.
func (b *Broker) Current(ctx context.Context) int {
	if b.redis != nil {
		v, err := b.redis.Get(ctx, RedisKey).Int()
		if err == nil {
			return v
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.version
}

// Bump increments the head version and notifies subscribers.
func (b *Broker) Bump(ctx context.Context) int {
	if b.redis != nil {
		v, err := b.redis.Incr(ctx, RedisKey).Result()
		if err == nil {
			ver := int(v)
			_ = b.redis.Publish(ctx, RedisKey, strconv.Itoa(ver)).Err()
			b.localNotify(ver)
			return ver
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.version++
	v := b.version
	for ch := range b.subs {
		notify(ch, v)
	}
	return v
}

// Subscribe returns a channel of version updates, the current version, and an unsubscribe func.
func (b *Broker) Subscribe(ctx context.Context) (<-chan int, int, func()) {
	ch := make(chan int, 32)
	init := b.Current(ctx)

	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()

	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			b.mu.Lock()
			delete(b.subs, ch)
			b.mu.Unlock()
			close(ch)
		})
	}

	if b.redis != nil {
		go b.redisSubscribe(ctx, ch, stop)
	}

	return ch, init, stop
}

func (b *Broker) redisSubscribe(ctx context.Context, ch chan int, stop func()) {
	defer stop()
	pubsub := b.redis.Subscribe(ctx, RedisKey)
	defer func() {
		_ = pubsub.Close()
	}()
	for {
		msg, err := pubsub.ReceiveMessage(ctx)
		if err != nil {
			return
		}
		if n, err := strconv.Atoi(msg.Payload); err == nil {
			notify(ch, n)
		}
	}
}

func (b *Broker) localNotify(v int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		notify(ch, v)
	}
}

func notify(ch chan int, v int) {
	select {
	case ch <- v:
	default:
	}
}

// ResetForIntegrationTests clears Redis key and in-process feed-head state.
func (b *Broker) ResetForIntegrationTests(ctx context.Context) {
	if b.redis != nil {
		_ = b.redis.Del(ctx, RedisKey).Err()
	}
	b.ResetForTests()
}

// ResetForTests clears in-process state (does not touch Redis).
func (b *Broker) ResetForTests() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.version = 0
	for ch := range b.subs {
		close(ch)
	}
	b.subs = make(map[chan int]struct{})
}
