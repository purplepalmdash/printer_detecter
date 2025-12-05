# Printer Detecter (Go + Wails 跨平台打印机特性探测器)

## 项目简介
这是一个跨平台（Windows/Linux）的远程打印机特性探测器。它可以自动探测指定 IP 地址的打印机是否支持“无驱动打印”（Driverless Printing），并列出其支持的文档格式和 IPP 版本。

本项目后端采用 [Go (Golang)](https://go.dev/)，前端 UI 将采用 [Wails](https://wails.io/) (目前处于核心逻辑验证阶段)。

## 环境准备 (Ubuntu 22.04)

在开始之前，请确保你的 Ubuntu 22.04 系统已经安装了 Go 语言环境。

### 1. 安装 Go 语言
如果你的系统尚未安装 Go，请按照以下步骤安装：

```bash
# 移除旧版本（如果存在）
sudo rm -rf /usr/local/go

# 下载 Go 1.21 或更高版本 (Wails 推荐)
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz

# 解压到 /usr/local
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz

# 配置环境变量 (添加到 ~/.bashrc 或 ~/.profile)
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

### 2. 安装系统依赖
虽然核心逻辑验证（当前阶段）只需要 Go，但为了后续的 Wails UI 开发，建议现在就安装好必要的依赖库：

```bash
sudo apt update
sudo apt install build-essential libgtk-3-dev libwebkit2gtk-4.0-dev
```

## 项目构建与运行

### 1. 获取代码
将本项目代码下载或克隆到本地。

### 2. 初始化依赖
在项目根目录下运行以下命令，下载项目所需的 Go 依赖包：

```bash
go mod tidy
```

*注意：如果遇到网络问题无法下载依赖，可以配置 Go Proxy：*
```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

### 3. 运行探测器 (CLI 模式)
目前我们完成的是核心探测逻辑的命令行版本。你可以通过以下命令来探测局域网内的打印机。

**语法：**
```bash
go run main.go <打印机IP地址>
```

**示例：**
假设你有一台打印机的 IP 地址是 `192.168.1.100`，运行：

```bash
go run main.go 192.168.1.100
```

### 4. 预期输出
如果探测成功，你将看到类似以下的输出：

```text
开始探测打印机 IP: 192.168.1.100
尝试连接 IPP 服务: http://192.168.1.100:631/ipp/print
成功从 http://192.168.1.100:631/ipp/print 获取 IPP 响应。

--- 探测结果 ---
打印机名称: HP_LaserJet_Pro_M402dn
IPP 版本支持: [1.0 1.1 2.0]
支持的文档格式: [application/pdf image/urf image/jpeg application/octet-stream]
支持无驱动打印: true
额外特性: [printer-state: [3] printer-state-reasons: [none] ...]

✅ 这台打印机支持无驱动打印！
```

如果探测失败（例如 IP 错误或打印机不支持 IPP），将会显示错误信息。

## 下一步计划
- 集成 [Wails](https://wails.io/) 框架。
- 开发图形用户界面 (GUI)。
- 实现更友好的结果展示。
