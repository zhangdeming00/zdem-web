package zdem

import (
	"os"
)

// GlobalConfig 全局配置
var GlobalConfig = &Config{
	Debug: false,
}

type Config struct {
	Debug bool
}

// LoadConfigFromEnv 从环境变量加载配置
func LoadConfigFromEnv() {
	if os.Getenv("ZDEM_DEBUG") == "true" {
		GlobalConfig.Debug = true
	}
}

// SetDebug 手动设置 Debug 模式
func SetDebug(debug bool) {
	GlobalConfig.Debug = debug
}
