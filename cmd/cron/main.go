package main

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	c := cron.New(cron.WithSeconds())

	c.AddFunc("*/5 * * * * *", func() {
		fmt.Println("任務執行時間：", time.Now().Format("2006-01-02 15:04:05"))
	})

	c.Start()

	select {}
}
