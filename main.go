package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 载入环境变量
	if err := godotenv.Load(); err != nil {
		log.Fatalf("❌ 载入环境变量失败: %v", err)
	}

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 初始化数据库
	config := DatabaseConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		DBName:   getEnv("DB_NAME", "error_codes"),
	}

	var err error
	DB, err = InitDatabase(config)
	if err != nil {
		log.Fatalf("❌ 数据库初始化失败: %v", err)
	}
	defer CloseDatabase(DB)

	// 创建Gin路由
	r := gin.Default()

	// 添加CORS中间件
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API路由组
	api := r.Group("/api")
	{
		// 错误码CRUD操作
		api.POST("/error-codes", CreateErrorCode)             // 创建错误码
		api.GET("/error-codes/:fullCode", GetErrorCode)       // 根据完整错误码查询
		api.PUT("/error-codes/:fullCode", UpdateErrorCode)    // 更新错误码
		api.DELETE("/error-codes/:fullCode", DeleteErrorCode) // 删除错误码
		api.GET("/error-codes", ListErrorCodes)               // 列表查询

		// 辅助接口
		api.GET("/domains", GetDomains)        // 获取所有领域
		api.GET("/categories", GetCategories)  // 获取分类列表
		api.GET("/export", ExportErrorCodes)   // 导出错误码为JSON
		api.GET("/export-excel", ExportExcel)  // 导出错误码为Excel
		api.POST("/upload-excel", UploadExcel) // 上传Excel文件导入错误码
	}

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "错误码管理服务运行正常",
		})
	})

	// 静态文件服务 - 提供网页界面
	r.LoadHTMLFiles("index.tmpl")
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.tmpl", gin.H{
			"title": "错误码管理系统",
		})
	})

	// API文档接口
	r.GET("/api-doc", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "错误码管理服务",
			"version": "1.0.0",
			"endpoints": map[string]string{
				"GET /":                         "网页管理界面",
				"POST /api/error-codes":         "创建错误码",
				"GET /api/error-codes/:code":    "查询错误码",
				"PUT /api/error-codes/:code":    "更新错误码",
				"DELETE /api/error-codes/:code": "删除错误码",
				"GET /api/error-codes":          "列表查询(支持domain,category过滤)",
				"GET /api/domains":              "获取所有领域",
				"GET /api/categories":           "获取分类列表",
				"GET /api/export":               "导出错误码为JSON(支持SDK使用)",
				"GET /api/export-excel":         "导出错误码为Excel文件",
				"POST /api/upload-excel":        "上传Excel文件导入错误码",
				"GET /health":                   "健康检查",
				"GET /api-doc":                  "API文档",
			},
			"example": map[string]interface{}{
				"create_error_code": map[string]interface{}{
					"domain":     "AUTH",
					"category":   "USER",
					"code":       "001",
					"message_cn": "用户不存在",
					"message_en": "User not found",
					"suggestion": "请检查用户ID是否正确",
				},
			},
		})
	})

	// 启动服务
	port := getEnv("PORT", "8080")
	log.Printf("🚀 错误码管理服务启动成功！")
	log.Printf("🌐 网页管理界面: http://localhost:%s", port)
	log.Printf("📖 API文档: http://localhost:%s/api-doc", port)
	log.Printf("💚 健康检查: http://localhost:%s/health", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("❌ 服务启动失败: %v", err)
	}
}

// 获取环境变量，如果不存在则使用默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
