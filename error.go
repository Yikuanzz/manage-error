package main

import (
	"fmt"
	"regexp"
	"strings"

	"gorm.io/gorm"
)

type ErrorCode struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Domain     string `gorm:"size:50;not null" json:"domain" binding:"required" example:"AUTH"`
	Category   string `gorm:"size:50;not null" json:"category" binding:"required" example:"USER"`
	Code       string `gorm:"size:10;not null" json:"code" binding:"required" example:"001"`
	Version    string `gorm:"size:10;not null" json:"version" binding:"required" example:"1.0"`
	FullCode   string `gorm:"size:50;uniqueIndex;not null" json:"full_code" example:"AUTH-USER-001"`
	MessageCN  string `gorm:"size:255;not null" json:"message_cn" binding:"required" example:"用户不存在"`
	MessageEN  string `gorm:"size:255" json:"message_en" example:"User not found"`
	Suggestion string `gorm:"size:255" json:"suggestion" example:"请检查用户ID是否正确"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

func (e *ErrorCode) TableName() string {
	return "error_codes"
}

// 生成完整错误码
func GenerateFullCode(domain, category, code string) string {
	return fmt.Sprintf("%s-%s-%s", domain, category, code)
}

// BeforeCreate hook to generate full_code
func (e *ErrorCode) BeforeCreate(tx *gorm.DB) error {
	// 验证版本号格式
	if err := ValidateVersion(e.Version); err != nil {
		return err
	}

	// 生成完整错误码
	e.FullCode = GenerateFullCode(e.Domain, e.Category, e.Code)
	return nil
}

// BeforeUpdate hook to update full_code if needed
func (e *ErrorCode) BeforeUpdate(tx *gorm.DB) error {
	// 验证版本号格式
	if err := ValidateVersion(e.Version); err != nil {
		return err
	}

	// 生成完整错误码
	e.FullCode = GenerateFullCode(e.Domain, e.Category, e.Code)
	return nil
}

// 错误码导出信息结构（用于Go SDK）
type ErrorCodeInfo struct {
	FullCode   string `json:"full_code"`
	Domain     string `json:"domain"`
	Category   string `json:"category"`
	Version    string `json:"version"`
	Code       string `json:"code"`
	MessageCN  string `json:"message_cn"`
	MessageEN  string `json:"message_en"`
	Suggestion string `json:"suggestion"`
}

// 错误码导出数据结构
type ErrorCodeExport struct {
	Version    string                   `json:"version"`
	ExportTime int64                    `json:"export_time"`
	Total      int                      `json:"total"`
	ErrorCodes map[string]ErrorCodeInfo `json:"error_codes"`
}

// 验证版本号格式 (支持 x.y.z 格式)
func ValidateVersion(version string) error {
	if version == "" {
		return fmt.Errorf("版本号不能为空")
	}

	// 版本号格式：x.y.z 或 x.y，其中 x, y, z 都是数字
	versionRegex := regexp.MustCompile(`^\d+\.\d+(\.\d+)?$`)
	if !versionRegex.MatchString(version) {
		return fmt.Errorf("版本号格式不正确，应为 x.y.z 或 x.y 格式，如：1.0 或 1.0.0")
	}

	return nil
}

// 比较版本号大小
// 返回值：-1 (v1 < v2), 0 (v1 == v2), 1 (v1 > v2)
func CompareVersion(v1, v2 string) (int, error) {
	if err := ValidateVersion(v1); err != nil {
		return 0, fmt.Errorf("版本号 v1 格式错误: %v", err)
	}
	if err := ValidateVersion(v2); err != nil {
		return 0, fmt.Errorf("版本号 v2 格式错误: %v", err)
	}

	// 将版本号分割为数字数组
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	// 确保两个版本号都有相同的段数，不足的补0
	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	// 补齐版本号段数
	for len(parts1) < maxLen {
		parts1 = append(parts1, "0")
	}
	for len(parts2) < maxLen {
		parts2 = append(parts2, "0")
	}

	// 逐段比较
	for i := 0; i < maxLen; i++ {
		var num1, num2 int
		if _, err := fmt.Sscanf(parts1[i], "%d", &num1); err != nil {
			return 0, fmt.Errorf("解析版本号 v1 第 %d 段失败: %v", i+1, err)
		}
		if _, err := fmt.Sscanf(parts2[i], "%d", &num2); err != nil {
			return 0, fmt.Errorf("解析版本号 v2 第 %d 段失败: %v", i+1, err)
		}

		if num1 < num2 {
			return -1, nil
		} else if num1 > num2 {
			return 1, nil
		}
	}

	return 0, nil
}

// 获取默认版本号
func GetDefaultVersion() string {
	return "1.0"
}

// 检查版本号是否需要更新
func ShouldUpdateVersion(currentVersion, newVersion string) (bool, error) {
	compare, err := CompareVersion(currentVersion, newVersion)
	if err != nil {
		return false, err
	}
	return compare < 0, nil
}
