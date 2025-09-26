package main

import (
	"fmt"

	"gorm.io/gorm"
)

type ErrorCode struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Domain     string `gorm:"size:50;not null" json:"domain" binding:"required" example:"AUTH"`
	Category   string `gorm:"size:50;not null" json:"category" binding:"required" example:"USER"`
	Code       string `gorm:"size:10;not null" json:"code" binding:"required" example:"001"`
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
	e.FullCode = GenerateFullCode(e.Domain, e.Category, e.Code)
	return nil
}

// BeforeUpdate hook to update full_code if needed
func (e *ErrorCode) BeforeUpdate(tx *gorm.DB) error {
	e.FullCode = GenerateFullCode(e.Domain, e.Category, e.Code)
	return nil
}

// 错误码导出信息结构（用于Go SDK）
type ErrorCodeInfo struct {
	FullCode   string `json:"full_code"`
	Domain     string `json:"domain"`
	Category   string `json:"category"`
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
