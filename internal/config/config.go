package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Config 表示服务启动所需的基础配置。
type Config struct {
	// Port 表示 HTTP 服务监听的端口或地址。
	Port string
	// MySQLDSN 表示连接 MySQL 所需的数据源配置串。
	MySQLDSN string
}

// Load 读取 .env 和进程环境变量。已存在的环境变量优先于 .env。
func Load() Config {
	loadDotEnv()

	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}

	return Config{
		Port:     port,
		MySQLDSN: os.Getenv("MAJA_MYSQL_DSN"),
	}
}

func loadDotEnv() {
	path := findEnvFile()
	if path == "" {
		return
	}
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, ok := parseEnvLine(scanner.Text())
		if !ok || os.Getenv(key) != "" {
			continue
		}
		_ = os.Setenv(key, value)
	}
}

func findEnvFile() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		candidate := filepath.Join(dir, ".env")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func parseEnvLine(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = strings.TrimPrefix(line, "export ")
	key, value, ok := strings.Cut(line, "=")
	if !ok {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	if key == "" {
		return "", "", false
	}
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			value = value[1 : len(value)-1]
		}
	}
	return key, value, true
}
