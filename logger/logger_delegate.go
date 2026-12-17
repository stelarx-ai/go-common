package logger

func NewLoggerDelegate(logger Logger) *Delegate {
	return &Delegate{
		Logger: logger,
	}
}

// Delegate 用于将Logger接口的实现委托给另一个Logger实例
// 主要用于动态修改Logger的实现
type Delegate struct {
	Logger
}
