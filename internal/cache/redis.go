package cache

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/redis/go-redis/v9"
)

// TTL di default per ogni tipo di risorsa
const (
    TTLDefault      = 1 * time.Hour
    TTLIncantesimi  = 2 * time.Hour
    TTLMostri       = 2 * time.Hour
    TTLSpecie       = 24 * time.Hour
    TTLClassi       = 24 * time.Hour
    TTLCondizioni   = 24 * time.Hour
    TTLToken        = 1 * time.Hour
)

// Cache definisce l'interfaccia del layer di caching
type Cache interface {
    Get(ctx context.Context, key string) ([]byte, error)
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    DeleteByPrefix(ctx context.Context, prefix string) error
    Exists(ctx context.Context, key string) (bool, error)
}

type redisCache struct {
    client *redis.Client
}

func NewRedisCache(addr, password string, db int) (Cache, error) {
    client := redis.NewClient(&redis.Options{
        Addr:     addr,
        Password: password,
        DB:       db,
    })

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := client.Ping(ctx).Err(); err != nil {
        return nil, fmt.Errorf("NewRedisCache ping: %w", err)
    }

    return &redisCache{client: client}, nil
}

func (c *redisCache) Get(ctx context.Context, key string) ([]byte, error) {
    val, err := c.client.Get(ctx, key).Bytes()
    if err == redis.Nil {
        return nil, nil // cache miss — non è un errore
    }
    if err != nil {
        return nil, fmt.Errorf("cache.Get [%s]: %w", key, err)
    }
    return val, nil
}

func (c *redisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    data, err := json.Marshal(value)
    if err != nil {
        return fmt.Errorf("cache.Set marshal [%s]: %w", key, err)
    }

    if err := c.client.Set(ctx, key, data, ttl).Err(); err != nil {
        return fmt.Errorf("cache.Set [%s]: %w", key, err)
    }

    return nil
}

func (c *redisCache) Delete(ctx context.Context, key string) error {
    if err := c.client.Del(ctx, key).Err(); err != nil {
        return fmt.Errorf("cache.Delete [%s]: %w", key, err)
    }
    return nil
}

func (c *redisCache) DeleteByPrefix(ctx context.Context, prefix string) error {
    pattern := prefix + "*"
    iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()

    var keys []string
    for iter.Next(ctx) {
        keys = append(keys, iter.Val())
    }
    if err := iter.Err(); err != nil {
        return fmt.Errorf("cache.DeleteByPrefix scan [%s]: %w", prefix, err)
    }

    if len(keys) > 0 {
        if err := c.client.Del(ctx, keys...).Err(); err != nil {
            return fmt.Errorf("cache.DeleteByPrefix del [%s]: %w", prefix, err)
        }
    }

    return nil
}

func (c *redisCache) Exists(ctx context.Context, key string) (bool, error) {
    n, err := c.client.Exists(ctx, key).Result()
    if err != nil {
        return false, fmt.Errorf("cache.Exists [%s]: %w", key, err)
    }
    return n > 0, nil
}

// BuildKey costruisce una chiave cache coerente
// es: "quintaedizione:incantesimi:palla-di-fuoco-dnd-2024"
//     "quintaedizione:incantesimi:list:livello=3&scuola=Evocazione"
func BuildKey(resource string, parts ...string) string {
    key := "quintaedizione:" + resource
    for _, p := range parts {
        key += ":" + p
    }
    return key
}