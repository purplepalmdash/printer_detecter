package detector

import (
	"bytes"
	"errors"
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/phin1x/go-ipp"
)

const (
	ippPort = "631"
)

// translateAttributeName 保持不变
func translateAttributeName(name string) string {
	switch name {
	case "printer-name":
		return "打印机名称"
	case "ipp-versions-supported":
		return "IPP版本支持"
	case "document-format-supported":
		return "支持的文档格式"
	case "printer-make-and-model":
		return "型号"
	case "printer-state":
		return "状态"
	case "color-supported":
		return "支持彩色打印"
	case "printer-info":
		return "打印机信息"
	case "printer-location":
		return "打印机位置"
	case "Source URL":
		return "来源URL"
	default:
		return name
	}
}

// translateMarkerType 保持不变
func translateMarkerType(markerType string) string {
	switch strings.ToLower(markerType) {
	case "toner":
		return "硒鼓"
	case "ink":
		return "墨盒"
	case "waste-toner":
		return "废粉盒"
	case "opc":
		return "感光鼓"
	default:
		return markerType
	}
}

// DetectPrinterFeatures 探测指定 IP 地址打印机的特性
func DetectPrinterFeatures(printerIP string) (*PrinterInfo, error) {
	printerInfo := &PrinterInfo{
		Name:                "未知",
		IPPVersions:         []string{},
		DocumentFormats:     []string{},
		DriverlessSupported: false,
		OtherFeatures:       []string{},
		Markers:             []Marker{},
	}

	// 尝试常见的 IPP 路径
	ippPaths := []string{
		"/ipp/print", 
		"/ipp/printer", 
		"/ipp", 
		"/printers/print",
		"/printers/printer",
		"/.printer",      
		"/ipp/port1",     
		"/ipp/lp",        
	}

	var response *ipp.Response
	var err error
	var successPath string
	
	// 状态标记
	var found401 bool = false
	var connectionRefused bool = false

	for _, path := range ippPaths {
		targetURL := fmt.Sprintf("http://%s:%s%s", printerIP, ippPort, path)
		
		response, err = sendIPPRequest(targetURL)
		
		if err == nil && response != nil {
			if response.StatusCode >= 0 && response.StatusCode <= 2 {
				fmt.Printf("成功从 %s 获取 IPP 响应。\n", targetURL)
				successPath = targetURL
				break
			}
		} else if err != nil {
			// 分析错误类型，提供更友好的反馈
			// 使用 errors.Is 进行跨平台、跨语言的错误类型判断
			
			// 1. 检查 401 Unauthorized (这是 HTTP 协议层面的，依然需要字符串匹配或状态码检查)
			// 由于 go-ipp 或 net/http 可能会把状态码包装在 error string 里，这里保留字符串检查作为辅助，
			// 但最好的方式是在上面 response.StatusCode 里处理。如果 err 不为空，说明还没拿到 response。
			// 有些库在收到 401 时会直接返回 error。
			errStr := err.Error()
			if strings.Contains(errStr, "401 Unauthorized") || strings.Contains(errStr, "401") {
				found401 = true
			}

			// 2. 检查连接被拒绝 (Connection Refused)
			// 使用 errors.Is(err, syscall.ECONNREFUSED) 是最稳妥的
			if errors.Is(err, syscall.ECONNREFUSED) {
				connectionRefused = true
			} else {
				// 针对 Windows 等特殊情况的字符串兜底匹配
				// Windows 错误通常包含 "connectex" 或 "No connection could be made" 或 "积极拒绝"
				errStrLower := strings.ToLower(errStr)
				if strings.Contains(errStrLower, "connectex") || 
				   strings.Contains(errStrLower, "actively refused") || 
				   strings.Contains(errStrLower, "积极拒绝") {
					connectionRefused = true
				}
			}

			// 3. 检查超时 (Timeout) - Windows 防火墙往往导致超时而不是拒绝
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				// 超时也可以视为一种“连不上”
				// 我们可以单独标记，或者为了简单起见，归类为 connectionRefused (端口不通)
				connectionRefused = true 
			}
		}
	}

	if response == nil {
		// 根据探测过程中的发现，返回更有针对性的错误
		if found401 {
			return nil, fmt.Errorf("探测到打印机，但访问被拒绝 (401 Unauthorized)。该打印机设置了 IPP 访问密码。")
		}
		if connectionRefused {
			// 如果所有尝试都只有 refused，那说明端口没开。
			// 但因为在循环里，只要又一次不是 refused (比如 404)，connectionRefused 就不具代表性。
			// 简单的判断：如果 err 包含 refused
			return nil, fmt.Errorf("无法连接到打印机 IPP 端口 (631)。请检查打印机是否已开启 IPP 服务。")
		}
		
		return nil, fmt.Errorf("探测失败: 无法从打印机 %s 获取有效响应。可能是路径不匹配或设备不支持标准 IPP。(错误详情: %v)", printerIP, err)
	}

	// ... 后续解析逻辑保持不变 ...
	var markerNames, markerTypes, markerColors []string
	var markerLevels []int

	for _, attributeGroup := range response.PrinterAttributes {
		for name, attrs := range attributeGroup {
			var values []string
			var intValues []int 

			for _, attr := range attrs {
				if attr.Value != nil {
					if strVal, ok := attr.Value.(string); ok {
						values = append(values, strVal)
					} else if intVal, ok := attr.Value.(int); ok {
						values = append(values, strconv.Itoa(intVal))
						intValues = append(intValues, intVal)
					} else if intVal, ok := attr.Value.(int32); ok { // IPP整数可能是int32
						values = append(values, strconv.Itoa(int(intVal)))
						intValues = append(intValues, int(intVal))
					} else {
						values = append(values, fmt.Sprintf("%v", attr.Value))
					}
				}
			}
			
			if len(values) == 0 {
				continue
			}

			switch name {
			case ipp.AttributePrinterName:
				if printerInfo.Name == "未知" || printerInfo.Name == "" {
					printerInfo.Name = values[0]
				}

			case "ipp-versions-supported":
				printerInfo.IPPVersions = append(printerInfo.IPPVersions, values...)

			case "document-format-supported":
				printerInfo.DocumentFormats = append(printerInfo.DocumentFormats, values...)
				for _, format := range values {
					if strings.Contains(format, "application/pdf") ||
						strings.Contains(format, "image/urf") ||
						strings.Contains(format, "image/pwg-raster") ||
						strings.Contains(format, "application/PCLm") {
						printerInfo.DriverlessSupported = true
					}
				}

			case "printer-make-and-model":
				if printerInfo.Name == "未知" || printerInfo.Name == "" {
					printerInfo.Name = values[0]
				}
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("%s: %s", translateAttributeName(name), strings.Join(values, ", ")))

			case "printer-state":
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("%s: %s", translateAttributeName(name), strings.Join(values, ", ")))
				
			case "color-supported":
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("%s: %s", translateAttributeName(name), strings.Join(values, ", ")))
			
			case "printer-info":
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("%s: %s", translateAttributeName(name), strings.Join(values, ", ")))

			case "printer-location":
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("%s: %s", translateAttributeName(name), strings.Join(values, ", ")))

			case "marker-names":
				markerNames = append(markerNames, values...)
			case "marker-types":
				markerTypes = append(markerTypes, values...)
			case "marker-colors":
				markerColors = append(markerColors, values...)
			case "marker-levels":
				if len(intValues) > 0 {
					markerLevels = append(markerLevels, intValues...)
				} else {
					for _, v := range values {
						if iv, err := strconv.Atoi(v); err == nil {
							markerLevels = append(markerLevels, iv)
						} else {
							markerLevels = append(markerLevels, 0)
						}
					}
				}
			}
		}
	}

	if len(markerNames) > 0 {
		count := len(markerNames)
		for i := 0; i < count; i++ {
			m := Marker{
				Name: markerNames[i],
			}
			if i < len(markerLevels) {
				m.Level = markerLevels[i]
			}
			if i < len(markerTypes) {
				m.Type = translateMarkerType(markerTypes[i])
			}
			if i < len(markerColors) {
				m.Color = markerColors[i]
			}
			printerInfo.Markers = append(printerInfo.Markers, m)
		}
	}

	if successPath != "" {
		printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("%s: %s", translateAttributeName("Source URL"), successPath))
	}

	return printerInfo, nil
}

