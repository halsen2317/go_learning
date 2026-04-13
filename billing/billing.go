package main

import (
	"fmt"
	"time"
)

const (
	Tier1Limit = 200
	Tier2Limit = 400
	Tier1Price = 0.5
	Tier2Price = 0.8
	Tier3Price = 1.2
	Version    = "1.0.0"
)

func init() {
	fmt.Println("计费规则版本号：", Version)
	now := time.Now()
	fmt.Println("系统初始化时间：", now.Format("2006-01-02 15:04:05"))
}

func main() {

}
