# Cosmos DEX 开发文档

本文档详细介绍如何使用 Ignite CLI 构建和开发基于 Cosmos SDK v0.53.x 的去中心化交易所（DEX）项目。

## 目录

- [项目概述](#项目概述)
- [环境要求](#环境要求)
- [项目架构](#项目架构)
- [Ignite CLI 常用命令](#ignite-cli-常用命令)
- [DEX 模块构建](#dex-模块构建)
- [开发工作流](#开发工作流)
- [测试与调试](#测试与调试)

## 项目概述

这是一个使用 Cosmos SDK v0.53.4 和 Ignite CLI v29.6.1 构建的去中心化交易所项目。

**技术栈：**
- Cosmos SDK: v0.53.4
- CometBFT: v0.38.17
- Ignite CLI: v29.6.1-dev
- Go: 1.24.0+
- IBC: v10.4.0

## 环境要求

### 必需软件

```bash
# Go 版本
go version  # 需要 1.21+

# Ignite CLI
ignite version

# 其他依赖
make --version
git --version
```

### 安装 Ignite CLI

```bash
# macOS/Linux
curl https://get.ignite.com/cli! | bash

# 或使用 Go 安装
go install github.com/ignite/cli/v29@latest

# 验证安装
ignite version
```

## 项目架构

```
dex/
├── app/                    # 应用配置和设置
│   ├── app.go             # 主应用文件
│   └── app_config.go      # 应用配置
├── cmd/                    # 命令行工具
│   └── dexd/              # 守护进程
├── proto/                  # Protocol Buffer 定义
│   └── dex/
│       └── dex/
│           └── v1/        # API 版本 v1
├── x/                      # 自定义模块
│   └── dex/               # DEX 核心模块
│       ├── keeper/        # 状态管理
│       ├── module/        # 模块定义
│       └── types/         # 类型定义
├── config.yml             # Ignite 配置
├── go.mod                 # Go 模块定义
└── Makefile              # 构建脚本
```

## Ignite CLI 常用命令

### 1. 初始化项目

```bash
# 创建新的区块链项目
ignite scaffold chain <chain-name> --address-prefix <prefix> --no-module

# 示例：创建 DEX 项目
ignite scaffold chain dex --address-prefix dex --no-module
```

**参数说明：**
- `<chain-name>`: 链的名称
- `--address-prefix`: 地址前缀（如 cosmos, dex 等）
- `--no-module`: 不创建默认模块（可选）

### 2. 创建模块

```bash
# 创建新模块
ignite scaffold module <module-name> [flags]

# 示例：创建 DEX 模块
ignite scaffold module dex --yes

# 创建带 IBC 功能的模块
ignite scaffold module <module-name> --ibc --yes
```

**常用标志：**
- `--yes, -y`: 自动确认
- `--ibc`: 启用 IBC 功能
- `--params`: 添加模块参数

### 3. 添加数据结构

#### 3.1 Map（键值对存储）

```bash
# 基本语法
ignite scaffold map <TypeName> <field1>:<type1> <field2>:<type2> ... --module <module-name>

# 示例：添加交易对
ignite scaffold map tradingPair \
  baseDenom:string \
  quoteDenom:string \
  lastPrice:string \
  volume24h:string \
  highPrice24h:string \
  lowPrice24h:string \
  priceChange24h:string \
  --module dex \
  --yes

# 示例：添加订单簿
ignite scaffold map orderBook \
  pairId:string \
  buyOrders:strings \
  sellOrders:strings \
  --module dex \
  --yes

# 示例：添加限价订单
ignite scaffold map limitOrder \
  orderId:string \
  trader:string \
  pairId:string \
  orderType:string \
  price:string \
  amount:string \
  filled:string \
  status:string \
  timestamp:int \
  --module dex \
  --yes
```

#### 3.2 List（有序列表）

```bash
# 基本语法
ignite scaffold list <TypeName> <field1>:<type1> <field2>:<type2> ... --module <module-name>

# 示例：添加交易历史
ignite scaffold list tradeHistory \
  pairId:string \
  price:string \
  amount:string \
  timestamp:int \
  buyerAddress:string \
  sellerAddress:string \
  --module dex \
  --yes

# 示例：添加用户订单列表
ignite scaffold list userOrder \
  userId:string \
  orderId:string \
  status:string \
  --module dex \
  --yes
```

#### 3.3 Single（单例对象）

```bash
# 基本语法
ignite scaffold single <TypeName> <field1>:<type1> <field2>:<type2> ... --module <module-name>

# 示例：添加 DEX 统计信息
ignite scaffold single dexStats \
  totalVolume:string \
  totalTrades:uint \
  activePairs:uint \
  totalUsers:uint \
  --module dex \
  --yes
```

### 4. 添加消息（交易）

```bash
# 基本语法
ignite scaffold message <MessageName> <field1>:<type1> <field2>:<type2> ... --module <module-name>

# 示例：创建交易对
ignite scaffold message createPair \
  baseDenom:string \
  quoteDenom:string \
  --module dex \
  --yes

# 示例：下限价单
ignite scaffold message placeLimitOrder \
  pairId:string \
  orderType:string \
  price:string \
  amount:string \
  --module dex \
  --yes

# 示例：取消订单
ignite scaffold message cancelOrder \
  orderId:string \
  --module dex \
  --yes

# 示例：添加流动性
ignite scaffold message addLiquidity \
  pairId:string \
  amountBase:string \
  amountQuote:string \
  --module dex \
  --yes

# 示例：移除流动性
ignite scaffold message removeLiquidity \
  pairId:string \
  liquidity:string \
  --module dex \
  --yes
```

### 5. 添加查询

```bash
# 基本语法
ignite scaffold query <QueryName> <field1>:<type1> <field2>:<type2> ... --module <module-name>

# 示例：查询交易对信息
ignite scaffold query getPair \
  pairId:string \
  --module dex \
  --yes

# 示例：查询订单簿
ignite scaffold query getOrderBook \
  pairId:string \
  depth:uint \
  --module dex \
  --yes

# 示例：查询用户订单
ignite scaffold query getUserOrders \
  userAddress:string \
  status:string \
  --module dex \
  --yes

# 示例：查询交易历史
ignite scaffold query getTradeHistory \
  pairId:string \
  limit:uint \
  --module dex \
  --yes

# 示例：查询价格
ignite scaffold query getPrice \
  pairId:string \
  --module dex \
  --yes
```

## DEX 模块构建

### 完整的 DEX 功能构建命令

以下是构建一个功能完整的 DEX 所需的所有命令：

```bash
# 1. 创建 DEX 模块
ignite scaffold module dex --yes

# 2. 添加交易对管理
ignite scaffold map tradingPair \
  baseDenom:string \
  quoteDenom:string \
  lastPrice:string \
  volume24h:string \
  highPrice24h:string \
  lowPrice24h:string \
  priceChange24h:string \
  liquidity:string \
  feeRate:string \
  isActive:bool \
  --module dex --yes

# 3. 添加订单簿
ignite scaffold map orderBook \
  pairId:string \
  buyOrders:strings \
  sellOrders:strings \
  lastUpdateTime:int \
  --module dex --yes

# 4. 添加限价订单
ignite scaffold map limitOrder \
  trader:string \
  pairId:string \
  orderType:string \
  price:string \
  amount:string \
  filled:string \
  status:string \
  timestamp:int \
  expiryTime:int \
  --module dex --yes

# 5. 添加流动性池
ignite scaffold map liquidityPool \
  pairId:string \
  reserveBase:string \
  reserveQuote:string \
  totalShares:string \
  feeRate:string \
  --module dex --yes

# 6. 添加用户流动性份额
ignite scaffold map userLiquidity \
  userId:string \
  pairId:string \
  shares:string \
  --module dex --yes

# 7. 添加交易历史
ignite scaffold list tradeHistory \
  pairId:string \
  price:string \
  amount:string \
  timestamp:int \
  buyerAddress:string \
  sellerAddress:string \
  tradeType:string \
  --module dex --yes

# 8. 添加 DEX 统计信息
ignite scaffold single dexStats \
  totalVolume:string \
  totalTrades:uint \
  activePairs:uint \
  totalUsers:uint \
  totalLiquidity:string \
  --module dex --yes

# 9. 添加交易消息
ignite scaffold message createPair \
  baseDenom:string \
  quoteDenom:string \
  initialPrice:string \
  --module dex --yes

ignite scaffold message placeLimitOrder \
  pairId:string \
  orderType:string \
  price:string \
  amount:string \
  --module dex --yes

ignite scaffold message cancelOrder \
  orderId:string \
  --module dex --yes

ignite scaffold message addLiquidity \
  pairId:string \
  amountBase:string \
  amountQuote:string \
  minShares:string \
  --module dex --yes

ignite scaffold message removeLiquidity \
  pairId:string \
  shares:string \
  minAmountBase:string \
  minAmountQuote:string \
  --module dex --yes

ignite scaffold message swap \
  pairId:string \
  tokenIn:string \
  amountIn:string \
  minAmountOut:string \
  --module dex --yes

# 10. 添加查询
ignite scaffold query listPairs \
  --module dex --yes

ignite scaffold query getPair \
  pairId:string \
  --module dex --yes

ignite scaffold query getOrderBook \
  pairId:string \
  depth:uint \
  --module dex --yes

ignite scaffold query getUserOrders \
  userAddress:string \
  pairId:string \
  status:string \
  --module dex --yes

ignite scaffold query getTradeHistory \
  pairId:string \
  limit:uint \
  offset:uint \
  --module dex --yes

ignite scaffold query getDexStats \
  --module dex --yes

ignite scaffold query getUserLiquidity \
  userAddress:string \
  pairId:string \
  --module dex --yes

ignite scaffold query estimateSwap \
  pairId:string \
  tokenIn:string \
  amountIn:string \
  --module dex --yes
```

## 开发工作流

### 1. 启动开发链

```bash
# 启动单节点开发链
ignite chain serve

# 带重置选项启动
ignite chain serve --reset-once

# 指定配置文件
ignite chain serve -c config.yml

# 查看详细日志
ignite chain serve -v
```

**`ignite chain serve` 会自动：**
- 编译代码
- 初始化节点
- 创建验证者
- 启动区块链
- 启动 API 服务器
- 启动 Faucet（测试网水龙头）

### 2. 构建项目

```bash
# 构建二进制文件
ignite chain build

# 构建并安装到 $GOPATH/bin
ignite chain build --release

# 清理并重新构建
ignite chain build --clear-cache
```

### 3. 生成代码

```bash
# 生成 Protobuf 代码
ignite generate proto-go

# 生成 TypeScript 客户端
ignite generate ts-client

# 生成 OpenAPI 文档
ignite generate openapi

# 生成 Vuex store
ignite generate vuex
```

### 4. 模拟器测试

```bash
# 运行模拟测试
ignite chain simulate

# 指定模拟参数
ignite chain simulate --numBlocks 100 --blockSize 50
```

## 测试与调试

### 单元测试

```bash
# 运行所有测试
go test ./...

# 运行特定模块测试
go test ./x/dex/...

# 带覆盖率
go test -cover ./x/dex/...

# 详细输出
go test -v ./x/dex/keeper/...
```

### 集成测试

```bash
# 运行集成测试
make test-integration

# 运行模拟测试
make test-sim
```

### 使用 CLI 进行测试

```bash
# 查询所有交易对
dexd query dex list-pairs

# 创建交易对
dexd tx dex create-pair uatom usdc 1.5 \
  --from alice \
  --chain-id dex \
  --yes

# 下限价单
dexd tx dex place-limit-order pair-1 buy 1.5 100 \
  --from alice \
  --chain-id dex \
  --yes

# 查询订单簿
dexd query dex get-order-book pair-1 10

# 查询用户订单
dexd query dex get-user-orders dex1... "" ""
```

### 调试技巧

1. **启用调试日志**
```bash
dexd start --log_level debug
```

2. **检查状态**
```bash
# 查看账户余额
dexd query bank balances <address>

# 查看模块参数
dexd query dex params
```

3. **使用 REST API**
```bash
# 默认端口: http://localhost:1317
curl http://localhost:1317/cosmos/bank/v1beta1/balances/<address>
```

## 字段类型说明

在使用 `ignite scaffold` 命令时，可以使用以下字段类型：

### 基本类型
- `string` - 字符串
- `bool` - 布尔值
- `int` / `int32` / `int64` - 整数
- `uint` / `uint32` / `uint64` - 无符号整数
- `coin` - Cosmos SDK Coin 类型
- `coins` - Cosmos SDK Coins 类型（多个代币）

### 数组类型
- `strings` - 字符串数组
- `ints` - 整数数组
- `uints` - 无符号整数数组

### 示例

```bash
# 使用不同类型
ignite scaffold map example \
  name:string \
  isActive:bool \
  count:uint \
  balance:coin \
  assets:coins \
  tags:strings \
  --module mymodule
```

## 常见问题

### Q: 如何修改已生成的代码？

A: 生成代码后，你可以：
1. 修改 `proto/` 目录下的 `.proto` 文件
2. 运行 `ignite generate proto-go` 重新生成
3. 在 `x/<module>/keeper/` 中实现业务逻辑

### Q: 如何添加自定义验证？

A: 在 `x/<module>/types/` 中的消息类型添加 `ValidateBasic()` 方法。

### Q: 如何处理模块间依赖？

A: 在 `x/<module>/types/expected_keepers.go` 中定义接口。

## 参考资源

- [Ignite CLI 官方文档](https://docs.ignite.com)
- [Cosmos SDK 文档](https://docs.cosmos.network)
- [Cosmos SDK API 参考](https://pkg.go.dev/github.com/cosmos/cosmos-sdk)
- [CometBFT 文档](https://docs.cometbft.com)

---

**项目信息：**
- Cosmos SDK: v0.53.4
- Ignite CLI: v29.6.1-dev
- 创建日期: 2025-10-29