# DEX 区块链使用指南

## 快速开始

### 1. 启动项目

#### 使用 Ignite CLI（推荐）

```bash
# 安装依赖、构建、初始化并启动区块链
ignite chain serve
```

该命令会：
- 自动安装 Go 依赖
- 编译二进制文件 `dexd`
- 初始化节点配置
- 创建预配置的账户（alice、bob）
- 启动本地开发网络

#### 手动构建和安装

```bash
# 安装二进制文件
make install

# 验证安装
dexd version
```

### 2. 预配置账户

根据 [`config.yml`](../config.yml)，开发环境已预配置以下账户：

| 账户名 | Token 余额 | Stake 余额 | 说明 |
|--------|-----------|-----------|------|
| alice | 20000 | 200000000 | 验证者账户 |
| bob | 10000 | 100000000 | 普通账户 + 水龙头 |

### 3. 查看账户信息

```bash
# 查看 alice 账户余额
dexd query bank balances $(dexd keys show alice -a)

# 查看 bob 账户余额
dexd query bank balances $(dexd keys show bob -a)
```

## DEX 模块交易示例

### 场景：Alice 和 Bob 进行代币交换

**交易目标**：
- Alice 想要用 200stake 换取 100token
- Bob 愿意支付 100token 获得 200stake

### 步骤 1：Alice 创建订单

```bash
# Alice 创建订单
dexd tx dex create-order \
  --source-token="100token" \
  --dest-token="200stake" \
  --from=alice \
  --chain-id=dex \
  --yes

# 等待交易确认
# 输出示例：
# txhash: ABC123...
# code: 0 (成功)
```

**说明**：
- `source_token`: 买家需要支付的代币（100token）
- `dest_token`: 卖家提供的代币（200stake，会被锁定）
- 订单创建后状态为 "created"

### 步骤 2：查询订单列表

```bash
# 查看所有订单
dexd query dex list-order

# 输出示例：
# orders:
# - id: "1"
#   source_token:
#     denom: token
#     amount: "100"
#   dest_token:
#     denom: stake
#     amount: "200"
#   state: created
#   creator: cosmos1...alice
#   buyer: ""
```

```bash
# 查看特定订单
dexd query dex show-order 1
```

### 步骤 3：Bob 批准订单

```bash
# Bob 批准订单 ID=1
dexd tx dex approve-order 1 \
  --from=bob \
  --chain-id=dex \
  --gas=auto \
  --gas-prices=0.025stake \
  --yes

# 等待交易确认
```

**执行的操作**：
1. ✅ Bob 支付 100token → Alice
2. ✅ 模块释放 200stake → Bob  
3. ✅ 订单状态更新为 "approved"

### 步骤 4：验证交易结果

```bash
# 查看订单状态（应显示 approved）
dexd query dex show-order 1

# 输出示例：
# order:
#   id: "1"
#   state: approved
#   buyer: cosmos1...bob
#   creator: cosmos1...alice

# 查看 Alice 余额（应增加 100token）
dexd query bank balances $(dexd keys show alice -a)

# 查看 Bob 余额（应增加 200stake，减少 100token）
dexd query bank balances $(dexd keys show bob -a)
```

## 其他常用命令

### 订单管理

#### 取消订单

```bash
# Alice 取消自己创建的订单
dexd tx dex cancel-order 1 \
  --from=alice \
  --chain-id=dex \
  --yes
```

**注意**：只有订单创建者可以取消订单，且订单必须是 "created" 状态。

#### 更新订单

```bash
# 更新订单信息
dexd tx dex update-order 1 \
  --source-token="150token" \
  --dest-token="250stake" \
  --from=alice \
  --chain-id=dex \
  --yes
```

#### 删除订单

```bash
# 删除订单
dexd tx dex delete-order 1 \
  --from=alice \
  --chain-id=dex \
  --yes
```

### 查询命令

```bash
# 查询模块参数
dexd query dex params

# 查询所有订单
dexd query dex list-order

# 查询特定订单
dexd query dex show-order [order-id]

# 查询账户余额
dexd query bank balances [address]

# 查询交易
dexd query tx [txhash]
```

### 账户管理

```bash
# 列出所有本地账户
dexd keys list

# 查看账户地址
dexd keys show alice -a

# 创建新账户
dexd keys add newuser

# 从助记词恢复账户
dexd keys add recovered --recover
```

### 水龙头使用

```bash
# 从水龙头获取代币（bob 是水龙头账户）
# 每次可获得 5token 和 100000stake

# 实际使用中，水龙头通常通过 API 调用
# 开发环境下可以直接从 bob 转账

dexd tx bank send bob [recipient-address] 1000token \
  --chain-id=dex \
  --yes
```

## 完整交易流程示例

### 示例 1：简单的代币交换

