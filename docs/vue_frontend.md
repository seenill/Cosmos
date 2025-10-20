# Planet 区块链 Vue 前端界面使用指南

## 目录
1. [概述](#概述)
2. [项目结构](#项目结构)
3. [环境准备](#环境准备)
4. [安装依赖](#安装依赖)
5. [启动开发服务器](#启动开发服务器)
6. [构建生产版本](#构建生产版本)
7. [项目配置](#项目配置)
8. [功能介绍](#功能介绍)
9. [与区块链交互](#与区块链交互)
10. [自定义开发](#自定义开发)

## 概述

Planet 区块链项目包含一个基于 Vue 3 和 Vite 构建的前端界面。该界面使用 TypeScript 开发，集成了现代化的前端工具链，包括：

- Vue 3 Composition API
- TypeScript 类型支持
- Tailwind CSS 样式框架
- Pinia 状态管理
- TanStack Vue Query 数据获取
- Vue Router 路由管理

## 项目结构

```
vue/
├── src/                    # 源代码目录
│   ├── assets/             # 静态资源
│   ├── components/         # Vue 组件
│   ├── def-composables/    # 自定义组合式函数
│   ├── router/             # 路由配置
│   ├── stores/             # 状态存储
│   ├── utils/              # 工具函数
│   ├── views/              # 页面视图
│   ├── App.vue             # 根组件
│   ├── env.ts              # 环境配置
│   └── main.ts             # 入口文件
├── public/                 # 静态资源目录
├── index.html              # HTML 模板
├── package.json            # 项目依赖配置
├── vite.config.ts          # Vite 配置文件
├── tailwind.config.js      # Tailwind 配置文件
└── README.md               # 项目说明文档
```

## 环境准备

### 系统要求
- Node.js 18+ 或更高版本
- pnpm 包管理器（推荐）

### 安装 pnpm
如果尚未安装 pnpm，可以通过以下命令安装：

```bash
npm install -g pnpm
```

## 安装依赖

在启动项目之前，需要安装所有依赖项：

```bash
# 进入 vue 目录
cd vue

# 安装依赖
pnpm install
```

## 启动开发服务器

### 启动区块链后端
在启动前端之前，请确保区块链后端已经运行：

```bash
# 在项目根目录启动区块链
ignite chain serve
```

区块链启动后会监听以下端口：
- REST API: http://localhost:1317
- Tendermint RPC: http://localhost:26657

### 启动前端开发服务器
```bash
# 在 vue 目录中启动开发服务器
pnpm dev
```

默认情况下，开发服务器将在 http://localhost:5173 启动。

### 环境变量配置
前端通过环境变量与区块链后端通信，默认配置如下：

```typescript
// src/env.ts
const apiURL = import.meta.env.VITE_API_COSMOS ?? "http://localhost:1317";
const rpcURL = import.meta.env.VITE_WS_TENDERMINT ?? "http://localhost:26657";
const prefix = import.meta.env.VITE_ADDRESS_PREFIX ?? "cosmos";
```

可以通过创建 `.env` 文件来自定义这些配置：

```bash
# .env
VITE_API_COSMOS=http://localhost:1317
VITE_WS_TENDERMINT=http://localhost:26657
VITE_ADDRESS_PREFIX=cosmos
```

## 构建生产版本

### 构建项目
```bash
# 构建生产版本
pnpm build
```

构建后的文件将位于 `dist/` 目录中。

### 预览生产版本
```bash
# 预览构建后的版本
pnpm preview
```

## 项目配置

### Vite 配置
Vite 配置文件位于 `vite.config.ts`：

```typescript
import { fileURLToPath, URL } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";
import { nodePolyfills } from "vite-plugin-node-polyfills";
import vueDevTools from "vite-plugin-vue-devtools";

export default defineConfig({
  plugins: [
    nodePolyfills({
      globals: {
        Buffer: true,
        global: true,
        process: true,
      },
    }),
    vue(),
    vueDevTools(),
    tailwindcss()
  ],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url))
    },
  },
});
```

### Tailwind 配置
Tailwind 配置文件位于 `tailwind.config.js`，可以根据需要进行自定义。

## 功能介绍

### 当前页面
Vue 前端包含两个主要页面：

1. **Portfolio View** (`/`): 主页，显示用户的钱包信息和资产
2. **Data View** (`/data`): 数据页面，用于与区块链数据交互

### 核心组件
- **IgntAcc**: 账户管理组件，支持 Keplr 钱包连接
- **IgntAccDropdown**: 账户下拉菜单，显示连接状态
- **IgntSend**: 发送代币组件
- **IgntAssets**: 资产显示组件

### 状态管理
使用 Pinia 进行状态管理，主要存储：
- 钱包连接状态
- 用户地址信息
- 资产余额

### 数据获取
使用 TanStack Vue Query 进行数据获取和缓存：
- 自动处理数据获取、缓存和更新
- 支持分页和无限滚动
- 提供加载状态和错误处理

## 与区块链交互

### API 调用
前端通过 REST API 与区块链交互：

```typescript
// 查询账户余额
const { QueryAllBalances } = useCosmosBankV1Beta1();
const query = QueryAllBalances(address.value, {});

// 查询节点信息
const query = useCosmosBaseTendermintV1Beta1();
const nodeInfo = query.ServiceGetNodeInfo({});
```

### 交易发送
通过 Keplr 钱包签署和发送交易：

```typescript
// 发送代币交易
const sendMsgSend = client.CosmosBankV_1Beta_1.tx.sendMsgSend;
await sendMsgSend({ ... });
```

### WebSocket 连接
通过 WebSocket 监听区块链事件：

```typescript
const { wsConnected } = useConnectionStatus();
```

## 自定义开发

### 添加新页面
1. 在 `src/views/` 目录中创建新的 Vue 组件
2. 在 `src/router/index.ts` 中添加路由配置

```typescript
// router/index.ts
const routes = [
  { path: "/", component: PortfolioView },
  { path: "/data", component: DataView },
  { path: "/new-page", component: NewPageView }, // 新增路由
];
```

### 添加新组件
1. 在 `src/components/` 目录中创建新的 Vue 组件
2. 在需要使用的页面中导入并使用

```vue
<script setup lang="ts">
import NewComponent from "@/components/NewComponent.vue";
</script>

<template>
  <NewComponent />
</template>
```

### 添加新功能
1. 创建新的组合式函数（composable）在 `src/def-composables/` 目录中
2. 使用生成的 API 客户端与区块链交互
3. 在组件中使用组合式函数

### 样式定制
通过 Tailwind CSS 类或在 `src/assets/` 目录中添加自定义 CSS 来定制样式。

## 故障排除

### 常见问题

#### 1. 无法连接到区块链
确保区块链后端已经启动并监听正确的端口：
```bash
# 检查端口是否开放
lsof -i :1317
lsof -i :26657
```

#### 2. 依赖安装失败
清理缓存并重新安装：
```bash
pnpm clean
pnpm install
```

#### 3. 类型检查错误
运行类型检查以查看详细错误信息：
```bash
pnpm type-check
```

### 开发工具

#### Vue DevTools
项目集成了 Vue DevTools，可以在浏览器中调试 Vue 应用。

#### ESLint
使用 ESLint 进行代码检查：
```bash
pnpm lint
```

修复代码格式问题：
```bash
pnpm lint:fix
```

## 总结

Planet 区块链的 Vue 前端提供了一个现代化、功能完整的用户界面，支持：

1. **钱包连接**: 通过 Keplr 钱包连接和管理账户
2. **资产查看**: 实时查看账户余额和交易历史
3. **交易发送**: 发送代币和其他区块链操作
4. **数据交互**: 与区块链数据进行交互

通过遵循本文档中的指南，您可以成功启动和使用前端界面，并根据需要进行自定义开发。