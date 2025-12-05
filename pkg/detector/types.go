package detector

// PrinterInfo 存储探测到的打印机特性
type PrinterInfo struct {
	Name                string   // 打印机名称
	IPPVersions         []string // 支持的 IPP 版本
	DocumentFormats     []string // 支持的文档格式，例如 "application/pdf", "image/urf"
	DriverlessSupported bool     // 是否支持无驱动打印
	OtherFeatures       []string // 其他探测到的特性
}
