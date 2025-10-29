// errors.go
// 该文件定义了计数器模块的错误类型
// DONTCOVER 表示该文件不被测试覆盖

package types

import (
	"cosmossdk.io/errors"
)

// x/counter module sentinel errors
// 计数器模块的哨兵错误定义

// ErrInvalidSigner 错误表示预期治理账户作为提案消息的唯一签名者
// 错误码: 1100
var (
	ErrInvalidSigner = errors.Register(ModuleName, 1100, "expected gov account as only signer for proposal message")
)
