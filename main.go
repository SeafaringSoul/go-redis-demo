package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var ctx = context.Background()

func main() {
	// 1. redis
	rdb = redis.NewClient(&redis.Options{
		Addr:      "tight-yak-34859.upstash.io:6379",
		Password:  "AYgrAAIncDFkZGYxZDVlNjI3NzQ0NzkxOTQ5MmYzZDI1ZGQyNTMyMnAxMzQ4NTk",
		DB:        0,
		TLSConfig: &tls.Config{},
	})

	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Redis 连接失败: %v", err)
	}
	fmt.Printf("Redis 连接成功: %s\n\n", pong)

	stringDemo() // String
	hashDemo()   // Hash
	listDemo()   // List
	setDemo()    // Set
	zsetDemo()   // ZSet (有序集合)
}

// string ,hash,list, set,zset
// 计算，缓存，
func stringDemo() {
	fmt.Println("=== String 示例 ===")
	err := rdb.Set(ctx, "user:1:name", "root", 10*time.Second).Err()
	if err != nil {
		log.Printf("Set 失败: %v", err)
		return
	}
	// 获取值
	name, err := rdb.Get(ctx, "user:1:name").Result()
	if err != nil {
		log.Printf("Get 失败: %v", err)
		return
	}
	fmt.Printf("user:1:name = %s\n", name)

	// 计数器：自增
	rdb.Set(ctx, "page:views", 0, 0)  // 0 表示不过期
	rdb.Incr(ctx, "page:views")       // +1
	rdb.Incr(ctx, "page:views")       // +1
	rdb.IncrBy(ctx, "page:views", 10) // +10
	views, _ := rdb.Get(ctx, "page:views").Result()
	fmt.Printf("page:views = %s\n\n", views)
}

// ============ 2. Hash（存对象）============
// 场景：用户信息、商品详情（比 String 存 JSON 更灵活）
func hashDemo() {
	fmt.Println("=== Hash 示例 ===")

	// 存用户信息
	rdb.HSet(ctx, "user:1", map[string]interface{}{
		"name":  "张三",
		"email": "zhangsan@example.com",
		"age":   28,
	})

	// 获取单个字段
	name, _ := rdb.HGet(ctx, "user:1", "name").Result()
	fmt.Printf("user:1 name = %s\n", name)

	// 获取所有字段
	user, _ := rdb.HGetAll(ctx, "user:1").Result()
	fmt.Printf("user:1 = %v\n\n", user)
}

// ============ 3. List（队列）============
// 场景：消息队列、最新动态、排行榜
func listDemo() {
	fmt.Println("=== List 示例 ===")

	// 清空旧数据
	rdb.Del(ctx, "queue:tasks")

	// 从右边推入（入队）
	rdb.RPush(ctx, "queue:tasks", "task1", "task2", "task3")

	// 从左边弹出（出队）—— 先进先出
	task, _ := rdb.LPop(ctx, "queue:tasks").Result()
	fmt.Printf("处理任务: %s\n", task)

	// 查看剩余任务
	tasks, _ := rdb.LRange(ctx, "queue:tasks", 0, -1).Result()
	fmt.Printf("剩余任务: %v\n\n", tasks)
}

// ============ 4. Set（去重集合）============
// 场景：标签、好友列表、已读消息ID
func setDemo() {
	fmt.Println("=== Set 示例 ===")

	// 清空旧数据
	rdb.Del(ctx, "user:1:tags")

	// 添加标签（自动去重）
	rdb.SAdd(ctx, "user:1:tags", "golang", "web3", "backend", "golang")

	// 查看所有标签
	tags, _ := rdb.SMembers(ctx, "user:1:tags").Result()
	fmt.Printf("user:1 标签: %v\n", tags)

	// 检查是否存在
	exists, _ := rdb.SIsMember(ctx, "user:1:tags", "golang").Result()
	fmt.Printf("是否有 golang 标签: %v\n\n", exists)
}

// ============ 5. ZSet（有序集合）============
// 场景：排行榜、延迟队列、优先级队列
func zsetDemo() {
	fmt.Println("=== ZSet 示例 ===")

	// 清空旧数据
	rdb.Del(ctx, "rank:score")

	// 添加分数（score 用于排序）
	rdb.ZAdd(ctx, "rank:score",
		redis.Z{Score: 20, Member: "张三"},
		redis.Z{Score: 16, Member: "李四"},
		redis.Z{Score: 95, Member: "王五"},
	)
	// 获取排行榜（从高到低）
	rank, _ := rdb.ZRevRangeWithScores(ctx, "rank:score", 0, -1).Result()
	fmt.Println("排行榜（高到低）:")
	for i, z := range rank {

		fmt.Printf("  第%d名: %s, 分数: %.0f\n", i+1, z.Member, z.Score)
	}
}
