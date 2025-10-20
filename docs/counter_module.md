# 计数器模块说明文档

## 目录
1. [概述](#概述)
2. [功能特性](#功能特性)
3. [数据结构](#数据结构)
4. [消息类型](#消息类型)
5. [查询接口](#查询接口)
6. [权限控制](#权限控制)
7. [使用示例](#使用示例)
8. [API 参考](#api-参考)

## 概述

计数器模块是一个简单的区块链模块，允许每个用户地址拥有自己的计数器。用户可以增加或减少自己的计数器，管理员可以操作任何用户的计数器。

## 功能特性

1. **个人计数器**: 每个地址拥有独立的计数器
2. **自增操作**: 用户可以增加自己的计数器
3. **自减操作**: 用户可以减少自己的计数器
4. **管理员权限**: 管理员可以操作任何用户的计数器
5. **数据持久化**: 计数器状态在区块链上持久化存储
6. **权限控制**: 严格的权限验证确保安全性

## 数据结构

### Counter
```protobuf
message Counter {
  string address = 1;  // 用户地址
  int64 count = 2;     // 计数值
  string creator = 3;  // 创建者地址
}
```

## 消息类型

### Increment (自增)
用户增加自己计数器的值。

```protobuf
message MsgIncrement {
  string creator = 1;  // 创建者地址（必须与目标地址相同）
  string address = 2;  // 目标地址
}
```

### Decrement (自减)
用户减少自己计数器的值。

```protobuf
message MsgDecrement {
  string creator = 1;  // 创建者地址（必须与目标地址相同）
  string address = 2;  // 目标地址
}
```

### AdminIncrement (管理员增加)
管理员增加任意用户计数器的值。

```protobuf
message MsgAdminIncrement {
  string creator = 1;  // 创建者地址（必须是管理员）
  string admin = 2;    // 管理员地址
  string target = 3;   // 目标用户地址
}
```

### AdminDecrement (管理员减少)
管理员减少任意用户计数器的值。

```protobuf
message MsgAdminDecrement {
  string creator = 1;  // 创建者地址（必须是管理员）
  string admin = 2;    // 管理员地址
  string target = 3;   // 目标用户地址
}
```

## 查询接口

### GetCounter (获取计数器)
查询指定地址的计数器值。

```protobuf
message QueryGetCounterRequest {
  string address = 1;  // 查询的地址（可选）
}

message QueryGetCounterResponse {
  Counter counter = 1;  // 计数器信息
}
```

## 权限控制

### 用户操作权限
- 用户只能操作自己的计数器
- 增加和减少操作需要签名验证
- 计数器值不能小于0

### 管理员操作权限
- 管理员可以操作任何用户的计数器
- 管理员身份需要验证
- 管理员操作需要特殊签名

## 使用示例

### 1. 增加自己的计数器
```bash
# 增加 alice 的计数器
planetd tx counter increment cosmos1... --from alice
```

### 2. 减少自己的计数器
```bash
# 减少 alice 的计数器
planetd tx counter decrement cosmos1... --from alice
```

### 3. 管理员增加用户计数器
```bash
# 管理员增加 bob 的计数器
planetd tx counter admin-increment cosmos1admin cosmos1bob --from admin
```

### 4. 管理员减少用户计数器
```bash
# 管理员减少 bob 的计数器
planetd tx counter admin-decrement cosmos1admin cosmos1bob --from admin
```

### 5. 查询计数器
```bash
# 查询 alice 的计数器
planetd q counter get-counter cosmos1...
```

## API 参考

### gRPC 服务

#### Msg 服务
```
rpc Increment(MsgIncrement) returns (MsgIncrementResponse);
rpc Decrement(MsgDecrement) returns (MsgDecrementResponse);
rpc AdminIncrement(MsgAdminIncrement) returns (MsgAdminIncrementResponse);
rpc AdminDecrement(MsgAdminDecrement) returns (MsgAdminDecrementResponse);
```

#### Query 服务
```
rpc GetCounter(QueryGetCounterRequest) returns (QueryGetCounterResponse);
```

### REST API 端点

#### 查询接口
```
GET /example/planet/counter/v1/counter/{address}
```

#### 交易接口
```
POST /example/planet/counter/v1/increment
POST /example/planet/counter/v1/decrement
POST /example/planet/counter/v1/admin-increment
POST /example/planet/counter/v1/admin-decrement
```

## 实现细节

### 存储结构
计数器数据使用 Cosmos SDK 的 Collections API 进行存储：

```go
Counter collections.Item[types.Counter]
```

### 关键实现点

1. **地址验证**: 所有地址在处理前都经过验证
2. **权限检查**: 用户只能操作自己的计数器，管理员可以操作所有计数器
3. **边界检查**: 计数器值不能小于0
4. **错误处理**: 完善的错误处理和用户友好的错误消息
5. **事务性**: 所有操作都是原子性的

## 扩展建议

1. **多计数器支持**: 支持每个用户拥有多个计数器
2. **计数器分组**: 支持计数器按组管理
3. **历史记录**: 记录计数器变更历史
4. **批量操作**: 支持批量增加/减少操作
5. **定时重置**: 支持计数器定时重置功能

## 安全考虑

1. **重放攻击防护**: 使用序列号防止交易重放
2. **权限验证**: 严格验证操作权限
3. **输入验证**: 验证所有输入参数
4. **错误信息**: 避免泄露敏感信息
5. **资源限制**: 防止资源耗尽攻击

## 性能优化

1. **缓存机制**: 对频繁访问的计数器进行缓存
2. **批量处理**: 支持批量操作提高效率
3. **索引优化**: 为查询操作建立合适的索引
4. **存储优化**: 优化存储结构减少空间占用