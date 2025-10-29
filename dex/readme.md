# DEX - 去中心化交易所区块链

基于 Cosmos SDK 和 Tendermint 构建的去中心化交易所（DEX）区块链，使用 [Ignite CLI](https://ignite.com/cli) 创建。

## 🚀 快速开始

### 启动开发环境

```bash
# 一键启动（推荐）
ignite chain serve
```

`ignite chain serve` 命令会自动完成：
- ✅ 安装 Go 依赖
- ✅ 编译 `dexd` 二进制文件
- ✅ 初始化节点配置
- ✅ 创建预配置账户（alice, bob）
- ✅ 启动本地区块链网络

### 手动构建

```bash
# 安装二进制文件
make install

# 验证安装
dexd version
```

## 📖 功能演示

### 完整交易示例：Alice 和 Bob 的代币交换

#### 场景说明
- **Alice**（卖家）：愿意用 200stake 换取 100token
- **Bob**（买家）：愿意支付 100token 获得 200stake

#### 步骤 1：Alice 创建订单

```bash
# 语法：create-order [source-token] [dest-token] [state] [buyer]
# 注意：创建订单时，Alice 的 200stake 会被自动锁定到模块账户
dexd tx dex create-order 100token 200stake created "" \
  --from=alice \
  --chain-id=dex \
  --yes
```

**说明**：
- Alice 创建订单时，200stake 会从她的账户转移到 DEX 模块账户进行托管
- 这确保了代币安全，防止卖家在交易完成前转移代币

**输出示例：**
```
txhash: ABC123DEF456...
code: 0
```

#### 步骤 2：查询订单

```bash
# 查看所有订单
dexd query dex list-order

# 查看特定订单（假设 ID 为 1）
dexd query dex show-order 1
```

**输出示例：**
```yaml
order:
  id: "1"
  source_token:
    denom: token
    amount: "100"
  dest_token:
    denom: stake
    amount: "200"
  state: created
  creator: cosmos1...alice
  buyer: ""
```

#### 步骤 3：Bob 批准订单

```bash
# 注意：订单 ID 从 0 开始，第一个订单的 ID 是 0
dexd tx dex approve-order 0 \
  --from=bob \
  --chain-id=dex \
  --gas=auto \
  --gas-prices=0.025stake \
  --yes
```

**执行过程：**
1. ✅ 验证订单存在且状态为 "created"
2. ✅ Bob 支付 100token → Alice
3. ✅ 模块账户释放 200stake（之前锁定的）→ Bob
4. ✅ 订单状态更新为 "approved"，记录买家信息

#### 步骤 4：验证结果

```bash
# 查看订单状态（应显示 approved）
dexd query dex show-order 0

# 查看 Alice 余额（应增加 100token）
dexd query bank balances $(dexd keys show alice -a)

# 查看 Bob 余额（应增加 200stake，减少 100token）
dexd query bank balances $(dexd keys show bob -a)
```

## 💰 预配置账户

根据 `config.yml`，开发环境已预配置以下测试账户：

| 账户 | Token | Stake | 说明 |
|------|-------|-------|------|
| alice | 20,000 | 200,000,000 | 验证者账户 |
| bob | 10,000 | 100,000,000 | 普通账户 + 水龙头 |

## 🛠️ 常用命令

### 订单管理

```bash
# 创建订单
# 语法：create-order [source-token] [dest-token] [state] [buyer]
dexd tx dex create-order [amount][denom] [amount][denom] created "" \
  --from=[account] \
  --chain-id=dex \
  --yes

# 批准订单
dexd tx dex approve-order [order-id] \
  --from=[buyer] \
  --chain-id=dex \
  --yes

# 取消订单
dexd tx dex cancel-order [order-id] \
  --from=[creator] \
  --chain-id=dex \
  --yes

# 更新订单
# 语法：update-order [id] [source-token] [dest-token] [state] [buyer]
dexd tx dex update-order [order-id] [amount][denom] [amount][denom] created "" \
  --from=[creator] \
  --chain-id=dex \
  --yes

# 删除订单
dexd tx dex delete-order [order-id] \
  --from=[creator] \
  --chain-id=dex \
  --yes
```

### 查询命令

```bash
# 查询所有订单
dexd query dex list-order

# 查询特定订单
dexd query dex show-order [order-id]

# 查询模块参数
dexd query dex params

# 查询账户余额
dexd query bank balances [address]

# 查询交易详情
dexd query tx [txhash]
```

### 账户操作

```bash
# 列出所有账户
dexd keys list

# 查看账户地址
dexd keys show [name] -a

# 创建新账户
dexd keys add [name]

# 恢复账户
dexd keys add [name] --recover
```

## 📚 更多示例

### 示例 1：多笔交易

```bash
# Alice 创建多个订单（订单 ID 从 0 开始）
dexd tx dex create-order 50token 150stake created "" --from=alice --chain-id=dex --yes
dexd tx dex create-order 75token 225stake created "" --from=alice --chain-id=dex --yes

# Bob 批准第一个订单（ID=0）
dexd tx dex approve-order 0 --from=bob --chain-id=dex --yes

# Alice 取消第二个订单（ID=1）
dexd tx dex cancel-order 1 --from=alice --chain-id=dex --yes
```

### 示例 2：查询过滤

```bash
# 使用 jq 过滤特定状态的订单
dexd query dex list-order --output json | jq '.orders[] | select(.state=="created")'

# 查询特定创建者的订单
ALICE_ADDR=$(dexd keys show alice -a)
dexd query dex list-order --output json | jq ".orders[] | select(.creator==\"$ALICE_ADDR\")"
```

## 🔧 配置

### 修改 config.yml

项目使用 `config.yml` 进行配置：

```yaml
version: 1
validation: sovereign
default_denom: stake
accounts:
- name: alice
  coins:
  - 20000token
  - 200000000stake
- name: bob
  coins:
  - 10000token
  - 100000000stake
```

详细配置说明请参考 [Ignite CLI 文档](https://docs.ignite.com)。

## 📖 文档

- [完整使用指南](docs/USAGE_GUIDE.md) - 详细的命令使用和交易示例
- [开发指南](docs/DEVELOPMENT.md) - 开发和贡献指南
- [Protobuf 指南](docs/PROTOBUF_GUIDE.md) - Protocol Buffers 使用说明
- [常见问题](docs/IGNITE_COMMON_ISSUES.md) - Ignite CLI 常见问题

## 🧪 测试

```bash
# 运行单元测试
make test-unit

# 运行所有测试
make test

# 运行测试并生成覆盖率报告
make test-cover

# 运行基准测试
make bench
```

## 🐛 故障排除

### 常见错误

| 错误 | 原因 | 解决方法 |
|------|------|---------|
| `insufficient funds` | 余额不足 | 检查账户余额 |
| `order doesn't exist` | 订单不存在 | 使用 `list-order` 查看有效订单 |
| `wrong order state` | 订单状态错误 | 只能操作 "created" 状态的订单 |
| `out of gas` | Gas 不足 | 使用 `--gas=auto` 或增加 gas 限制 |

### 重置开发环境

```bash
# 停止链（Ctrl+C）然后重新启动
ignite chain serve --reset-once
```

## 🚀 发布

创建新版本：

```bash
git tag v0.1.0
git push origin v0.1.0
```

标签推送后会自动创建 draft release。

## 🏗️ 项目结构

```
dex/
├── app/                    # 应用配置
├── cmd/dexd/              # CLI 命令
├── proto/                 # Protocol Buffer 定义
├── x/dex/                 # DEX 模块
│   ├── keeper/           # 业务逻辑
│   ├── types/            # 类型定义
│   └── module/           # 模块配置
├── docs/                  # 文档
├── testutil/             # 测试工具
├── config.yml            # 链配置
├── go.mod                # Go 依赖
└── Makefile              # 构建脚本
```

## 📚 学习资源

- [Cosmos SDK 文档](https://docs.cosmos.network) - Cosmos SDK 官方文档
- [Ignite CLI 文档](https://docs.ignite.com) - Ignite CLI 使用指南
- [Ignite 教程](https://docs.ignite.com/guide) - 逐步教程
- [开发者社区](https://discord.com/invite/ignitecli) - Discord 社区

## 📄 许可证

本项目使用 Apache 2.0 许可证。

## 🤝 贡献

欢迎贡献！请查看 [DEVELOPMENT.md](docs/DEVELOPMENT.md) 了解如何参与项目开发。
