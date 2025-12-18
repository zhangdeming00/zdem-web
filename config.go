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

const (
	DebugMode   = "debug"
	ReleaseMode = "release"
)

// SetMode 设置运行模式
// DebugMode: 开启详细日志 (SQL, 请求参数等)，日志级别为 DEBUG
// ReleaseMode: 关闭详细日志，仅记录请求结果，日志级别为 INFO
func SetMode(mode string) {
	switch mode {
	case DebugMode:
		SetDebug(true)
		SetLevel(DEBUG)
	case ReleaseMode:
		SetDebug(false)
		SetLevel(INFO)
	default:
		SetDebug(true)
		SetLevel(DEBUG)
	}
}
