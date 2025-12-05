package main

import (
	"context"
	"fmt"
	"changeme/pkg/detector" // 导入我们的探测器包
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// DetectPrinter 是暴露给前端调用的核心方法
func (a *App) DetectPrinter(ip string) (*detector.PrinterInfo, error) {
	fmt.Printf("前端请求探测 IP: %s\n", ip)
	info, err := detector.DetectPrinterFeatures(ip)
	if err != nil {
		return nil, err
	}
	return info, nil
}