# Planet Blockchain 项目结构

## 总体结构

```
planet/
├── app/                 # 应用程序配置和初始化
│   ├── app.go           # 主应用结构
│   ├── app_config.go    # 应用配置
│   └── ...
├── cmd/                 # 命令行接口
│   └── planetd/
│       └── main.go      # 应用入口点
├── docs/                # 文档
├── proto/               # Protocol Buffer 定义
│   ├── planet/
│   │   ├── blog/
│   │   │   └── v1/
│   │   │       ├── post.proto    # 文章消息定义
│   │   │       ├── comment.proto # 评论消息定义
│   │   │       ├── query.proto   # 查询服务定义
│   │   │       └── tx.proto      # 交易消息定义
│   │   └── planet/
│   │       └── v1/
│   └── ...
├── x/                   # 模块目录
│   ├── blog/            # 博客模块
│   │   ├── keeper/      # 状态管理
│   │   │   ├── keeper.go         # Keeper 结构
│   │   │   ├── query.go          # 查询服务实现
│   │   │   ├── query_post.go     # 文章查询实现
│   │   │   ├── msg_server.go     # 消息服务
│   │   │   └── msg_server_post.go # 文章消息处理
│   │   ├── types/       # 数据类型定义
│   │   │   ├── keys.go           # 存储键定义
│   │   │   ├── post.pb.go        # 文章类型 (生成)
│   │   │   ├── query.pb.go       # 查询类型 (生成)
│   │   │   └── tx.pb.go          # 交易类型 (生成)
│   │   └── module/      # 模块定义
│   │       └── module.go # 模块接口实现
│   └── planet/          # 默认模块
├── config.yml           # 配置文件
├── go.mod               # Go 模块定义
├── go.sum               # Go 依赖校验和
├── Makefile             # 构建脚本
└── readme.md            # 项目说明
```

## 核心组件说明

### 1. app/ 目录
包含应用程序的主要配置和初始化逻辑。

### 2. cmd/ 目录
包含命令行接口的入口点。

### 3. proto/ 目录
包含 Protocol Buffer 定义文件：
- `post.proto`: 定义文章数据结构
- `comment.proto`: 定义评论数据结构
- `query.proto`: 定义查询服务接口
- `tx.proto`: 定义交易消息

### 4. x/blog/ 目录
自定义博客模块：

#### keeper/
- `keeper.go`: 管理模块状态的核心结构
- `query_post.go`: 实现文章查询功能
- `msg_server_post.go`: 处理文章创建、更新、删除操作

#### types/
- `keys.go`: 定义存储键
- `*.pb.go`: 由 proto 文件生成的 Go 类型

#### module/
- `module.go`: 实现 Cosmos SDK 模块接口

## 数据流

1. **查询流程**:
   ```
   Client → gRPC/REST → Query Service → Keeper → State Store
   ```

2. **交易流程**:
   ```
   Client → gRPC/REST → Msg Service → Keeper → State Store
   ```

## API 端点

### 查询端点
- `GET /planet/blog/v1/post` - 获取文章

### 交易端点
- `POST /planet/blog/v1/post` - 创建文章
- `PUT /planet/blog/v1/post` - 更新文章
- `DELETE /planet/blog/v1/post` - 删除文章