func sendIPPRequest(targetURL string) (*ipp.Response, error) {
	req := ipp.NewRequest(ipp.OperationGetPrinterAttributes, 1)
	req.OperationAttributes[ipp.AttributePrinterURI] = targetURL
	req.OperationAttributes[ipp.AttributeRequestingUserName] = "printer-detector"
	req.OperationAttributes[ipp.AttributeRequestedAttributes] = []string{"all", "media-col-database"}

	payload, err := req.Encode()
	if err != nil {
		return nil, fmt.Errorf("编码 IPP 请求失败: %w", err)
	}

	client := &http.Client{
		Timeout: 3 * time.Second, // 缩短每个请求的超时时间，因为我们要试很多路径
	}

	httpReq, err := http.NewRequest("POST", targetURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", ipp.ContentTypeIPP)
    httpReq.Header.Set("Content-Length", fmt.Sprintf("%d", len(payload)))

	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("发送 HTTP 请求失败: %w", err)
	}
	defer httpResp.Body.Close()

	// 处理 HTTP 层面非 200 的情况，特别是 401
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP 状态码非 200: %d %s", httpResp.StatusCode, httpResp.Status)
	}

	bodyBytes, err := ioutil.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}

	if len(bodyBytes) == 0 {
		return nil, fmt.Errorf("响应体为空")
	}

	resp, err := ipp.NewResponseDecoder(bytes.NewReader(bodyBytes)).Decode(nil)
	if err != nil {
		return nil, fmt.Errorf("解码 IPP 响应失败: %w", err)
	}
    
    if resp.StatusCode < 0 || resp.StatusCode > 2 {
        return nil, fmt.Errorf("IPP 响应状态码非成功: %d", resp.StatusCode)
    }
	
	return resp, nil
}