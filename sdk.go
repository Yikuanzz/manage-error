package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

// ErrorCodeSDK 错误码SDK结构
type ErrorCodeSDK struct {
	errorCodes map[string]ErrorCodeInfo
	version    string
	mutex      sync.RWMutex
}

// ErrorCodeResult SDK查询结果
type ErrorCodeResult struct {
	Found      bool   `json:"found"`
	FullCode   string `json:"full_code,omitempty"`
	Domain     string `json:"domain,omitempty"`
	Category   string `json:"category,omitempty"`
	Code       string `json:"code,omitempty"`
	MessageCN  string `json:"message_cn,omitempty"`
	MessageEN  string `json:"message_en,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

// NewErrorCodeSDK 创建新的错误码SDK实例
func NewErrorCodeSDK() *ErrorCodeSDK {
	return &ErrorCodeSDK{
		errorCodes: make(map[string]ErrorCodeInfo),
	}
}

// LoadFromJSON 从JSON文件加载错误码数据
func (sdk *ErrorCodeSDK) LoadFromJSON(filePath string) error {
	sdk.mutex.Lock()
	defer sdk.mutex.Unlock()

	// 读取JSON文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("读取JSON文件失败: %v", err)
	}

	// 解析JSON数据
	var exportData ErrorCodeExport
	if err := json.Unmarshal(data, &exportData); err != nil {
		return fmt.Errorf("解析JSON数据失败: %v", err)
	}

	// 加载错误码数据
	sdk.errorCodes = exportData.ErrorCodes
	sdk.version = exportData.Version

	return nil
}

// LoadFromURL 从URL加载错误码数据（如果需要从API直接加载）
func (sdk *ErrorCodeSDK) LoadFromURL(url string) error {
	// 这里可以实现HTTP请求获取错误码数据
	// 为了简化，暂时保留接口，可以后续扩展
	return fmt.Errorf("从URL加载功能暂未实现，请使用LoadFromJSON方法")
}

// Get 根据完整错误码获取错误信息
func (sdk *ErrorCodeSDK) Get(fullCode string) ErrorCodeResult {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	if info, exists := sdk.errorCodes[fullCode]; exists {
		return ErrorCodeResult{
			Found:      true,
			FullCode:   info.FullCode,
			Domain:     info.Domain,
			Category:   info.Category,
			Code:       info.Code,
			MessageCN:  info.MessageCN,
			MessageEN:  info.MessageEN,
			Suggestion: info.Suggestion,
		}
	}

	return ErrorCodeResult{Found: false}
}

// GetMessage 快速获取错误消息（中文优先）
func (sdk *ErrorCodeSDK) GetMessage(fullCode string) string {
	result := sdk.Get(fullCode)
	if !result.Found {
		return "未知错误"
	}

	if result.MessageCN != "" {
		return result.MessageCN
	}

	if result.MessageEN != "" {
		return result.MessageEN
	}

	return "错误信息未配置"
}

// GetMessageEN 获取英文错误消息
func (sdk *ErrorCodeSDK) GetMessageEN(fullCode string) string {
	result := sdk.Get(fullCode)
	if !result.Found {
		return "Unknown error"
	}

	if result.MessageEN != "" {
		return result.MessageEN
	}

	if result.MessageCN != "" {
		return result.MessageCN
	}

	return "Error message not configured"
}

// GetSuggestion 获取解决建议
func (sdk *ErrorCodeSDK) GetSuggestion(fullCode string) string {
	result := sdk.Get(fullCode)
	if !result.Found {
		return ""
	}
	return result.Suggestion
}

// Exists 检查错误码是否存在
func (sdk *ErrorCodeSDK) Exists(fullCode string) bool {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	_, exists := sdk.errorCodes[fullCode]
	return exists
}

// GetByDomain 获取指定领域下的所有错误码
func (sdk *ErrorCodeSDK) GetByDomain(domain string) []ErrorCodeResult {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	var results []ErrorCodeResult
	for _, info := range sdk.errorCodes {
		if strings.EqualFold(info.Domain, domain) {
			results = append(results, ErrorCodeResult{
				Found:      true,
				FullCode:   info.FullCode,
				Domain:     info.Domain,
				Category:   info.Category,
				Code:       info.Code,
				MessageCN:  info.MessageCN,
				MessageEN:  info.MessageEN,
				Suggestion: info.Suggestion,
			})
		}
	}
	return results
}

// GetByCategory 获取指定分类下的所有错误码
func (sdk *ErrorCodeSDK) GetByCategory(domain, category string) []ErrorCodeResult {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	var results []ErrorCodeResult
	for _, info := range sdk.errorCodes {
		if strings.EqualFold(info.Domain, domain) && strings.EqualFold(info.Category, category) {
			results = append(results, ErrorCodeResult{
				Found:      true,
				FullCode:   info.FullCode,
				Domain:     info.Domain,
				Category:   info.Category,
				Code:       info.Code,
				MessageCN:  info.MessageCN,
				MessageEN:  info.MessageEN,
				Suggestion: info.Suggestion,
			})
		}
	}
	return results
}

// GetAllDomains 获取所有领域列表
func (sdk *ErrorCodeSDK) GetAllDomains() []string {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	domainSet := make(map[string]bool)
	for _, info := range sdk.errorCodes {
		domainSet[info.Domain] = true
	}

	var domains []string
	for domain := range domainSet {
		domains = append(domains, domain)
	}
	return domains
}

// GetCategoriesByDomain 获取指定领域下的所有分类
func (sdk *ErrorCodeSDK) GetCategoriesByDomain(domain string) []string {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	categorySet := make(map[string]bool)
	for _, info := range sdk.errorCodes {
		if strings.EqualFold(info.Domain, domain) {
			categorySet[info.Category] = true
		}
	}

	var categories []string
	for category := range categorySet {
		categories = append(categories, category)
	}
	return categories
}

// Count 获取错误码总数
func (sdk *ErrorCodeSDK) Count() int {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	return len(sdk.errorCodes)
}

// GetVersion 获取错误码数据版本
func (sdk *ErrorCodeSDK) GetVersion() string {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	return sdk.version
}

// SaveToFile 将当前错误码数据保存到JSON文件
func (sdk *ErrorCodeSDK) SaveToFile(filePath string) error {
	sdk.mutex.RLock()
	defer sdk.mutex.RUnlock()

	exportData := ErrorCodeExport{
		Version:    sdk.version,
		ExportTime: 0, // 可以根据需要设置时间戳
		Total:      len(sdk.errorCodes),
		ErrorCodes: sdk.errorCodes,
	}

	data, err := json.MarshalIndent(exportData, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化JSON数据失败: %v", err)
	}

	return os.WriteFile(filePath, data, 0644)
}

// 全局SDK实例（可选）
var DefaultSDK = NewErrorCodeSDK()

// 便捷函数，使用默认SDK实例

// LoadErrorCodes 加载错误码数据
func LoadErrorCodes(filePath string) error {
	return DefaultSDK.LoadFromJSON(filePath)
}

// GetErrorCodeInfo 获取错误码信息
func GetErrorCodeInfo(fullCode string) ErrorCodeResult {
	return DefaultSDK.Get(fullCode)
}

// GetErrorMessage 获取错误消息
func GetErrorMessage(fullCode string) string {
	return DefaultSDK.GetMessage(fullCode)
}

// IsValidErrorCode 检查错误码是否有效
func IsValidErrorCode(fullCode string) bool {
	return DefaultSDK.Exists(fullCode)
}
