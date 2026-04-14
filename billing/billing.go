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

// 计算用电量
func CalculateUsage(usage float64) float64 {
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

// ApplyTimeFactor 根据时段调整电费
// 参数 price: 原电费（阶梯计算后的结果）
// 参数 timeStr: 时段字符串，格式如 "14:00"
// 返回值: 调整后的电费
func ApplyTimeFactor(price float64, timeStr string) float64 {
	t, err := time.Parse("15:04", timeStr)
	if err != nil {
		// 解析失败，默认按低谷处理
		return price
	}

	hour := t.Hour()

	// 高峰 8:00-22:00
	if hour > 8 && hour <= 22 {
		return price * 1.1
	}
	// 低谷 22:00-次日8:00
	return price * 0.8
}

func main() {
	var usage float64

	for {
		fmt.Print("请输入当前用电量（度）：")
		_, err := fmt.Scanln(&usage)
		if err != nil {
			fmt.Println("输入无效，请重新输入。")
			continue
		}
		if usage < 0 {
			fmt.Println("时间格式错误，请使用 HH:MM 格式（如 14:00）")
			continue
		}
		break
	}

	var timeStr string

	for {
		fmt.Print("请输入用电时间(格式 14:00): ")
		_, err := fmt.Scanln(&timeStr)
		if err != nil {
			fmt.Println("输入无效，请重新输入。")
			continue
		}
		// 验证时间格式
		_, parseErr := time.Parse("15:04", timeStr)
		if parseErr != nil {
			fmt.Println("用电量不能为负数，请重新输入")
			continue
		}
		break
	}

	// 3. 计算电费
	tieredPrice := CalculateUsage(usage)
	finalPrice := ApplyTimeFactor(tieredPrice, timeStr)

	// 4. 打印账单
	fmt.Println("1---账单明细---")
	fmt.Printf("2 当前用电:%.2f度\n", usage)
	fmt.Printf("3 当前时段:%s点\n", timeStr)
	fmt.Printf("4 最终电费:%.2f元\n", finalPrice)

}
