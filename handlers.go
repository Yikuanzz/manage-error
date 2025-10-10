package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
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

	// 检查是否修改了领域、分类或错误码
	newFullCode := GenerateFullCode(updateData.Domain, updateData.Category, updateData.Code)
	if newFullCode != fullCode {
		// 检查新的完整错误码是否已经存在
		var existingCode ErrorCode
		if err := DB.Where("full_code = ?", newFullCode).First(&existingCode).Error; err == nil {
			c.JSON(http.StatusConflict, Response{
				Code:    409,
				Message: "新的错误码 " + newFullCode + " 已经存在，无法更新",
			})
			return
		}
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

	// 重新查询更新后的数据（使用新的 full_code）
	DB.Where("full_code = ?", newFullCode).First(&errorCode)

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
	search := c.Query("search")
	pageStr := c.Query("page")
	pageSizeStr := c.Query("page_size")

	// 设置默认分页参数
	page := 1
	pageSize := 10 // 每页显示10条记录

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

	// 添加搜索功能
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("full_code LIKE ? OR message_cn LIKE ? OR message_en LIKE ? OR suggestion LIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern)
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

// 获取所有领域列表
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

// 获取指定领域下的分类列表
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

// Excel导入结果结构
type ImportResult struct {
	Total      int      `json:"total"`      // 总行数
	Success    int      `json:"success"`    // 成功导入数
	Failed     int      `json:"failed"`     // 失败数
	Duplicated int      `json:"duplicated"` // 重复数
	Errors     []string `json:"errors"`     // 错误信息
}

// 上传并解析Excel文件
func UploadExcel(c *gin.Context) {
	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "文件上传失败: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// 检查文件类型
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".xlsx") &&
		!strings.HasSuffix(strings.ToLower(header.Filename), ".xls") {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "只支持Excel文件格式(.xlsx, .xls)",
		})
		return
	}

	// 解析Excel文件
	result, err := parseExcelFile(file, header.Filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Excel文件解析失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Excel文件解析完成",
		Data:    result,
	})
}

// 解析Excel文件
func parseExcelFile(file interface{}, filename string) (*ImportResult, error) {
	// 打开Excel文件
	f, err := excelize.OpenReader(file.(io.Reader))
	if err != nil {
		return nil, fmt.Errorf("无法打开Excel文件: %v", err)
	}
	defer f.Close()

	// 获取第一个工作表
	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, fmt.Errorf("Excel文件中没有找到工作表")
	}

	// 获取所有行
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("读取Excel数据失败: %v", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("Excel文件至少需要包含标题行和数据行")
	}

	// 解析标题行，确定列索引
	headerRow := rows[0]
	columnIndex := make(map[string]int)

	for i, cell := range headerRow {
		columnName := strings.TrimSpace(strings.ToLower(cell))
		switch columnName {
		case "领域", "域名", "domain", "模块", "系统", "服务":
			columnIndex["domain"] = i
		case "分类", "category", "类型", "类别":
			columnIndex["category"] = i
		case "错误码", "code", "错误代码", "错误编号":
			columnIndex["code"] = i
		case "版本", "version", "ver", "v":
			columnIndex["version"] = i
		case "中文消息", "message_cn", "messagecn", "中文描述", "错误描述", "描述":
			columnIndex["message_cn"] = i
		case "英文消息", "message_en", "messageen", "英文描述", "english":
			columnIndex["message_en"] = i
		case "解决建议", "建议", "suggestion", "解决方案", "处理建议":
			columnIndex["suggestion"] = i
		}
	}

	// 检查必需字段
	requiredFields := []string{"domain", "category", "code", "message_cn"}
	for _, field := range requiredFields {
		if _, exists := columnIndex[field]; !exists {
			return nil, fmt.Errorf("缺少必需列: %s", field)
		}
	}

	result := &ImportResult{
		Total:  len(rows) - 1, // 减去标题行
		Errors: make([]string, 0),
	}

	// 处理数据行
	for i, row := range rows[1:] {
		rowNum := i + 2 // Excel行号从1开始，加上标题行

		// 确保行有足够的列
		if len(row) <= max(columnIndex) {
			// 补齐空列
			for len(row) <= max(columnIndex) {
				row = append(row, "")
			}
		}

		// 提取数据
		errorCode := ErrorCode{
			Domain:    strings.TrimSpace(row[columnIndex["domain"]]),
			Category:  strings.TrimSpace(row[columnIndex["category"]]),
			Code:      strings.TrimSpace(row[columnIndex["code"]]),
			MessageCN: strings.TrimSpace(row[columnIndex["message_cn"]]),
		}

		// 设置版本号
		if versionIndex, exists := columnIndex["version"]; exists && versionIndex < len(row) {
			errorCode.Version = strings.TrimSpace(row[versionIndex])
		}
		if errorCode.Version == "" {
			errorCode.Version = GetDefaultVersion()
		}

		// 设置英文消息
		if enIndex, exists := columnIndex["message_en"]; exists && enIndex < len(row) {
			errorCode.MessageEN = strings.TrimSpace(row[enIndex])
		}

		// 设置建议
		if suggestionIndex, exists := columnIndex["suggestion"]; exists && suggestionIndex < len(row) {
			errorCode.Suggestion = strings.TrimSpace(row[suggestionIndex])
		}

		// 验证数据
		if errorCode.Domain == "" || errorCode.Category == "" || errorCode.Code == "" || errorCode.MessageCN == "" {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 领域、分类、错误码、中文消息不能为空", rowNum))
			continue
		}

		// 验证版本号格式（如果版本号为空，使用默认值）
		if errorCode.Version == "" {
			errorCode.Version = GetDefaultVersion()
		} else if err := ValidateVersion(errorCode.Version); err != nil {
			// 如果版本号格式不正确，使用默认值
			errorCode.Version = GetDefaultVersion()
		}

		// 生成完整错误码
		errorCode.FullCode = GenerateFullCode(errorCode.Domain, errorCode.Category, errorCode.Code)
		errorCode.CreatedAt = time.Now().Unix()
		errorCode.UpdatedAt = time.Now().Unix()

		// 检查是否已存在
		var existing ErrorCode
		err := DB.Where("full_code = ?", errorCode.FullCode).First(&existing).Error
		if err == nil {
			// 记录已存在，跳过
			result.Duplicated++
			continue
		} else if err != gorm.ErrRecordNotFound {
			// 数据库查询错误
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 数据库查询错误: %v", rowNum, err))
			continue
		}

		// 保存到数据库
		if err := DB.Create(&errorCode).Error; err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 保存失败: %v", rowNum, err))
			continue
		}

		result.Success++
	}

	return result, nil
}

