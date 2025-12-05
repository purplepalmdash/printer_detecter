#!/bin/bash
set -e

PROJECT_ROOT=$(pwd)
OUTPUT_DIR=$PROJECT_ROOT/dist
mkdir -p $OUTPUT_DIR

echo "🐳 开始 Docker 跨版本构建流程..."

# --- 1. 构建 Ubuntu 20.04 版本 ---
echo "🏗️ [1/2] 构建 Ubuntu 20.04 环境镜像..."
docker build -t wails-builder-2004 -f build-docker/Dockerfile.2004 .

echo "🔨 [1/2] 在 Ubuntu 20.04 容器中编译..."
# 挂载当前目录到 /app，挂载 output 目录到 /output
# 注意：需要设置 Go Module 代理以防容器内网络慢
docker run --rm \
    -v "$PROJECT_ROOT":/app \
    -v "$OUTPUT_DIR":/output \
    -e GOPROXY=https://goproxy.cn,direct \
    wails-builder-2004

# --- 2. 构建 Ubuntu 24.04 版本 ---
echo "🏗️ [2/2] 构建 Ubuntu 24.04 环境镜像..."
docker build -t wails-builder-2404 -f build-docker/Dockerfile.2404 .

echo "🔨 [2/2] 在 Ubuntu 24.04 容器中编译..."
docker run --rm \
    -v "$PROJECT_ROOT":/app \
    -v "$OUTPUT_DIR":/output \
    -e GOPROXY=https://goproxy.cn,direct \
    wails-builder-2404

echo "✅ 二进制文件编译完成！位于 dist/ 目录:"
ls -lh $OUTPUT_DIR

# --- 3. 打包 DEB ---
# 定义一个辅助函数来打包
package_deb() {
    local BIN_NAME=$1
    local DEB_SUFFIX=$2
    local WEBKIT_DEP=$3
    
    echo "📦 正在打包 $BIN_NAME -> $DEB_SUFFIX ..."
    
    local BUILD_DIR=$PROJECT_ROOT/deb_temp_$DEB_SUFFIX
    rm -rf $BUILD_DIR
    mkdir -p $BUILD_DIR/DEBIAN
    mkdir -p $BUILD_DIR/usr/local/bin
    mkdir -p $BUILD_DIR/usr/share/applications
    mkdir -p $BUILD_DIR/usr/share/icons/hicolor/256x256/apps
    
    # 复制二进制文件 (重命名为统一的 printer-gui，方便 desktop 文件调用)
    cp $OUTPUT_DIR/$BIN_NAME $BUILD_DIR/usr/local/bin/printer-gui
    chmod +x $BUILD_DIR/usr/local/bin/printer-gui
    
    # 复制图标
    if [ -f "$PROJECT_ROOT/printer-gui/build/appicon.png" ]; then
        cp "$PROJECT_ROOT/printer-gui/build/appicon.png" "$BUILD_DIR/usr/share/icons/hicolor/256x256/apps/printer-detecter.png"
    else
        touch "$BUILD_DIR/usr/share/icons/hicolor/256x256/apps/printer-detecter.png"
    fi
    
    # Desktop 文件
    cat > $BUILD_DIR/usr/share/applications/printer-detecter.desktop <<EOF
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

    # Control 文件
    cat > $BUILD_DIR/DEBIAN/control <<EOF
Package: printer-detecter
Version: 1.0.0
Section: utils
Priority: optional
Architecture: amd64
Depends: libgtk-3-0, $WEBKIT_DEP
Maintainer: Developer <developer@example.com>
Description: Printer Feature Detecter ($DEB_SUFFIX)
 A cross-platform tool to detect remote printer features via IPP.
EOF

    # 生成 DEB
    # 使用 -Zgzip 强制使用 gzip 压缩，以兼容不支持 zstd 的旧版 dpkg (如国产操作系统)
    dpkg-deb -Zgzip --build $BUILD_DIR "$PROJECT_ROOT/printer-detecter_1.0.0_amd64_$DEB_SUFFIX.deb"
    rm -rf $BUILD_DIR
}

# 打包 Legacy (20.04)
package_deb "printer-gui-ubuntu2004" "legacy" "libwebkit2gtk-4.0-37"

# 打包 Modern (24.04)
package_deb "printer-gui-ubuntu2404" "noble" "libwebkit2gtk-4.1-0"

echo "🎉 全部完成！生成的 DEB 包:"
ls -lh *.deb
