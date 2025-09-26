# 错误码工具

明白 ✅。我帮你设计一个 **错误码管理工具**，核心目标是：

* 错误码命名规范：**领域-分类-码**（如：`AUTH-USER-001`）。
* 支持增删改查（CRUD）。
* 方便前端查描述、后端调用统一错误码。
* 错误码和提示信息分离，可做国际化扩展。

下面给你一个完整的设计方案：

---

## 一、错误码规范

错误码结构：

```
<领域>-<分类>-<码>
```

* **领域（Domain）**：系统子模块，如 `AUTH`、`ORDER`、`PAY`。
* **分类（Category）**：错误类型，如 `USER`、`DB`、`NETWORK`。
* **码（Code）**：三位数字，从 `001` 开始，表示具体错误。

示例：

* `AUTH-USER-001` → 用户不存在
* `AUTH-USER-002` → 密码错误
* `ORDER-DB-001` → 数据库查询失败

---

## 二、数据库设计 (MySQL)

```sql
CREATE TABLE error_codes (
    id INT AUTO_INCREMENT PRIMARY KEY,
    domain VARCHAR(50) NOT NULL COMMENT '领域，例如AUTH、ORDER',
    category VARCHAR(50) NOT NULL COMMENT '分类，例如USER、DB',
    code VARCHAR(10) NOT NULL COMMENT '码，例如001、002',
    full_code VARCHAR(50) UNIQUE NOT NULL COMMENT '完整错误码，如AUTH-USER-001',
    message_cn VARCHAR(255) NOT NULL COMMENT '中文提示',
    message_en VARCHAR(255) DEFAULT NULL COMMENT '英文提示',
    suggestion VARCHAR(255) DEFAULT NULL COMMENT '解决建议',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE INDEX idx_error_fullcode ON error_codes(full_code);
```

---

## 三、Go 后端设计

定义错误码实体：

```go
type ErrorCode struct {
    ID          int    `db:"id"`
    Domain      string `db:"domain"`
    Category    string `db:"category"`
    Code        string `db:"code"`
    FullCode    string `db:"full_code"`
    MessageCN   string `db:"message_cn"`
    MessageEN   string `db:"message_en"`
    Suggestion  string `db:"suggestion"`
    CreatedAt   string `db:"created_at"`
    UpdatedAt   string `db:"updated_at"`
}
```

工具函数（生成完整错误码）：

```go
func GenerateFullCode(domain, category, code string) string {
    return fmt.Sprintf("%s-%s-%s", domain, category, code)
}
```

---

## 四、增删改查接口

RESTful API 示例：

1. **新增错误码**

   ```
   POST /api/error-codes
   Body: {
       "domain": "AUTH",
       "category": "USER",
       "code": "001",
       "message_cn": "用户不存在",
       "message_en": "User not found",
       "suggestion": "请检查用户ID是否正确"
   }
   ```

2. **查询错误码**

   ```
   GET /api/error-codes/AUTH-USER-001
   返回：{
       "full_code": "AUTH-USER-001",
       "message_cn": "用户不存在",
       "suggestion": "请检查用户ID是否正确"
   }
   ```

3. **修改错误码**

   ```
   PUT /api/error-codes/AUTH-USER-001
   Body: {
       "message_cn": "该用户不存在",
       "suggestion": "确认用户ID或注册新账号"
   }
   ```

4. **删除错误码**

   ```
   DELETE /api/error-codes/AUTH-USER-001
   ```

5. **列表查询（支持 domain/category 过滤）**

   ```
   GET /api/error-codes?domain=AUTH&category=USER
   ```

---

## 五、前端调用效果

前端拿到错误码时：

```json
{
  "error_code": "AUTH-USER-001",
  "message_cn": "用户不存在"
}
```

UI 层可直接展示，也能根据 `error_code` 定位解决方案。

---

## 六、网页管理界面

### 界面功能

提供了美观易用的网页管理界面，支持：

- **📋 错误码列表展示**：实时显示所有错误码，支持搜索和过滤
- **➕ 新增错误码**：通过表单快速创建新的错误码
- **✏️ 编辑功能**：点击编辑按钮修改错误码信息
- **🗑️ 删除功能**：安全删除不需要的错误码
- **🔍 搜索过滤**：支持按领域、分类、错误码内容搜索
- **📤 导出功能**：一键导出 JSON 文件
- **🔧 SDK 指南**：内置 SDK 使用说明

### 访问方式

启动服务后，直接在浏览器访问：

```
http://localhost:8080
```

### 界面特性

- **🌟 现代化设计**：渐变色彩、卡片布局、优雅动效
- **📱 响应式布局**：完美适配桌面端和移动端
- **⚡ 实时交互**：Ajax 异步操作，无需刷新页面
- **🎯 用户友好**：直观的操作流程和友好的提示信息

---

## 七、JSON 导出功能

### 导出错误码为 JSON

支持将所有错误码导出为 JSON 格式，方便 Go SDK 使用：

```
GET /api/export
```

导出的 JSON 格式：

```json
{
  "version": "1.0.0",
  "export_time": 1699123456,
  "total": 2,
  "error_codes": {
    "AUTH-USER-001": {
      "full_code": "AUTH-USER-001",
      "domain": "AUTH",
      "category": "USER", 
      "code": "001",
      "message_cn": "用户不存在",
      "message_en": "User not found",
      "suggestion": "请检查用户ID是否正确"
    },
    "AUTH-USER-002": {
      "full_code": "AUTH-USER-002",
      "domain": "AUTH",
      "category": "USER",
      "code": "002", 
      "message_cn": "密码错误",
      "message_en": "Invalid password",
      "suggestion": "请检查密码是否正确"
    }
  }
}
```