```bash
# 1. Alice 创建订单（用 300stake 换 50token）
dexd tx dex create-order \
  --source-token="50token" \
  --dest-token="300stake" \
  --from=alice \
  --chain-id=dex \
  --yes

# 2. 查询订单（假设订单 ID 是 2）
dexd query dex show-order 2

# 3. Bob 批准订单
dexd tx dex approve-order 2 \
  --from=bob \
  --chain-id=dex \
  --gas=auto \
  --yes

# 4. 验证结果
dexd query dex show-order 2
dexd query bank balances $(dexd keys show alice -a)
dexd query bank balances $(dexd keys show bob -a)
```

### 示例 2：创建后取消订单

```bash
# 1. Alice 创建订单
dexd tx dex create-order \
  --source-token="80token" \
  --dest-token="400stake" \
  --from=alice \
  --chain-id=dex \
  --yes

# 2. Alice 改变主意，取消订单（假设订单 ID 是 3）
dexd tx dex cancel-order 3 \
  --from=alice \
  --chain-id=dex \
  --yes

# 3. 验证订单状态
dexd query dex show-order 3
# state 应为 "cancelled"
```

### 示例 3：批量查询

```bash
# 查询所有订单并过滤特定状态
dexd query dex list-order --output json | jq '.orders[] | select(.state=="created")'

# 查询 Alice 创建的所有订单
ALICE_ADDR=$(dexd keys show alice -a)
dexd query dex list-order --output json | jq ".orders[] | select(.creator==\"$ALICE_ADDR\")"
```

## 高级用法

### 使用 JSON 文件批量操作

创建 `orders.json`：
```json
{
  "source_token": "100token",
  "dest_token": "500stake"
}
```

执行交易：
```bash
dexd tx dex create-order \
  --from=alice \
  --chain-id=dex \
  $(cat orders.json | jq -r 'to_entries | map("--\(.key)=\(.value)") | join(" ")') \
  --yes
```

### 使用脚本自动化

创建 `trade.sh`：
```bash
#!/bin/bash

# 创建订单并自动批准
ORDER_ID=$(dexd tx dex create-order \
  --source-token="100token" \
  --dest-token="200stake" \
  --from=alice \
  --chain-id=dex \
  --yes \
  --output json | jq -r '.logs[0].events[] | select(.type=="create_order") | .attributes[] | select(.key=="order_id") | .value')

echo "Created order: $ORDER_ID"

# 等待交易确认
sleep 6

# 批准订单
dexd tx dex approve-order $ORDER_ID \
  --from=bob \
  --chain-id=dex \
  --yes

echo "Order $ORDER_ID approved"
```

运行：
```bash
chmod +x trade.sh
./trade.sh
```

## 故障排除

### 常见错误

#### 1. 余额不足
```
Error: insufficient funds
```
**解决方案**：检查账户余额，确保有足够的代币

#### 2. 订单不存在
```
Error: order doesn't exist
```
**解决方案**：使用 `dexd query dex list-order` 查看所有订单 ID

#### 3. 订单状态错误
```
Error: wrong order state: expected 'created', got 'approved'
```
**解决方案**：已批准的订单不能再次批准，只能操作状态为 "created" 的订单

#### 4. Gas 不足
```
Error: out of gas
```
**解决方案**：增加 gas 限制
```bash
--gas=300000
# 或使用自动计算
--gas=auto --gas-adjustment=1.5
```

### 重置开发环境

```bash
# 停止链
# Ctrl+C 停止 ignite chain serve

# 清理数据并重新启动
ignite chain serve --reset-once
```

## 网络配置

### 连接到测试网

```bash
# 配置节点连接
dexd config node https://testnet-rpc.example.com:26657

# 配置链 ID
dexd config chain-id dex-testnet-1

# 发送交易
dexd tx dex create-order \
  --source-token="100token" \
  --dest-token="200stake" \
  --from=alice \
  --node=https://testnet-rpc.example.com:26657 \
  --chain-id=dex-testnet-1
```

### 启动多节点网络

```bash
# 启动测试网（单机多节点）
dexd testnet --v 3 --output-dir ./testnet

# 启动各个节点
cd testnet/node0 && dexd start &
cd testnet/node1 && dexd start &
cd testnet/node2 && dexd start &
```

## 参考资料

- [Cosmos SDK 文档](https://docs.cosmos.network)
- [Ignite CLI 文档](https://docs.ignite.com)
- [开发指南](./DEVELOPMENT.md)
- [Protobuf 指南](./PROTOBUF_GUIDE.md)
- [常见问题](./IGNITE_COMMON_ISSUES.md)

## 下一步

- 学习如何[开发新功能](./DEVELOPMENT.md)
- 了解[模块架构](./ARCHITECTURE.md)（如果有）
- 查看[API 文档](../docs/static/openapi.json)