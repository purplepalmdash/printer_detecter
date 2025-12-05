package detector

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"github.com/phin1x/go-ipp"
)

const (
	ippPort = "631"
)

// DetectPrinterFeatures 探测指定 IP 地址打印机的特性
func DetectPrinterFeatures(printerIP string) (*PrinterInfo, error) {
	printerInfo := &PrinterInfo{
		Name:                "未知",
		IPPVersions:         []string{},
		DocumentFormats:     []string{},
		DriverlessSupported: false,
		OtherFeatures:       []string{},
	}

	// 尝试常见的 IPP 路径
	ippPaths := []string{"/ipp/print", "/ipp/printer", "/ipp", "/printers/print"}

	var response *ipp.Response
	var err error
	var successPath string

	for _, path := range ippPaths {
		targetURL := fmt.Sprintf("http://%s:%s%s", printerIP, ippPort, path)
		//fmt.Printf("尝试连接 IPP 服务: %s\n", targetURL) // 避免过多调试信息

		response, err = sendIPPRequest(targetURL)
		if err == nil && response != nil {
			// 检查 IPP 响应状态码，IPP 协议中 0x0000 到 0x0002 都是成功状态
			// 0x0000 = successful-ok
			// 0x0001 = successful-ok-ignored-or-substituted-attributes
			// 0x0002 = successful-ok-conflicting-attributes
			if response.StatusCode >= 0 && response.StatusCode <= 2 {
				fmt.Printf("成功从 %s 获取 IPP 响应。\n", targetURL)
				successPath = targetURL
				break
			}
		}
	}

	if response == nil {
		return nil, fmt.Errorf("无法从打印机 %s 的任何常见路径获取 IPP 响应 (最后一次错误: %v)", printerIP, err)
	}

	// 解析 IPP 响应
	// response.PrinterAttributes 是 []ipp.Attributes (Slice of Maps)
	for _, attributeGroup := range response.PrinterAttributes {
		// attributeGroup 是 map[string][]ipp.Attribute
		for name, attrs := range attributeGroup {
			// attrs 是 []ipp.Attribute
			
			// 提取所有值作为字符串列表
			var values []string
			for _, attr := range attrs {
				if attr.Value != nil {
					// 尝试断言为 string，如果不是，使用 fmt.Sprintf
					if strVal, ok := attr.Value.(string); ok {
						values = append(values, strVal)
					} else {
						values = append(values, fmt.Sprintf("%v", attr.Value))
					}
				}
			}
			
			if len(values) == 0 {
				continue // 跳过没有值的属性
			}

			// 针对特定属性进行处理
			switch name {
			case ipp.AttributePrinterName:
				if printerInfo.Name == "未知" || printerInfo.Name == "" { // 优先使用这个属性
					printerInfo.Name = values[0]
				}

			case "ipp-versions-supported":
				printerInfo.IPPVersions = append(printerInfo.IPPVersions, values...)

			case "document-format-supported":
				printerInfo.DocumentFormats = append(printerInfo.DocumentFormats, values...)
				// 检查无驱动支持
				for _, format := range values {
					if strings.Contains(format, "application/pdf") ||
						strings.Contains(format, "image/urf") ||
						strings.Contains(format, "image/pwg-raster") ||
						strings.Contains(format, "application/PCLm") {
						printerInfo.DriverlessSupported = true
					}
				}

			case "printer-make-and-model":
				// 如果 printer-name 没拿到，用 make-and-model 作为名称
				if printerInfo.Name == "未知" || printerInfo.Name == "" {
					printerInfo.Name = values[0]
				}
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("Model: %s", strings.Join(values, ", ")))

			case "printer-state":
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("State: %s", strings.Join(values, ", ")))
				
			case "color-supported":
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("Color: %s", strings.Join(values, ", ")))
			// 可以添加更多你感兴趣的属性解析
			case "printer-info": // 打印机描述
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("Info: %s", strings.Join(values, ", ")))

			case "printer-location": // 打印机位置
				printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("Location: %s", strings.Join(values, ", ")))
			}
		}
	}

	// 补充来源信息
	if successPath != "" {
		printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, fmt.Sprintf("Source URL: %s", successPath))
	} else {
		printerInfo.OtherFeatures = append(printerInfo.OtherFeatures, "Source URL: 探测失败")
	}


	return printerInfo, nil
}

// sendIPPRequest 构造并发送 IPP Get-Printer-Attributes 请求
func sendIPPRequest(targetURL string) (*ipp.Response, error) {
	req := ipp.NewRequest(ipp.OperationGetPrinterAttributes, 1)
	req.OperationAttributes[ipp.AttributePrinterURI] = targetURL
	req.OperationAttributes[ipp.AttributeRequestingUserName] = "printer-detector"
	// 严格按照 ipptool 的 requested-attributes
	req.OperationAttributes[ipp.AttributeRequestedAttributes] = []string{"all", "media-col-database"}

	payload, err := req.Encode()
	if err != nil {
		return nil, fmt.Errorf("编码 IPP 请求失败: %w", err)
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	httpReq, err := http.NewRequest("POST", targetURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", ipp.ContentTypeIPP)
    httpReq.Header.Set("Content-Length", fmt.Sprintf("%d", len(payload))) // 显式设置 Content-Length

	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("发送 HTTP 请求失败: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP 状态码非 200: %d, IPP Status: %s", httpResp.StatusCode, httpResp.Status)
	}

	// 先读取完整的响应体，避免直接解码流时出现 EOF 错误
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
    
    // Check IPP status code. Only consider successful codes (0x0000 - 0x0002)
    if resp.StatusCode < 0 || resp.StatusCode > 2 {
        return nil, fmt.Errorf("IPP 响应状态码非成功: %d", resp.StatusCode)
    }
	
	return resp, nil
}
