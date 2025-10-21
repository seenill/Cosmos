// msg_update_params.go
// 该文件实现了更新计数器模块参数的交易消息处理逻辑
// 该功能通常由治理模块调用以更新模块配置

package keeper

import (
	"bytes"
	"context"

	errorsmod "cosmossdk.io/errors"

	"github.com/example/planet/x/counter/types"
)

// UpdateParams 处理更新模块参数的交易消息
// 该方法允许授权账户（通常是治理模块）更新模块参数
func (k msgServer) UpdateParams(ctx context.Context, req *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	// 验证权限地址格式是否有效
	authority, err := k.addressCodec.StringToBytes(req.Authority)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// 检查发送者是否有权限更新参数（必须是授权地址）
	if !bytes.Equal(k.GetAuthority(), authority) {
		expectedAuthorityStr, _ := k.addressCodec.BytesToString(k.GetAuthority())
		return nil, errorsmod.Wrapf(types.ErrInvalidSigner, "invalid authority; expected %s, got %s", expectedAuthorityStr, req.Authority)
	}

	// 验证参数的有效性
	if err := req.Params.Validate(); err != nil {
		return nil, err
	}

	// 更新存储中的参数
	if err := k.Params.Set(ctx, req.Params); err != nil {
		return nil, err
	}

	// 返回成功的响应
	return &types.MsgUpdateParamsResponse{}, nil
}
