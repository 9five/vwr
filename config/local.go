//go:build local
// +build local

package config

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

const (
	GinMode = "debug"
)

var (
	AllowOrigin       []string
	Rdb               *redis.Client
	WebsocketUpgrader websocket.Upgrader
)

func receiveDataFromEnv() map[string]string {
	// map[valueName]required
	envValueName := map[string]bool{
		"REDIS_URL": true,
	}

	result := make(map[string]string)
	for k, v := range envValueName {
		envValue, ok := os.LookupEnv(k)
		if !ok && v {
			panic(fmt.Sprintf("%s is missing", k))
		}
		result[k] = envValue
	}
	return result
}

func newRdb(env map[string]string) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     env["REDIS_URL"],
		Password: "",
		DB:       0,
	})
}

func newWebsocketUpgrader() websocket.Upgrader {
	return websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
}

func init() {
	AllowOrigin = []string{
		"http://localhost:8000",
		"http://localhost:3001",
	}

	env := receiveDataFromEnv()
	Rdb = newRdb(env)
	WebsocketUpgrader = newWebsocketUpgrader()
}
