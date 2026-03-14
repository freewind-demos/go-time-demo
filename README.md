# Go 时间处理 Demo

## 简介

演示 Go 语言中的时间获取、解析、格式化和时区处理。

## 基本原理

time 包提供完整的时间功能。时区使用 Location 表示。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-time-demo
go run main.go
```

## 教程

### 获取当前时间

```go
now := time.Now()
fmt.Println(now.Format("2006-01-02 15:04:05"))
```

### 解析时间

```go
// 使用参考时间 "2006-01-02 15:04:05"
t, _ := time.Parse("2006-01-02", "2024-03-14")
```

### 时间运算

```go
later := now.Add(24 * time.Hour)
duration := later.Sub(now)
```

### 时区

```go
loc, _ := time.LoadLocation("Asia/Shanghai")
shanghai := now.In(loc)
```

### 定时器

```go
timer := time.NewTimer(1 * time.Second)
<-timer.C

ticker := time.NewTicker(100 * time.Millisecond)
```

### 要点

1. 格式化使用参考时间 2006-01-02 15:04:05
2. 时区用 LoadLocation
3. Duration 用于时间段
4. Timer/Ticker 用于定时任务
