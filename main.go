package main

import (
	"fmt"
	"time"
)

// 演示 Go 语言的时间处理

func main() {
	// ========== 获取当前时间 ==========
	fmt.Println("=== 获取当前时间 ===")

	now := time.Now()
	fmt.Printf("当前时间: %v\n", now)
	fmt.Printf("格式化: %s\n", now.Format("2006-01-02 15:04:05"))
	fmt.Printf("Unix 时间戳: %d\n", now.Unix())
	fmt.Printf("纳秒时间戳: %d\n", now.UnixNano())

	// ========== 时间戳转换 ==========
	fmt.Println("\n=== 时间戳转换 ===")

	// Unix 转时间
	timestamp := now.Unix()
	t := time.Unix(timestamp, 0)
	fmt.Printf("时间戳 %d -> %v\n", timestamp, t)

	// ========== 时间解析 ==========
	fmt.Println("\n=== 时间解析 ===")

	// 解析字符串
	// 注意：Go 使用 "2006-01-02 15:04:05" 作为参考时间
	layout := "2006-01-02 15:04:05"
	strTime := "2024-03-14 10:30:00"

	parsed, err := time.Parse(layout, strTime)
	if err != nil {
		fmt.Printf("解析失败: %v\n", err)
	} else {
		fmt.Printf("解析结果: %v\n", parsed)
	}

	// 自动解析（使用 RFC3339）
	rfcTime := "2024-03-14T10:30:00Z"
	parsedRFC, _ := time.Parse(time.RFC3339, rfcTime)
	fmt.Printf("RFC3339: %v\n", parsedRFC)

	// ========== 时间运算 ==========
	fmt.Println("\n=== 时间运算 ===")

	// 加减时间
	later := now.Add(24 * time.Hour) // 加一天
	fmt.Printf("加一天: %v\n", later)

	earlier := now.Add(-1 * time.Hour) // 减一小时
	fmt.Printf("减一小时: %v\n", earlier)

	// Duration
	duration := later.Sub(now)
	fmt.Printf("时间差: %v\n", duration)

	// ========== 时区 ==========
	fmt.Println("\n=== 时区 ===")

	// 获取时区
	loc, _ := time.LoadLocation("Asia/Shanghai")
	shanghaiTime := now.In(loc)
	fmt.Printf("上海时间: %v\n", shanghaiTime)

	// UTC 时间
	utcTime := now.UTC()
	fmt.Printf("UTC 时间: %v\n", utcTime)

	// 转换时区
	unixTime := now.Unix()
	localTime := time.Unix(unixTime, 0).In(loc)
	fmt.Printf("本地时间: %v\n", localTime)

	// ========== 时间比较 ==========
	fmt.Println("\n=== 时间比较 ===")

	t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)

	fmt.Printf("t1 < t2: %v\n", t1.Before(t2))
	fmt.Printf("t1 > t2: %v\n", t1.After(t2))
	fmt.Printf("t1 == t2: %v\n", t1.Equal(t2))

	// ========== 格式化 ==========
	fmt.Println("\n=== 格式化 ===")

	// 常用格式
	fmt.Printf("Date: %s\n", now.Format("2006-01-02"))
	fmt.Printf("Time: %s\n", now.Format("15:04:05"))
	fmt.Printf("Full: %s\n", now.Format("2006-01-02 15:04:05"))
	fmt.Printf("Month: %s\n", now.Format("January"))
	fmt.Printf("Short Month: %s\n", now.Format("Jan"))

	// 星期几
	fmt.Printf("Weekday: %s\n", now.Weekday())

	// ========== 定时器和 ticker ==========
	fmt.Println("\n=== 定时器 ===")

	// 一次性定时器
	timer := time.NewTimer(100 * time.Millisecond)
	<-timer.C
	fmt.Println("定时器触发")

	// 重复定时器
	ticker := time.NewTicker(100 * time.Millisecond)
	for i := 0; i < 3; i++ {
		<-ticker.C
		fmt.Printf("Tick %d\n", i+1)
	}
	ticker.Stop()

	// ========== 性能计时 ==========
	fmt.Println("\n=== 性能计时 ===")

	start := time.Now()
	// 模拟一些操作
	for i := 0; i < 1000; i++ {
		_ = i * i
	}
	elapsed := time.Since(start)
	fmt.Printf("操作耗时: %v\n", elapsed)

	// ========== 日期组件 ==========
	fmt.Println("\n=== 日期组件 ===")

	fmt.Printf("年: %d\n", now.Year())
	fmt.Printf("月: %d (%s)\n", now.Month(), now.Month())
	fmt.Printf("日: %d\n", now.Day())
	fmt.Printf("小时: %d\n", now.Hour())
	fmt.Printf("分钟: %d\n", now.Minute())
	fmt.Printf("秒: %d\n", now.Second())
	fmt.Printf("纳秒: %d\n", now.Nanosecond())

	// 日期
	date := time.Date(2024, 3, 14, 0, 0, 0, 0, time.UTC)
	fmt.Printf("创建日期: %v\n", date)
}
