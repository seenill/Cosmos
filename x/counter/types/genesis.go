// genesis.go
// 该文件定义了计数器模块的创世状态结构和相关方法

package types

// DefaultGenesis 返回默认的创世状态
// 该函数创建一个包含默认参数和空计数器的创世状态
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:  DefaultParams(), // 使用默认参数
		Counter: nil}             // 初始状态下没有计数器
}

// Validate 验证创世状态的基本有效性
// 该函数检查创世状态是否符合基本要求，如果失败则返回错误
func (gs GenesisState) Validate() error {
	// 验证参数的有效性
	return gs.Params.Validate()
}
