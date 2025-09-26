package main

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 创建错误码
func CreateErrorCode(c *gin.Context) {
	var errorCode ErrorCode
	if err := c.ShouldBindJSON(&errorCode); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 设置时间戳
	errorCode.CreatedAt = time.Now().Unix()
	errorCode.UpdatedAt = time.Now().Unix()

	// 保存到数据库
	if err := DB.Create(&errorCode).Error; err != nil {
		c.JSON(http.StatusConflict, Response{
			Code:    409,
			Message: "错误码已存在或保存失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "错误码创建成功",
		Data:    errorCode,
	})
}

// 根据完整错误码查询
func GetErrorCode(c *gin.Context) {
	fullCode := c.Param("fullCode")
	var errorCode ErrorCode

	if err := DB.Where("full_code = ?", fullCode).First(&errorCode).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "错误码不存在",
			})
		} else {
			c.JSON(http.StatusInternalServerError, Response{
				Code:    500,
				Message: "查询失败: " + err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "查询成功",
		Data:    errorCode,
	})
}

// 更新错误码
func UpdateErrorCode(c *gin.Context) {
	fullCode := c.Param("fullCode")
	var errorCode ErrorCode

	// 检查错误码是否存在
	if err := DB.Where("full_code = ?", fullCode).First(&errorCode).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "错误码不存在",
			})
		} else {
			c.JSON(http.StatusInternalServerError, Response{
				Code:    500,
				Message: "查询失败: " + err.Error(),
			})
		}
		return
	}

	// 绑定更新数据
	var updateData ErrorCode
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 更新时间戳
	updateData.UpdatedAt = time.Now().Unix()

	// 执行更新
	if err := DB.Model(&errorCode).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "更新失败: " + err.Error(),
		})
		return
	}

	// 重新查询更新后的数据
	DB.Where("full_code = ?", fullCode).First(&errorCode)

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "更新成功",
		Data:    errorCode,
	})
}

// 删除错误码
func DeleteErrorCode(c *gin.Context) {
	fullCode := c.Param("fullCode")

	// 检查错误码是否存在并删除
	result := DB.Where("full_code = ?", fullCode).Delete(&ErrorCode{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "删除失败: " + result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "错误码不存在",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "删除成功",
	})
}

// 列表查询（支持分页和过滤）
func ListErrorCodes(c *gin.Context) {
	var errorCodes []ErrorCode

	// 获取查询参数
	domain := c.Query("domain")
	category := c.Query("category")
	pageStr := c.Query("page")
	pageSizeStr := c.Query("page_size")

	// 设置默认分页参数
	page := 1
	pageSize := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	// 构建查询
	query := DB.Model(&ErrorCode{})

	if domain != "" {
		query = query.Where("domain = ?", domain)
	}

	if category != "" {
		query = query.Where("category = ?", category)
	}

	// 计算总数
	var total int64
	query.Count(&total)

	// 执行分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&errorCodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		})
		return
	}

	// 构建分页信息
	pagination := map[string]interface{}{
		"page":       page,
		"page_size":  pageSize,
		"total":      total,
		"total_page": (total + int64(pageSize) - 1) / int64(pageSize),
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "查询成功",
		Data: map[string]interface{}{
			"list":       errorCodes,
			"pagination": pagination,
		},
	})
}

// 获取所有域名列表
func GetDomains(c *gin.Context) {
	var domains []string
	if err := DB.Model(&ErrorCode{}).Distinct("domain").Pluck("domain", &domains).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "查询成功",
		Data:    domains,
	})
}

// 获取指定域名下的分类列表
func GetCategories(c *gin.Context) {
	domain := c.Query("domain")
	var categories []string

	query := DB.Model(&ErrorCode{}).Distinct("category")
	if domain != "" {
		query = query.Where("domain = ?", domain)
	}

	if err := query.Pluck("category", &categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "查询成功",
		Data:    categories,
	})
}

// 导出所有错误码为JSON格式
func ExportErrorCodes(c *gin.Context) {
	var errorCodes []ErrorCode

	// 查询所有错误码
	if err := DB.Find(&errorCodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		})
		return
	}

	// 转换为Go SDK友好的格式
	errorCodeMap := make(map[string]ErrorCodeInfo)
	for _, ec := range errorCodes {
		errorCodeMap[ec.FullCode] = ErrorCodeInfo{
			FullCode:   ec.FullCode,
			Domain:     ec.Domain,
			Category:   ec.Category,
			Code:       ec.Code,
			MessageCN:  ec.MessageCN,
			MessageEN:  ec.MessageEN,
			Suggestion: ec.Suggestion,
		}
	}

	exportData := ErrorCodeExport{
		Version:    "1.0.0",
		ExportTime: time.Now().Unix(),
		Total:      len(errorCodes),
		ErrorCodes: errorCodeMap,
	}

	// 设置响应头，支持文件下载
	filename := fmt.Sprintf("error_codes_%d.json", time.Now().Unix())
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "application/json")

	c.JSON(http.StatusOK, exportData)
}