// 辅助函数：获取map中的最大值
func max(m map[string]int) int {
	maxVal := 0
	for _, v := range m {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// 导出所有错误码为Excel格式
func ExportExcel(c *gin.Context) {
	var errorCodes []ErrorCode

	// 查询所有错误码
	if err := DB.Order("domain, category, code").Find(&errorCodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "查询失败: " + err.Error(),
		})
		return
	}

	// 创建新的Excel文件
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "错误码列表"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "创建Excel工作表失败: " + err.Error(),
		})
		return
	}

	// 设置表头样式
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   12,
			Color:  "FFFFFF",
			Family: "微软雅黑",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"4472C4"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "创建样式失败: " + err.Error(),
		})
		return
	}

	// 数据单元格样式
	dataStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "D9D9D9", Style: 1},
			{Type: "top", Color: "D9D9D9", Style: 1},
			{Type: "bottom", Color: "D9D9D9", Style: 1},
			{Type: "right", Color: "D9D9D9", Style: 1},
		},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "创建数据样式失败: " + err.Error(),
		})
		return
	}

	// 写入表头
	headers := []string{"领域", "分类", "错误码", "版本", "完整错误码", "中文消息", "英文消息", "解决建议"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// 设置列宽
	columnWidths := map[string]float64{
		"A": 15,  // 领域
		"B": 15,  // 分类
		"C": 12,  // 错误码
		"D": 10,  // 版本
		"E": 20,  // 完整错误码
		"F": 30,  // 中文消息
		"G": 40,  // 英文消息
		"H": 40,  // 解决建议
	}
	for col, width := range columnWidths {
		f.SetColWidth(sheetName, col, col, width)
	}

	// 写入数据
	for i, errorCode := range errorCodes {
		row := i + 2 // 从第2行开始写入数据（第1行是表头）
		
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), errorCode.Domain)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), errorCode.Category)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), errorCode.Code)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), errorCode.Version)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), errorCode.FullCode)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), errorCode.MessageCN)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), errorCode.MessageEN)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), errorCode.Suggestion)

		// 应用数据样式到整行
		cellRange := fmt.Sprintf("A%d:H%d", row, row)
		f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("H%d", row), dataStyle)
		_ = cellRange
	}

	// 设置行高
	f.SetRowHeight(sheetName, 1, 25) // 表头行高

	// 设置活动工作表
	f.SetActiveSheet(index)
	
	// 删除默认的Sheet1
	if f.GetSheetName(0) == "Sheet1" && sheetName != "Sheet1" {
		f.DeleteSheet("Sheet1")
	}

	// 设置响应头，支持文件下载
	filename := fmt.Sprintf("error_codes_%d.xlsx", time.Now().Unix())
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	// 写入响应
	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "导出Excel失败: " + err.Error(),
		})
		return
	}
}