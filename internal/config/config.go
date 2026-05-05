package config

import "os"

// Config 表示服务启动所需的基础配置。
type Config struct {
    Port     string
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
        MySQLDSN: os.Getenv("MAJA_MYSQL_DSN"),
    }
}
