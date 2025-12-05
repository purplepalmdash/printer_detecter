#!/bin/bash

# 设置出错立即停止
set -e

PROJECT_ROOT=$(pwd)
GUI_DIR=$PROJECT_ROOT/printer-gui

echo "🚀 开始构建 Windows 版本..."

# 1. 检查并安装依赖 (NSIS 和 MinGW)
echo "🔧 检查构建依赖..."
if ! command -v makensis &> /dev/null; then
    echo "⚠️ 未检测到 NSIS，正在安装..."
    sudo apt-get update
    sudo apt-get install -y nsis
fi

if ! dpkg -s mingw-w64 &> /dev/null; then
    echo "⚠️ 未检测到 MinGW-w64，正在安装..."
    sudo apt-get install -y mingw-w64
fi

# 2. 执行 Wails 构建
echo "📦 正在编译 Windows 可执行文件及安装包..."
cd $GUI_DIR

# -platform windows/amd64: 指定构建 Windows 64位版本
# -nsis: 生成安装包
# -clean: 清理旧的构建文件
~/go/bin/wails build -platform windows/amd64 -nsis -clean

echo "🎉 Windows 构建完成！"
echo "📂 输出文件位于: $GUI_DIR/build/bin/"
ls -lh $GUI_DIR/build/bin/*.exe