---

## 八、Go SDK 使用

### 安装和使用

1. **获取 SDK 文件**：将 `sdk.go` 文件复制到你的项目中
2. **导出错误码数据**：通过 `/api/export` 接口导出 JSON 文件
3. **在代码中使用**：

#### 基础用法

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    // 创建 SDK 实例
    sdk := NewErrorCodeSDK()
    
    // 从导出的 JSON 文件加载错误码
    err := sdk.LoadFromJSON("error_codes.json")
    if err != nil {
        log.Fatalf("加载错误码失败: %v", err)
    }
    
    // 查询具体错误码信息
    result := sdk.Get("AUTH-USER-001")
    if result.Found {
        fmt.Printf("错误码: %s\n", result.FullCode)
        fmt.Printf("错误消息: %s\n", result.MessageCN)
        fmt.Printf("解决建议: %s\n", result.Suggestion)
    }
    
    // 快速获取错误消息
    message := sdk.GetMessage("AUTH-USER-001")
    fmt.Printf("错误消息: %s\n", message)
    
    // 检查错误码是否存在
    if sdk.Exists("AUTH-USER-001") {
        fmt.Println("该错误码存在")
    }
}
```

#### 全局实例用法

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    // 使用全局默认实例加载错误码
    err := LoadErrorCodes("error_codes.json")
    if err != nil {
        log.Fatalf("加载错误码失败: %v", err)
    }
    
    // 使用便捷函数
    message := GetErrorMessage("AUTH-USER-001")
    fmt.Printf("错误消息: %s\n", message)
    
    // 检查错误码有效性
    if IsValidErrorCode("AUTH-USER-001") {
        fmt.Println("错误码有效")
    }
}
```

#### 高级用法

```go
// 获取指定域名下的所有错误码
authErrors := sdk.GetByDomain("AUTH")
fmt.Printf("AUTH域下共有 %d 个错误码\n", len(authErrors))

// 获取指定分类下的错误码
userErrors := sdk.GetByCategory("AUTH", "USER")
fmt.Printf("AUTH-USER分类下共有 %d 个错误码\n", len(userErrors))

// 获取所有域名列表
domains := sdk.GetAllDomains()
fmt.Printf("所有域名: %v\n", domains)

// 获取指定域名下的分类列表
categories := sdk.GetCategoriesByDomain("AUTH")
fmt.Printf("AUTH域下的分类: %v\n", categories)

// 获取错误码总数
total := sdk.Count()
fmt.Printf("总共有 %d 个错误码\n", total)
```

### SDK 主要方法

| 方法 | 描述 | 示例 |
|------|------|------|
| `LoadFromJSON(filePath)` | 从 JSON 文件加载错误码 | `sdk.LoadFromJSON("error_codes.json")` |
| `Get(fullCode)` | 获取完整错误码信息 | `sdk.Get("AUTH-USER-001")` |
| `GetMessage(fullCode)` | 快速获取错误消息（中文优先） | `sdk.GetMessage("AUTH-USER-001")` |
| `GetMessageEN(fullCode)` | 获取英文错误消息 | `sdk.GetMessageEN("AUTH-USER-001")` |
| `GetSuggestion(fullCode)` | 获取解决建议 | `sdk.GetSuggestion("AUTH-USER-001")` |
| `Exists(fullCode)` | 检查错误码是否存在 | `sdk.Exists("AUTH-USER-001")` |
| `GetByDomain(domain)` | 获取指定域名下的所有错误码 | `sdk.GetByDomain("AUTH")` |
| `GetByCategory(domain, category)` | 获取指定分类下的错误码 | `sdk.GetByCategory("AUTH", "USER")` |
| `GetAllDomains()` | 获取所有域名列表 | `sdk.GetAllDomains()` |
| `GetCategoriesByDomain(domain)` | 获取指定域名下的分类 | `sdk.GetCategoriesByDomain("AUTH")` |
| `Count()` | 获取错误码总数 | `sdk.Count()` |

### 实际应用场景

#### 1. Web API 错误处理

```go
func handleUserLogin(c *gin.Context) {
    // 业务逻辑...
    if userNotFound {
        errorCode := "AUTH-USER-001"
        message := GetErrorMessage(errorCode)
        c.JSON(400, gin.H{
            "error_code": errorCode,
            "message": message,
        })
        return
    }
}
```

#### 2. 服务间调用错误处理

```go
func callUserService() error {
    // 调用其他服务...
    if err != nil {
        errorCode := "ORDER-SERVICE-001"
        if IsValidErrorCode(errorCode) {
            return fmt.Errorf("%s: %s", errorCode, GetErrorMessage(errorCode))
        }
        return err
    }
    return nil
}
```

#### 3. 日志记录增强

```go
func logError(errorCode string, context map[string]interface{}) {
    result := GetErrorCodeInfo(errorCode)
    if result.Found {
        log.WithFields(log.Fields{
            "error_code": result.FullCode,
            "domain": result.Domain,
            "category": result.Category,
            "message": result.MessageCN,
            "suggestion": result.Suggestion,
            "context": context,
        }).Error("业务错误")
    }
}
```

---

## 九、扩展功能

1. **多语言支持**：根据 `Accept-Language` 返回不同语言提示。
2. **Excel 批量导入导出**：方便维护。
3. **错误码唯一性校验**：同一 `domain-category-code` 不能重复。
4. **热更新支持**：SDK 支持运行时重新加载错误码数据。
5. **错误码统计**：支持错误码使用频率统计和分析。


