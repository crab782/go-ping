package scanner

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// OUILookup 提供 MAC 地址到厂商名称的查询功能
type OUILookup struct {
	mu      sync.RWMutex
	ouiData map[string]string // OUI 前 3 字节 -> 厂商名称
}

// NewOUILookup 创建一个新的 OUILookup 实例
func NewOUILookup() *OUILookup {
	return &OUILookup{
		ouiData: make(map[string]string),
	}
}

// LoadOUIDatabase 从文件加载 OUI 数据库
// 文件格式：AA:BB:CC<TAB>Vendor Name
func (o *OUILookup) LoadOUIDatabase(filePath string) error {
	// 如果文件不存在，不报错，使用空数据库
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("OUI database file not found: %s, using empty database\n", filePath)
		return nil
	}

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open OUI database: %w", err)
	}
	defer file.Close()

	o.mu.Lock()
	defer o.mu.Unlock()

	o.ouiData = make(map[string]string)

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 解析 OUI 和厂商名称（使用 tab 或空格分隔）
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			// 尝试用空格分割
			parts = strings.SplitN(line, " ", 2)
			if len(parts) != 2 {
				continue
			}
		}

		oui := strings.ToUpper(strings.TrimSpace(parts[0]))
		vendor := strings.TrimSpace(parts[1])

		// 验证 OUI 格式（AA:BB:CC）
		if !isValidOUIFormat(oui) {
			continue
		}

		o.ouiData[oui] = vendor
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading OUI database: %w", err)
	}

	fmt.Printf("Loaded %d OUI entries from %s\n", len(o.ouiData), filePath)
	return nil
}

// Lookup 根据 MAC 地址查询厂商名称
// 输入：完整 MAC 地址（如 "aa:bb:cc:dd:ee:ff" 或 "AA:BB:CC:DD:EE:FF"）
// 输出：厂商名称，未找到返回 "Unknown"
func (o *OUILookup) Lookup(mac string) string {
	// 标准化 MAC 地址格式
	normalizedMAC := normalizeMAC(mac)

	// 提取前 3 字节（OUI 部分）
	oui := extractOUI(normalizedMAC)

	o.mu.RLock()
	defer o.mu.RUnlock()

	if vendor, exists := o.ouiData[oui]; exists {
		return vendor
	}

	return "Unknown"
}

// GetOUICount 返回加载的 OUI 条目数量
func (o *OUILookup) GetOUICount() int {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return len(o.ouiData)
}

// normalizeMAC 标准化 MAC 地址格式为大写 AA:BB:CC:DD:EE:FF
func normalizeMAC(mac string) string {
	// 转为大写
	mac = strings.ToUpper(mac)

	// 移除所有分隔符
	mac = strings.ReplaceAll(mac, ":", "")
	mac = strings.ReplaceAll(mac, "-", "")
	mac = strings.ReplaceAll(mac, ".", "")

	// 重新格式化为 AA:BB:CC:DD:EE:FF
	if len(mac) >= 12 {
		mac = fmt.Sprintf("%s:%s:%s:%s:%s:%s",
			mac[0:2], mac[2:4], mac[4:6], mac[6:8], mac[8:10], mac[10:12])
	}

	return mac
}

// extractOUI 从 MAC 地址中提取 OUI（前 3 字节）
func extractOUI(mac string) string {
	// 期望格式：AA:BB:CC:DD:EE:FF
	parts := strings.Split(mac, ":")
	if len(parts) >= 3 {
		return fmt.Sprintf("%s:%s:%s", parts[0], parts[1], parts[2])
	}

	// 如果是无分隔符格式，取前 8 个字符（AA:BB:CC）
	if len(mac) >= 8 {
		return fmt.Sprintf("%s:%s:%s", mac[0:2], mac[2:4], mac[4:6])
	}

	return mac
}

// isValidOUIFormat 验证 OUI 格式是否为 AA:BB:CC
func isValidOUIFormat(oui string) bool {
	parts := strings.Split(oui, ":")
	if len(parts) != 3 {
		return false
	}

	for _, part := range parts {
		if len(part) != 2 {
			return false
		}
		// 检查是否为有效的十六进制字符
		for _, c := range part {
			if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}

	return true
}

// GetDefaultOUIFilePath 获取默认的 OUI 数据库文件路径
func GetDefaultOUIFilePath() string {
	// 尝试多个可能的位置
	possiblePaths := []string{
		"data/oui.txt",
		filepath.Join("..", "data", "oui.txt"),
		filepath.Join("..", "..", "data", "oui.txt"),
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	// 默认返回第一个
	return "data/oui.txt"
}
