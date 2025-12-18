package zdem

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

var (
	DefaultLogger *ZLogger
	logPrefix     = map[LogLevel]string{
		DEBUG: "[D]",
		INFO:  "[I]",
		WARN:  "[W]",
		ERROR: "[E]",
	}
	logColor = map[LogLevel]string{
		DEBUG: "\033[36m", // Cyan
		INFO:  "\033[32m", // Green
		WARN:  "\033[33m", // Yellow
		ERROR: "\033[31m", // Red
	}
	resetColor = "\033[0m"
)

// ZLogger 自定义日志结构体
type ZLogger struct {
	level  LogLevel
	logger *log.Logger
}

func init() {
	// 初始化默认 Logger，输出到标准输出，不带前缀（我们自己拼接）
	DefaultLogger = &ZLogger{
		level:  DEBUG, // 默认级别
		logger: log.New(os.Stdout, "", 0),
	}
}

// SetLevel 设置全局日志级别
func SetLevel(level LogLevel) {
	DefaultLogger.level = level
}

// SetOutput 设置日志输出目标 (例如文件)
func SetOutput(w io.Writer) {
	DefaultLogger.logger.SetOutput(w)
}

// formatLog 格式化日志内容
func (l *ZLogger) formatLog(level LogLevel, skip int, format string, v ...interface{}) string {
	if level < l.level {
		return ""
	}

	// 1. 时间戳
	now := time.Now().Format("2006/01/02 15:04:05")

	// 2. 获取调用者信息 (文件名:行号)
	fileInfo := "ZDEM"
	if skip >= 0 {
		_, file, line, ok := runtime.Caller(skip)
		fileInfo = "???:0"
		if ok {
			shortFile := filepath.Base(file)
			fileInfo = fmt.Sprintf("%s:%d", shortFile, line)
		}
	}

	// 3. 消息内容
	// 智能判断：如果 format 中包含 %，则使用 Sprintf
	// 否则，将 format 和 v 拼接
	msg := fmt.Sprintf(format, v...)

	// 4. 拼接 (支持颜色)
	// 格式: 2024/01/01 10:00:00 [I] main.go:20 message
	prefix := logPrefix[level]
	color := logColor[level]

	// 如果输出到文件，最好去掉颜色代码，这里暂不处理复杂判断，默认带颜色
	return fmt.Sprintf("%s%s %s %s %s%s", color, now, prefix, fileInfo, msg, resetColor)
}

// Debug 打印调试日志
func Debug(v ...interface{}) {
	handleLog(DEBUG, v...)
}

// Info 打印信息日志
func Info(v ...interface{}) {
	handleLog(INFO, v...)
}

// Warn 打印警告日志
func Warn(v ...interface{}) {
	handleLog(WARN, v...)
}

// Error 打印错误日志
func Error(v ...interface{}) {
	handleLog(ERROR, v...)
}

// Fatal 打印错误日志并退出
func Fatal(v ...interface{}) {
	handleLog(ERROR, v...)
	os.Exit(1)
}

func handleLog(level LogLevel, v ...interface{}) {
	if len(v) == 0 {
		return
	}
	format, ok := v[0].(string)
	if ok {
		if len(v) > 1 {
			// 可能是 Format，也可能是 Println 风格
			// 简单检查是否包含 %
			isFormat := false
			for i := 0; i < len(format)-1; i++ {
				if format[i] == '%' && format[i+1] != '%' {
					isFormat = true
					break
				}
			}
			if isFormat {
				// 视为 Printf
				if msg := DefaultLogger.formatLog(level, 3, format, v[1:]...); msg != "" {
					DefaultLogger.logger.Println(msg)
				}
			} else {
				// 视为 Println
				msg := format + " " + fmt.Sprint(v[1:]...)
				if logMsg := DefaultLogger.formatLog(level, 3, "%s", msg); logMsg != "" {
					DefaultLogger.logger.Println(logMsg)
				}
			}
		} else {
			// 只有一个字符串参数
			if msg := DefaultLogger.formatLog(level, 3, "%s", format); msg != "" {
				DefaultLogger.logger.Println(msg)
			}
		}
	} else {
		// 非字符串开头，或者没有参数，直接 Sprint
		msg := fmt.Sprint(v...)
		// 使用固定格式 "%s" 避免 go vet 警告
		if logMsg := DefaultLogger.formatLog(level, 3, "%s", msg); logMsg != "" {
			DefaultLogger.logger.Println(logMsg)
		}
	}
}

// Stack 获取堆栈信息
func Stack() string {
	buf := make([]byte, 1024)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// TimeCost 耗时统计工具，用法: defer zdem.TimeCost("myFunc")()
func TimeCost(name string) func() {
	start := time.Now()
	return func() {
		// skip=2 因为 TimeCost 返回的闭包被调用时，栈深为 2 (caller -> closure)
		// 实际上闭包是在 caller 中被 defer 调用的，所以 runtime.Caller(1) 应该是 caller
		// formatLog skip=2 是为了跳过 handleLog 和 formatLog
		// 这里我们直接调用 DefaultLogger.formatLog?
		// 最好还是复用 handleLog 逻辑，或者手动构造
		cost := time.Since(start)
		msg := fmt.Sprintf("%s cost: %v", name, cost)
		if logMsg := DefaultLogger.formatLog(INFO, 2, "%s", msg); logMsg != "" {
			DefaultLogger.logger.Println(logMsg)
		}
	}
}
