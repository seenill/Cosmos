# DEX模块Ignite命令使用历史记录

本文档记录了simple-order-book-cosmos2项目中DEX模块从创建到完成所使用的所有Ignite CLI命令。

## 项目结构说明
- 项目名称: orderbook
- 模块名称: dex (去中心化交易所订单簿)
- Cosmos SDK版本: v0.45.x (当前)
- 目标版本: v0.50.x (迁移目标)

---

## 1. 初始化项目

```bash
# 创建新的Cosmos SDK区块链项目
# 这个命令会创建基础的应用结构，包括app/、x/等目录
ignite scaffold chain orderbook
```

**生成的主要文件:**
- `app/app.go` - 应用主文件
- `cmd/orderbookd/main.go` - 区块链守护进程入口
- `go.mod` - Go模块依赖
- 基础配置文件

---

## 2. 创建DEX模块

```bash
# 创建名为"dex"的自定义模块
# --dep bank: 添加对bank模块的依赖（用于代币转账）
ignite scaffold module dex --dep bank
```

**生成的文件结构:**
- `x/dex/` - 模块根目录
  - `keeper/keeper.go` - Keeper核心逻辑
  - `module.go` - 模块接口实现
  - `genesis.go` - 创世状态管理
  - `handler.go` - 消息处理器
  - `types/` - 类型定义
    - `codec.go` - 编解码注册
    - `keys.go` - 存储键定义
    - `expected_keepers.go` - 依赖接口定义
  - `client/cli/` - CLI命令

**模块权限设置:**
在 `app/app.go` 中添加的权限:
```go
dexmoduletypes.ModuleName: {authtypes.Minter, authtypes.Burner, authtypes.Staking}
```

---

## 3. 创建Order类型（带自动CRUD）

```bash
# 创建Order类型作为列表存储
# --module dex: 指定在dex模块中创建
# sourceToken:coin: Cosmos SDK标准代币类型字段
# destToken:coin: Cosmos SDK标准代币类型字段
# creator:string: 创建者地址
# state:string: 订单状态
# buyer:string: 买家地址
ignite scaffold list order \
  sourceToken:coin \
  destToken:coin \
  creator:string \
  state:string \
  buyer:string \
  --module dex
```

**生成的文件:**

Proto文件:
- `proto/dex/order.proto` - Order消息定义
- `proto/dex/query.proto` - 查询服务定义

Keeper文件:
- `x/dex/keeper/order.go` - Order的CRUD操作
  - `AppendOrder()` - 添加订单
  - `SetOrder()` - 设置订单
  - `GetOrder()` - 获取单个订单
  - `GetAllOrder()` - 获取所有订单
  - `RemoveOrder()` - 删除订单
  - `GetOrderCount()` - 获取订单数量
  - `SetOrderCount()` - 设置订单数量

- `x/dex/keeper/grpc_query_order.go` - gRPC查询服务
  - `Order()` - 查询单个订单
  - `OrderAll()` - 查询所有订单（支持分页）

Types文件:
- `x/dex/types/order.pb.go` - Protobuf生成代码

CLI文件:
- `x/dex/client/cli/query_order.go` - 查询命令
  - `CmdListOrder()` - 列出所有订单
  - `CmdShowOrder()` - 显示单个订单

测试文件:
- `x/dex/keeper/order_test.go` - 单元测试
- `x/dex/keeper/grpc_query_order_test.go` - gRPC查询测试
- `x/dex/client/cli/query_order_test.go` - CLI测试

**生成的存储键:**
```go
const (
    OrderKey      = "Order-value-"
    OrderCountKey = "Order-count-"
)
```

---

## 4. 创建CreateOrder消息

```bash
# 创建CreateOrder消息类型
# --module dex: 在dex模块中创建
# sourceToken:coin: 源代币（要卖出的）
# destToken:coin: 目标代币（想买入的）
ignite scaffold message create-order \
  sourceToken:coin \
  destToken:coin \
  --module dex
```

