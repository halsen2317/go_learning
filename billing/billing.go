package main

import (
	"fmt"
	"time"
)

const (
	Tier1Limit = 200.00
	Tier2Limit = 400.00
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

func Calculate(usage float64) float64 {
	var total float64 = 0
	remaining := usage

	// 第一档
	if remaining > 0 {
		tier1Usage := remaining
		if tier1Usage > Tier1Limit {
			tier1Usage = Tier1Limit
		}
		total += tier1Usage * Tier1Price
		remaining -= tier1Usage
	}

	// 第二档
	if remaining > 0 {
		tier2Limit := Tier2Limit - Tier1Limit
		tier2Usage := remaining
		if tier2Usage > tier2Limit {
			tier2Usage = tier2Limit
		}
		total += tier2Usage * Tier2Price
		remaining -= tier2Usage
	}

	// 第三档
	if remaining > 0 {
		total += remaining * Tier3Price
	}

	return total
}

func main() {

}
