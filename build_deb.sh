#!/bin/bash

# 设置出错立即停止
set -e

PROJECT_ROOT=~/Code/printer_detecter
GUI_DIR=$PROJECT_ROOT/printer-gui
DEB_DIR=$PROJECT_ROOT/deb-package
OUTPUT_DEB="printer-detecter_1.0.0_amd64.deb"

echo "🚀 开始构建流程..."

# 1. 检查并构建二进制文件
echo "📦 正在编译 Wails 应用..."
cd $GUI_DIR
~/go/bin/wails build

if [ ! -f "build/bin/printer-gui" ]; then
    echo "❌ 编译失败：未找到 printer-gui 二进制文件"
    exit 1
fi
echo "✅ 编译完成"

# 2. 准备 DEB 包目录结构
echo "📂 创建 DEB 包目录结构..."
cd $PROJECT_ROOT
rm -rf $DEB_DIR # 清理旧的构建目录
mkdir -p $DEB_DIR/DEBIAN
mkdir -p $DEB_DIR/usr/local/bin
mkdir -p $DEB_DIR/usr/share/applications
mkdir -p $DEB_DIR/usr/share/icons/hicolor/256x256/apps

# 3. 创建 control 文件
echo "📝 生成 control 文件..."
cat > $DEB_DIR/DEBIAN/control <<EOF
Package: printer-detecter
Version: 1.0.0
Section: utils
Priority: optional
Architecture: amd64
Depends: libgtk-3-0, libwebkit2gtk-4.0-37 | libwebkit2gtk-4.1-0
Maintainer: Developer <developer@example.com>
Description: Printer Feature Detecter
 A cross-platform tool to detect remote printer features via IPP.
 Supports driverless printing detection and supply levels monitoring.
EOF

# 4. 创建 .desktop 文件
echo "🖥️ 生成 desktop 文件..."
cat > $DEB_DIR/usr/share/applications/printer-detecter.desktop <<EOF
[Desktop Entry]
Name=Printer Detecter
Name[zh_CN]=远程打印机探测器
Comment=Detect printer features and driverless support
Exec=/usr/local/bin/printer-gui
Icon=printer-detecter
Terminal=false
Type=Application
Categories=Utility;
EOF

# 5. 复制文件
echo "jq 正在复制文件..."
cp $GUI_DIR/build/bin/printer-gui $DEB_DIR/usr/local/bin/
chmod +x $DEB_DIR/usr/local/bin/printer-gui

# 处理图标
if [ -f "$GUI_DIR/build/appicon.png" ]; then
    cp "$GUI_DIR/build/appicon.png" "$DEB_DIR/usr/share/icons/hicolor/256x256/apps/printer-detecter.png"
else
    echo "⚠️ 警告：未找到 appicon.png，生成一个占位文件"
    touch "$DEB_DIR/usr/share/icons/hicolor/256x256/apps/printer-detecter.png"
fi

# 6. 打包
echo "📦 打包 DEB..."
dpkg-deb --build $DEB_DIR $OUTPUT_DEB

echo "🎉 打包完成！"
echo "生成文件: $PROJECT_ROOT/$OUTPUT_DEB"
echo "安装命令: sudo apt install ./$OUTPUT_DEB"
