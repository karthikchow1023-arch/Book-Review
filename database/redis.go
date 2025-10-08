package database

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client
var Ctx = context.Background()

func ConnectRedis() {
	Rdb = redis.NewClient(&redis.Options{
		Addr:     "redis-13359.c82.us-east-1-2.ec2.redns.redis-cloud.com:13359",
		Password: "QfAV7yo4trr42O8xtM04hjkwePQL3B6r",
		DB:       0,
	})

	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("✅ Connected to Redis successfully!")
}
