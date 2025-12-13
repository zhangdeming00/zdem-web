package zdem

// GlobalConfig 全局配置
var GlobalConfig = &Config{
	Debug: false,
}

type Config struct {
	Debug bool
}

// SetDebug 手动设置 Debug 模式
func SetDebug(debug bool) {
	GlobalConfig.Debug = debug
}
