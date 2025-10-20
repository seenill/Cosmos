# Planet Blockchain

Planet 是一个基于 Cosmos SDK 和 Tendermint 构建的区块链应用，使用 [Ignite CLI](https://ignite.com/cli) 创建。

## 项目概述

这个项目演示了如何使用 Ignite CLI 快速构建一个自定义的区块链应用。我们创建了一个简单的博客系统，包含文章和评论功能。

## 项目结构

```
planet/
├── app/                 # 应用程序配置和初始化
├── cmd/                 # 命令行接口
├── docs/                # 文档
├── proto/               # Protocol Buffer 定义
├── x/
│   ├── planet/          # 默认模块
│   └── blog/            # 博客模块
│       ├── keeper/      # 状态管理
│       ├── types/       # 数据类型定义
│       └── module/      # 模块定义
├── config.yml           # 配置文件
└── readme.md            # 项目说明
```

## 博客模块

博客模块包含以下功能：

1. **文章 (Post)**
   - 标题 (title)
   - 内容 (content)
   - 作者 (author)

2. **评论 (Comment)**
   - 文章ID (postID)
   - 内容 (content)
   - 作者 (author)

## 快速开始

### 启动区块链

```bash
ignite chain serve
```

该命令会安装依赖、构建、初始化并在开发模式下启动区块链。

### 与区块链交互

启动后，可以通过以下端点与区块链交互：

- Tendermint RPC: http://localhost:26657
- REST API: http://localhost:1317
- Token faucet: http://localhost:4500

### 创建文章

```bash
# 使用 CLI 创建文章
planetd tx blog create-post "文章标题" "文章内容" "作者" --from alice
```

### 查询文章

```bash
# 查询文章
planetd q blog get-post
```

## 配置

开发中的区块链可以通过 `config.yml` 进行配置。更多信息请参见 [Ignite CLI 文档](https://docs.ignite.com)。

## 前端界面

Ignite CLI 还提供了前端脚手架功能（基于 Vue），可以帮助您快速为区块链构建 Web 前端：

```bash
ignite scaffold vue
```

该命令可以在您的区块链项目中运行。

## 学习资源

- [Ignite CLI](https://ignite.com/cli)
- [Cosmos SDK 文档](https://docs.cosmos.network)
- [Tutorials](https://docs.ignite.com/guide)