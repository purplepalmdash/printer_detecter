package detector

// Marker 代表一个耗材（墨盒/硒鼓）
type Marker struct {
	Name  string // 名称，例如 "Black Toner"
	Level int    // 剩余量，0-100。注意：-1, -2, -3 可能代表特殊状态（未知、非空、满）
	Type  string // 类型，例如 "toner", "ink"
	Color string // 颜色代码，例如 "#000000"
}

// PrinterInfo 存储探测到的打印机特性
type PrinterInfo struct {
	Name                string   // 打印机名称
	IPPVersions         []string // 支持的 IPP 版本
	DocumentFormats     []string // 支持的文档格式
	DriverlessSupported bool     // 是否支持无驱动打印
	OtherFeatures       []string // 其他探测到的特性
	Markers             []Marker // 耗材信息列表
}