# Planet Blockchain 使用文档

## 目录
1. [环境准备](#环境准备)
2. [项目启动](#项目启动)
3. [命令行交互](#命令行交互)
4. [API 接口使用](#api-接口使用)
5. [模块功能说明](#模块功能说明)
6. [测试脚本](#测试脚本)

## 环境准备

### 系统要求
- Go 1.21+
- Ignite CLI v29.6.1+

### 安装 Ignite CLI
```bash
curl https://get.ignite.com/cli! | bash
```

### 验证安装
```bash
ignite version
```

## 项目启动

### 启动开发网络
```bash
cd planet
ignite chain serve
```

该命令将：
1. 安装项目依赖
2. 构建区块链二进制文件
3. 初始化单节点测试网络
4. 启动区块链服务

### 服务端点
启动后，可以通过以下端点访问服务：
- Tendermint RPC: http://localhost:26657
- REST API: http://localhost:1317
- Token faucet: http://localhost:4500

## 命令行交互

### 账户管理

#### 查看账户列表
```bash
planetd keys list
```

#### 查看特定账户地址
```bash
planetd keys show alice -a
```

#### 添加新账户
```bash
planetd keys add bob
```

### 代币操作

#### 查询账户余额
```bash
planetd q bank balances $(planetd keys show alice -a)
```

#### 转账
```bash
planetd tx bank send alice $(planetd keys show bob -a) 1000000uatom --from alice
```

### 博客模块操作

#### 创建文章
```bash
planetd tx blog create-post "文章标题" "文章内容" "作者" --from alice
```

#### 查询文章
```bash
planetd q blog get-post
```

#### 更新文章
```bash
planetd tx blog update-post "新标题" "新内容" "作者" --from alice
```

#### 删除文章
```bash
planetd tx blog delete-post --from alice
```

### 计数器模块操作

#### 增加自己的计数器
```bash
planetd tx counter increment $(planetd keys show alice -a) --from alice
```

#### 减少自己的计数器
```bash
planetd tx counter decrement $(planetd keys show alice -a) --from alice
```

#### 管理员增加他人计数器
```bash
planetd tx counter admin-increment $(planetd keys show alice -a) $(planetd keys show bob -a) --from alice
```

#### 管理员减少他人计数器
```bash
planetd tx counter admin-decrement $(planetd keys show alice -a) $(planetd keys show bob -a) --from alice
```

#### 查询计数器
```bash
planetd q counter get-counter $(planetd keys show alice -a)
```

#### 查询模块参数
```bash
planetd q counter params
```

### 交易参数说明

所有交易命令都支持以下常用参数：
- `--from`: 指定签名账户
- `--chain-id`: 指定链ID（默认为planet）
- `-y`: 自动确认交易
- `--gas`: 指定gas限制
- `--fees`: 指定交易费用

## API 接口使用

### 查询接口

#### 获取文章
```bash
curl -s http://localhost:1317/planet/blog/v1/post
```

#### 获取账户余额
```bash
curl -s http://localhost:1317/cosmos/bank/v1beta1/balances/$(planetd keys show alice -a)
```

#### 获取区块信息
```bash
curl -s http://localhost:1317/cosmos/base/tendermint/v1beta1/blocks/latest
```

#### 获取计数器信息
```bash
curl -s http://localhost:1317/example/planet/counter/v1/counter/$(planetd keys show alice -a)
```

#### 获取计数器模块参数
```bash
curl -s http://localhost:1317/example/planet/counter/v1/params
```

### 交易接口

#### 广播交易
```bash
# 首先创建交易
planetd tx blog create-post "API测试文章" "通过API创建的文章" "测试作者" --from alice --generate-only > tx.json

# 签名交易
planetd tx sign tx.json --from alice > signed_tx.json

# 广播交易
planetd tx broadcast signed_tx.json
```

## 模块功能说明

### 博客模块 (Blog Module)

#### 数据结构
```protobuf
message Post {
  string title = 1;
  string content = 2;
  string author = 3;
  string creator = 4;
}
```

#### 支持的操作
1. **CreatePost**: 创建新文章
2. **UpdatePost**: 更新现有文章
3. **DeletePost**: 删除文章
4. **GetPost**: 查询文章

#### 权限控制
- 只有文章创建者才能更新或删除文章
- 任何用户都可以查询文章
- 创建文章需要签名账户

### 计数器模块 (Counter Module)

#### 数据结构
```protobuf
message Counter {
  string address = 1;
  int64 count = 2;
  string creator = 3;
}
```

#### 支持的操作
1. **Increment**: 增加自己的计数器
2. **Decrement**: 减少自己的计数器
3. **AdminIncrement**: 管理员增加任意用户计数器
4. **AdminDecrement**: 管理员减少任意用户计数器
5. **GetCounter**: 查询指定地址的计数器
6. **Params**: 查询模块参数

#### 权限控制
- 用户只能操作自己的计数器（Increment/Decrement）
- 管理员可以操作任意用户的计数器（AdminIncrement/AdminDecrement）
- 查询操作对所有用户开放
- 所有操作都需要签名账户

#### 功能特性
- 每个地址拥有独立的计数器
- 计数值不能小于0（边界检查）
- 支持管理员操作其他用户计数器
- 提供完整的CLI和REST API接口

### 内置模块

#### Auth 模块
管理账户和身份验证

#### Bank 模块
处理代币转账和余额查询

#### Staking 模块
处理权益证明相关功能

#### Gov 模块
链上治理功能

## 测试脚本

### 运行测试脚本
```bash
./scripts/test_blog.sh
```

### 测试脚本内容
```bash
#!/bin/bash

# Planet Blockchain - Blog Module 测试脚本

echo "=== Planet Blockchain Blog Module 测试 ==="

# 启动区块链（在后台）
echo "启动区块链..."
ignite chain serve > /dev/null 2>&1 &
BLOCKCHAIN_PID=$!

# 等待区块链启动
sleep 10

# 获取账户地址
echo "获取测试账户..."
ALICE=$(planetd keys show alice -a)
BOB=$(planetd keys show bob -a)

echo "Alice 地址: $ALICE"
echo "Bob 地址: $BOB"

# 为账户添加一些代币
echo "为账户添加代币..."
planetd tx bank send alice $BOB 1000000uatom --from alice --chain-id planet -y > /dev/null 2>&1

# 创建一篇博客文章
echo "创建博客文章..."
planetd tx blog create-post "我的第一篇博客" "这是我的第一篇博客文章内容。" "Alice" --from alice --chain-id planet -y > /dev/null 2>&1

# 等待交易确认
sleep 5

# 查询文章
echo "查询博客文章..."
planetd q blog get-post

# 更新文章
echo "更新博客文章..."
planetd tx blog update-post "我的更新博客" "这是更新后的博客文章内容。" "Alice" --from alice --chain-id planet -y > /dev/null 2>&1

# 等待交易确认
sleep 5

# 再次查询文章
echo "查询更新后的博客文章..."
planetd q blog get-post

# 停止区块链
echo "停止区块链..."
kill $BLOCKCHAIN_PID

echo "测试完成！"
```

## 故障排除

### 常见问题

#### 端口占用
如果启动时出现端口占用错误：
```bash
# 查看占用端口的进程
lsof -i :4500

# 杀死占用进程
kill -9 <进程ID>

# 重新启动
ignite chain serve
```

#### 依赖安装失败
```bash
# 清理缓存
go clean -modcache

# 重新安装依赖
go mod tidy
```

#### 交易失败
检查以下几点：
1. 账户是否有足够余额支付手续费
2. 签名账户是否正确
3. 链ID是否正确

### 日志查看
```bash
# 查看区块链日志
tail -f ~/.planet/validator0.log
```

## 开发扩展

### 添加新模块
```bash
ignite scaffold module <模块名>
```

### 添加新消息类型
```bash
ignite scaffold single <类型名> <字段1>:<类型1> <字段2>:<类型2> --module <模块名>
```

### 添加新查询接口
```bash
ignite scaffold query <查询名> <参数1>:<类型1> <参数2>:<类型2> --response <返回字段1>:<类型1> --module <模块名>
```

## 进一步学习资源

- [Cosmos SDK 官方文档](https://docs.cosmos.network)
- [Ignite CLI 文档](https://docs.ignite.com)
- [Cosmos SDK 中文文档](https://learnblockchain.cn/docs/cosmos/)