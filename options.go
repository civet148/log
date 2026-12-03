package log

type SizeMB = int

type LogLevel = int

const (
	LevelTrace LogLevel = 0
	LevelDebug LogLevel = 1
	LevelInfo  LogLevel = 2
	LevelWarn  LogLevel = 3
	LevelError LogLevel = 4
	LevelFatal LogLevel = 5
	LevelPanic LogLevel = 6
)

const (
	DefaultFileSize   = 1024 //MB
	DefaultMaxBackups = 31
)

type logOptions struct {
	level           int            //日志级别
	logFilePath     string         //日志输出文件路径
	logFileSize     SizeMB         //文件日志分割大小(MB)
	maxBackups      int            //日志文件最大备份数
	disableConsole  bool           //是否禁止终端屏幕输出
	showProcess     bool           //是否显示进程ID
	showRoutine     bool           //是否显示协程ID
	showCaller      bool           //是否显示调用者信息
	showColor       bool           //是否显示颜色
	jsonFormatter   bool           //是否JSON格式输出
	skipCallerNum   int            //跳过调用者数
	showStack       bool           //打印错误时输出调用栈
	fields          map[string]any //日志字段
	showStackLevels []int          //输出调用栈的日志级别
}

var options = &logOptions{
	level:          LevelInfo,
	showColor:      true,
	showProcess:    false,
	showRoutine:    true,
	showCaller:     true,
	disableConsole: false,
	logFileSize:    DefaultFileSize,
	maxBackups:     DefaultMaxBackups,
	skipCallerNum:  4,
	jsonFormatter:  false,
	showStack:      false,
	fields:         make(map[string]any),
}

func SetOptions(opts ...Option) {
	for _, opt := range opts {
		opt(options)
	}
}

func SetLevel(level LogLevel) {
	opf := WithLevel(level)
	opf(options)
}

func SetFileSize(size SizeMB) {
	opf := WithFileSize(size)
	opf(options)
}

func SetMaxBackups(maxBackups int) {
	opf := WithMaxBackups(maxBackups)
	opf(options)
}

func SetJsonFormatter() {
	opf := WithJsonFormatter()
	opf(options)
}

func SetFileName(filePath string) {
	opf := WithLogFile(filePath)
	opf(options)
}

func DisableColor() {
	opf := WithDisableColor()
	opf(options)
}

func DisableProcess() {
	opf := WithDisableProcess()
	opf(options)
}

func DisableRouine() {
	opf := WithDisableRoutine()
	opf(options)
}

func DisableCaller() {
	opf := WithDisableCaller()
	opf(options)
}

func DisableConsole() {
	opf := WithDisableConsole()
	opf(options)
}

func EnableShowStack(levels ...int) {
	opf := WithShowStack(levels...)
	opf(options)
}

/* --------------------------------------------------------------------------------------------------- */

type Option func(*logOptions)

func WithLevel(level LogLevel) Option {
	return func(o *logOptions) {
		o.level = level
	}
}

// WithJsonFormatter 设置所有级别都采用JSON格式输出
func WithJsonFormatter() Option {
	return func(o *logOptions) {
		o.jsonFormatter = true
	}
}

func WithFileSize(size SizeMB) Option {
	return func(o *logOptions) {
		if size > 0 {
			o.logFileSize = size
		}
	}
}

func WithMaxBackups(maxBackups int) Option {
	return func(o *logOptions) {
		if maxBackups > 0 {
			o.maxBackups = maxBackups
		}
	}
}

func WithDisableConsole() Option {
	return func(o *logOptions) {
		o.disableConsole = true
	}
}

func WithDisableCaller() Option {
	return func(o *logOptions) {
		o.showCaller = false
	}
}

func WithDisableProcess() Option {
	return func(o *logOptions) {
		o.showProcess = false
	}
}

func WithDisableRoutine() Option {
	return func(o *logOptions) {
		o.showRoutine = false
	}
}

func WithDisableColor() Option {
	return func(o *logOptions) {
		o.showColor = false
	}
}

func WithLogFile(logFile string) Option {
	return func(o *logOptions) {
		o.logFilePath = logFile
	}
}

func WithShowStack(levels ...int) Option {
	return func(o *logOptions) {
		o.showStack = true
		o.showStackLevels = levels
	}
}

func withSkipCallerNum(num int) Option {
	return func(o *logOptions) {
		o.skipCallerNum = num //default 4
	}
}