**生成的文件:**

Proto文件:
- `proto/dex/tx.proto` - 在已有文件中添加MsgCreateOrder定义

Types文件:
- `x/dex/types/message_create_order.go` - 消息类型实现
  - `NewMsgCreateOrder()` - 构造函数
  - `Route()` - 路由键
  - `Type()` - 消息类型
  - `GetSigners()` - 获取签名者
  - `GetSignBytes()` - 获取签名字节
  - `ValidateBasic()` - 基本验证

- `x/dex/types/message_create_order_test.go` - 消息测试

Keeper文件:
- `x/dex/keeper/msg_server_create_order.go` - 消息处理逻辑
  - `CreateOrder()` - 实现创建订单的业务逻辑

CLI文件:
- `x/dex/client/cli/tx_create_order.go` - 交易命令
  - `CmdCreateOrder()` - CLI命令实现

Simulation文件:
- `x/dex/simulation/create_order.go` - 模拟测试

**自动更新的文件:**
- `x/dex/types/codec.go` - 添加消息注册
- `x/dex/handler.go` - 添加消息路由
- `proto/dex/tx.proto` - 添加服务定义

---

## 5. 创建CancelOrder消息

```bash
# 创建CancelOrder消息类型
# --module dex: 在dex模块中创建
# id:uint: 要取消的订单ID
ignite scaffold message cancel-order \
  id:uint \
  --module dex
```

**生成的文件:**

Types文件:
- `x/dex/types/message_cancel_order.go` - 消息实现
- `x/dex/types/message_cancel_order_test.go` - 测试

Keeper文件:
- `x/dex/keeper/msg_server_cancel_order.go` - 取消订单逻辑

CLI文件:
- `x/dex/client/cli/tx_cancel_order.go` - CLI命令

Simulation文件:
- `x/dex/simulation/cancel_order.go` - 模拟测试

**proto/dex/tx.proto 更新:**
```protobuf
message MsgCancelOrder {
  string creator = 1;
  uint64 id = 2;
}
```

---

## 6. 创建ApproveOrder消息

```bash
# 创建ApproveOrder消息类型
# --module dex: 在dex模块中创建
# id:uint: 要批准的订单ID
ignite scaffold message approve-order \
  id:uint \
  --module dex
```

**生成的文件:**

Types文件:
- `x/dex/types/message_approve_order.go` - 消息实现
- `x/dex/types/message_approve_order_test.go` - 测试

Keeper文件:
- `x/dex/keeper/msg_server_approve_order.go` - 批准订单逻辑

CLI文件:
- `x/dex/client/cli/tx_approve_order.go` - CLI命令

Simulation文件:
- `x/dex/simulation/approve_order.go` - 模拟测试

---

## 7. 代码生成和构建

```bash
# 生成protobuf代码
# 从proto文件生成Go代码
ignite generate proto-go

# 或者使用（两者效果类似）
ignite chain build

# 启动本地测试网
ignite chain serve
```

---

## 完整命令执行顺序总结

```bash
# 1. 初始化项目
ignite scaffold chain orderbook

# 2. 进入项目目录
cd orderbook

# 3. 创建dex模块（依赖bank模块）
ignite scaffold module dex --dep bank

# 4. 创建Order类型（列表形式，带CRUD）
ignite scaffold list order \
  sourceToken:coin \
  destToken:coin \
  creator:string \
  state:string \
  buyer:string \
  --module dex

# 5. 创建CreateOrder消息
ignite scaffold message create-order \
  sourceToken:coin \
  destToken:coin \
  --module dex

# 6. 创建CancelOrder消息
ignite scaffold message cancel-order \
  id:uint \
  --module dex

# 7. 创建ApproveOrder消息
ignite scaffold message approve-order \
  id:uint \
  --module dex

# 8. 生成代码
ignite generate proto-go

# 9. 启动链（开发模式）
ignite chain serve
```

