package main

import (
	"fmt"
	"log"
	"os"

	"github.com/your-username/printer_detecter/pkg/detector" // 假设你的项目模块路径是这样
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <printer_ip>")
		os.Exit(1)
	}

	printerIP := os.Args[1]
	fmt.Printf("开始探测打印机 IP: %s\n", printerIP)

	info, err := detector.DetectPrinterFeatures(printerIP)
	if err != nil {
		log.Fatalf("探测失败: %v", err)
	}

	fmt.Println("\n--- 探测结果 ---")
	fmt.Printf("打印机名称: %s\n", info.Name)
	fmt.Printf("IPP 版本支持: %v\n", info.IPPVersions)
	fmt.Printf("支持的文档格式: %v\n", info.DocumentFormats)
	fmt.Printf("支持无驱动打印: %t\n", info.DriverlessSupported)
	fmt.Printf("额外特性: %v\n", info.OtherFeatures)

	if info.DriverlessSupported {
		fmt.Println("\n✅ 这台打印机支持无驱动打印！")
	} else {
		fmt.Println("\n❌ 这台打印机可能不支持无驱动打印。 ולא")
	}
}