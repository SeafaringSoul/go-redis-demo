package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var rdb1 *redis.Client
var ctx1 = context.Background()

// User 用户结构体
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	// 1. 连接 Redis
	rdb1 = redis.NewClient(&redis.Options{
		Addr:      "tight-yak-34859.upstash.io:6379",
		Password:  "AYgrAAIncDFkZGYxZDVlNjI3NzQ0NzkxOTQ5MmYzZDI1ZGQyNTMyMnAxMzQ4NTk",
		DB:        0,
		TLSConfig: &tls.Config{},
	})

	// 测试连接
	if _, err := rdb1.Ping(ctx1).Result(); err != nil {
		log.Fatalf("Redis 连接失败: %v", err)
	}
	log.Println("Redis 连接成功")

	// 2. 启动 Gin
	r := gin.Default()

	// 查询用户接口（带缓存）
	r.GET("/user/:id", GetUserHandler)

	// 清除缓存接口（用于测试）
	r.DELETE("/user/:id/cache", ClearCacheHandler)

	r.Run(":8085")
}

// GetUserHandler 查询用户（缓存策略：Cache Aside）
func GetUserHandler(c *gin.Context) {
	userID := c.Param("id")
	cacheKey := "user:" + userID

	// 1. 先查 Redis 缓存
	cached, err := rdb1.Get(ctx1, cacheKey).Result()
	if err == nil {
		// 缓存命中！直接返回
		log.Printf("✅ 缓存命中: %s", cacheKey)

		var user User
		json.Unmarshal([]byte(cached), &user)
		c.JSON(http.StatusOK, gin.H{
			"source": "redis",
			"data":   user,
		})
		return
	}

	// 2. 缓存没命中，查"数据库"（这里模拟）
	log.Printf("❌ 缓存未命中: %s，查询数据库...", cacheKey)
	user := queryFromDB(userID)

	// 3. 写入 Redis 缓存（过期时间 60 秒）
	userJSON, _ := json.Marshal(user)
	rdb1.Set(ctx1, cacheKey, userJSON, 60*time.Second)
	log.Printf("💾 写入缓存: %s", cacheKey)

	c.JSON(http.StatusOK, gin.H{
		"source": "mysql",
		"data":   user,
	})
}

// 模拟查数据库（实际项目这里查 MySQL）
func queryFromDB(userID string) User {
	// 模拟数据库查询耗时
	time.Sleep(10 * time.Second)

	return User{
		ID:    userID,
		Name:  "张三",
		Email: "zhangsan@example.com",
	}
}

// ClearCacheHandler 清除缓存（测试用） e poll
func ClearCacheHandler(c *gin.Context) {
	userID := c.Param("id")
	cacheKey := "user:" + userID

	rdb1.Del(ctx1, cacheKey)
	log.Printf("🗑️ 缓存已清除: %s", cacheKey)

	c.JSON(http.StatusOK, gin.H{"message": "缓存已清除"})
}

// redis  缓存穿透，击穿，雪崩。
