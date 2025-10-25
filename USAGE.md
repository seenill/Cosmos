# Planet Blockchain 使用文档

## 目录
1. [启动区块链](#启动区块链)
2. [账户管理](#账户管理)
3. [Counter 模块](#counter-模块)
4. [Planet 模块](#planet-模块)
5. [API 接口](#api-接口)
6. [测试脚本](#测试脚本)

## 启动区块链

启动本地测试网络：

```bash
ignite chain serve
```

这将启动一个包含以下预配置账户的本地测试网络：
- alice (包含代币)
- bob (包含代币)

## 账户管理

### 列出所有账户
```bash
planetd keys list
```

### 查询账户余额
```bash
planetd q bank balances [address]
```

## Counter 模块

Counter 模块是一个简单的计数器示例模块。

### 增加计数
```bash
planetd tx counter add-count --from alice
```

### 查询计数
```bash
planetd q counter get-count
```

## Planet 模块

Planet 模块是主业务模块。

### 发送消息
```bash
planetd tx planet send-message "Hello, World!" --from alice
```

### 查询消息
```bash
planetd q planet get-message
```

## API 接口

### 查询计数器
```bash
curl -s http://localhost:1317/planet/counter/v1/count
```

### 查询消息
```bash
curl -s http://localhost:1317/planet/planet/v1/message
```

## 测试脚本

项目包含以下测试脚本：

### 运行 Counter 模块测试
```bash
# 直接运行测试脚本
./scripts/test_counter.sh
```

### 手动测试 Counter 模块

1. 增加计数：
   ```bash
   planetd tx counter add-count --from alice
   ```

2. 查询当前计数：
   ```bash
   planetd q counter get-count
   ```

这些测试脚本可以帮助验证模块功能是否正常工作。
