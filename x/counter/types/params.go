// params.go
// 该文件定义了计数器模块的参数结构和相关方法

package types

// NewParams 创建一个新的参数实例
// 该函数返回一个空的参数结构体
func NewParams() Params {
	return Params{}
}

// DefaultParams 返回默认的参数集
// 该函数创建并返回模块的默认参数配置
func DefaultParams() Params {
	return NewParams()
}

// Validate 验证参数集的有效性
// 该函数检查参数是否符合要求，如果验证失败则返回错误
func (p Params) Validate() error {
	// 当前实现中没有需要验证的参数
	// 如果将来添加参数，需要在此处添加验证逻辑
	return nil
}
