// genesis_test.go
// 该文件包含计数器模块创世状态功能的测试

package keeper_test

import (
	"testing"

	"github.com/example/planet/x/counter/types"

	"github.com/stretchr/testify/require"
)

// TestGenesis 测试创世状态的初始化和导出功能
// 验证创世状态能否正确初始化并导出相同的数据
func TestGenesis(t *testing.T) {
	// 创建测试用的创世状态
	genesisState := types.GenesisState{
		Params: types.DefaultParams(), // 使用默认参数
		Counter: &types.Counter{ // 创建测试计数器
			Address: "12", // 测试地址
			Count:   82,   // 测试计数值
		}}

	// 初始化测试环境
	f := initFixture(t)

	// 初始化创世状态
	err := f.keeper.InitGenesis(f.ctx, genesisState)
	require.NoError(t, err)

	// 导出创世状态
	got, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NotNil(t, got)

	// 验证导出的参数与初始化的参数一致
	require.EqualExportedValues(t, genesisState.Params, got.Params)

	// 验证导出的计数器与初始化的计数器一致
	require.EqualExportedValues(t, genesisState.Counter, got.Counter)
}