---

## 生成的主要文件列表

### 模块核心文件
```
x/dex/
├── keeper/
│   ├── keeper.go                      # Keeper核心
│   ├── grpc_query.go                  # gRPC查询服务基础
│   ├── grpc_query_params.go           # 参数查询
│   ├── grpc_query_order.go            # Order查询服务
│   ├── msg_server.go                  # 消息服务器
│   ├── msg_server_create_order.go     # 创建订单处理
│   ├── msg_server_cancel_order.go     # 取消订单处理
│   ├── msg_server_approve_order.go    # 批准订单处理
│   ├── order.go                       # Order CRUD操作
│   └── params.go                      # 参数管理
├── types/
│   ├── codec.go                       # 编解码注册
│   ├── keys.go                        # 存储键定义
│   ├── expected_keepers.go            # 依赖接口
│   ├── message_create_order.go        # CreateOrder消息
│   ├── message_cancel_order.go        # CancelOrder消息
│   ├── message_approve_order.go       # ApproveOrder消息
│   ├── order.pb.go                    # Order protobuf代码
│   ├── tx.pb.go                       # 交易protobuf代码
│   └── query.pb.go                    # 查询protobuf代码
├── client/cli/
│   ├── tx.go                          # 交易命令根
│   ├── tx_create_order.go             # 创建订单命令
│   ├── tx_cancel_order.go             # 取消订单命令
│   ├── tx_approve_order.go            # 批准订单命令
│   ├── query.go                       # 查询命令根
│   └── query_order.go                 # Order查询命令
├── module.go                          # 模块接口实现
├── genesis.go                         # 创世状态
└── handler.go                         # 消息处理器
```

### Proto定义文件
```
proto/dex/
├── genesis.proto                      # 创世状态定义
├── order.proto                        # Order类型定义
├── params.proto                       # 参数定义
├── query.proto                        # 查询服务定义
└── tx.proto                           # 交易服务定义
```

---

## 关键特性说明

### 1. Order类型特性
- **自动ID分配**: 使用计数器自动分配订单ID
- **CRUD操作**: 完整的增删改查操作
- **gRPC查询**: 支持gRPC查询服务
- **分页支持**: 查询所有订单时支持分页
- **索引存储**: 使用前缀键进行索引存储

### 2. 消息处理特性
- **gRPC服务**: 使用现代的gRPC服务架构
- **自动验证**: ValidateBasic()提供基础验证
- **事件发射**: 自动发射事件用于查询
- **CLI集成**: 自动生成CLI命令

### 3. 银行模块集成
- **代币转账**: 使用BankKeeper进行代币操作
- **模块账户**: DEX模块拥有自己的模块账户
- **权限控制**: 具有Minter、Burner、Staking权限

---

## 迁移到v0.50所需修改

基于当前使用的ignite命令生成的代码，迁移到Cosmos SDK v0.50需要修改：

1. **Keeper结构**: 移除memKey和paramstore，使用collections
2. **上下文类型**: sdk.Context改为context.Context
3. **消息路由**: 移除Route()和QuerierRoute()方法
4. **参数管理**: 使用collections.Item替代paramstore
5. **存储访问**: 使用collections.Map管理Order存储
6. **依赖导入**: tendermint改为cometbft

详细迁移步骤请参考COSMOS_SDK_UPGRADE_v0.45_to_v0.50.md文档。

---

## 注意事项

1. **命令版本**: 以上命令适用于Ignite CLI v0.22-v0.25版本
2. **protobuf**: 每次修改proto文件后需要运行`ignite generate proto-go`
3. **测试**: Ignite自动生成基础测试，需要根据业务逻辑补充
4. **安全性**: 生成的代码需要添加额外的安全检查和业务逻辑

---

生成日期: 2025-10-29
文档版本: 1.0