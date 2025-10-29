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