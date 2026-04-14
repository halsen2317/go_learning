package main

import "testing"

func TestCalculateUsage(t *testing.T) {
	tests := []struct {
		name     string
		usage    float64
		expected float64
	}{
		{"第一档内: 100度", 100, 50.00},
		{"第一档边界: 200度", 200, 100.00},
		{"第二档内: 300度", 300, 180.00},
		{"第二档边界: 400度", 400, 260.00},
		{"第三档内: 450度", 450, 320.00},
		{"大电量: 1000度", 1000, 980.00},
		{"0度", 0, 0},
		{"负数用电量", -100, 0},
		{"负数边界", -0.01, 0},
	}

	// 遍历执行测试
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateUsage(tt.usage)
			// 浮点数比较，允许微小误差
			if result < tt.expected-0.0001 || result > tt.expected+0.0001 {
				t.Errorf("CalculateUsage(%.2f) = %.2f, 期望 %.2f",
					tt.usage, result, tt.expected)
			}
		})
	}
}

func TestApplyTimeFactor(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		timeStr  string
		expected float64
	}{
		{"高峰: 14:00", 100, "14:00", 110.00},
		{"高峰: 22:00(包含边界)", 100, "22:00", 110.00},
		{"低谷: 06:00", 100, "06:00", 80.00},
		{"低谷: 08:00(不包含边界)", 100, "08:00", 80.00},
		{"低谷: 23:00", 100, "23:00", 80.00},
		{"低谷: 00:00", 100, "00:00", 80.00},
		{"高峰: 08:01(高峰开始后)", 100, "08:01", 110.00},
		{"低谷: 07:59(高峰开始前)", 100, "07:59", 80.00},
		{"边界: 22:01(低谷开始后)", 100, "22:01", 80.00},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyTimeFactor(tt.price, tt.timeStr)
			if result < tt.expected-0.0001 || result > tt.expected+0.0001 {
				t.Errorf("ApplyTimeFactor(%.2f, %s) = %.2f, 期望 %.2f",
					tt.price, tt.timeStr, result, tt.expected)
			}
		})
	}
}

func TestApplyTimeFactorMultipleInvalid(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		timeStr  string
		expected float64
	}{
		{"空字符串", 100, "", 100},
		{"缺少冒号", 100, "1400", 100},
		{"只有小时", 100, "14:", 100},
		{"只有分钟", 100, ":30", 100},
		{"字母代替数字", 100, "ab:cd", 100},
		{"小时超出范围-25点", 100, "25:00", 100},
		{"小时超出范围-负数", 100, "-1:00", 100},
		{"分钟超出范围-61分", 100, "14:61", 100},
		{"分钟超出范围-负数", 100, "14:-1", 100},
		{"小时和分钟都超出", 100, "99:99", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ApplyTimeFactor(tt.price, tt.timeStr)
			if result != tt.expected {
				t.Errorf("ApplyTimeFactor(%.2f, %s) = %.2f, 期望 %.2f",
					tt.price, tt.timeStr, result, tt.expected)
			}
		})
	}
}

func TestGetTotalMinutes(t *testing.T) {
	tests := []struct {
		name     string
		timeStr  string
		expected int
		hasError bool
	}{
		// 正常情况
		{"正常格式-14:30", "14:30", 870, false},
		{"边界-00:00", "00:00", 0, false},
		{"边界-23:59", "23:59", 1439, false},
		{"无前导0小时", "8:05", 485, false},
		{"无前导0分钟", "14:5", 845, false},

		// 无效情况
		{"空字符串", "", 0, true},
		{"缺少冒号", "1430", 0, true},
		{"只有小时", "14:", 0, true},
		{"只有分钟", ":30", 0, true},
		{"小时超出范围-25", "25:00", 0, true},
		{"小时超出范围-负数", "-1:00", 0, true},
		{"分钟超出范围-61", "14:61", 0, true},
		{"分钟超出范围-负数", "14:-1", 0, true},
		{"两位数小时但超出", "99:00", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := getTotalMinutes(tt.timeStr)

			if tt.hasError && err == nil {
				t.Errorf("期望出错，但没有错误")
			}
			if !tt.hasError && err != nil {
				t.Errorf("不期望出错，但出错了: %v", err)
			}
			if !tt.hasError && result != tt.expected {
				t.Errorf("getTotalMinutes(%s) = %d, 期望 %d", tt.timeStr, result, tt.expected)
			}
		})
	}
}
