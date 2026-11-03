package config

import "os"

// Config 表示服务启动所需的基础配置。
type Config struct {
	// Port 表示 HTTP 服务监听的端口或地址。
	Port string
	// MySQLDSN 表示连接 MySQL 所需的数据源配置串。
	MySQLDSN string
}

// Load 读取当前进程的基础运行配置。
func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}

	return Config{
		Port:     port,
		MySQLDSN: "root:12345678@tcp(127.0.0.1:3306)/maja?charset=utf8mb4&parseTime=True&loc=Local",
	}
}
