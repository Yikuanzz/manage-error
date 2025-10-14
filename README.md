# 错误码工具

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
    version VARCHAR(10) DEFAULT '1.0' NOT NULL COMMENT '版本，默认为1.0',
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
// 获取指定领域下的所有错误码
authErrors := sdk.GetByDomain("AUTH")
fmt.Printf("AUTH域下共有 %d 个错误码\n", len(authErrors))

// 获取指定分类下的错误码
userErrors := sdk.GetByCategory("AUTH", "USER")
fmt.Printf("AUTH-USER分类下共有 %d 个错误码\n", len(userErrors))

// 获取所有领域列表
domains := sdk.GetAllDomains()
fmt.Printf("所有领域: %v\n", domains)

// 获取指定领域下的分类列表
categories := sdk.GetCategoriesByDomain("AUTH")
fmt.Printf("AUTH领域下的分类: %v\n", categories)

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
| `GetByDomain(domain)` | 获取指定领域下的所有错误码 | `sdk.GetByDomain("AUTH")` |
| `GetByCategory(domain, category)` | 获取指定分类下的错误码 | `sdk.GetByCategory("AUTH", "USER")` |
| `GetAllDomains()` | 获取所有领域列表 | `sdk.GetAllDomains()` |
| `GetCategoriesByDomain(domain)` | 获取指定领域下的分类 | `sdk.GetCategoriesByDomain("AUTH")` |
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

## 九、Excel 批量导入功能

### 功能特性

- **📊 批量导入**：支持通过Excel文件批量导入错误码
- **📋 模板下载**：提供标准Excel模板，确保格式正确
- **✅ 数据验证**：自动验证数据格式和完整性
- **🔄 重复检测**：自动跳过已存在的错误码
- **📈 导入统计**：显示导入结果统计信息
- **❌ 错误报告**：详细显示导入失败的原因

### 使用方法

#### 1. 下载Excel模板

在网页界面点击"下载模板"按钮，系统会生成一个包含示例数据的CSV文件：

```csv
领域,分类,错误码,版本,中文消息,英文消息,建议
AUTH,USER,001,1.0,用户不存在,User not found,请检查用户ID是否正确
AUTH,USER,002,1.0,密码错误,Invalid password,请检查密码是否正确
ORDER,PAYMENT,001,1.0,支付失败,Payment failed,请检查支付信息
```

#### 2. 准备Excel文件

使用Excel打开CSV文件，按照以下格式填写数据：

| 列名 | 是否必需 | 说明 | 示例 |
|------|----------|------|------|
| 领域 | ✅ 必需 | 错误码所属领域 | AUTH, ORDER, SYSTEM |
| 分类 | ✅ 必需 | 错误码分类 | USER, DB, NETWORK |
| 错误码 | ✅ 必需 | 具体错误码 | 001, 002, 003 |
| 版本 | ❌ 可选 | 版本号，默认为1.0 | 1.0, 1.0.0 |
| 中文消息 | ✅ 必需 | 中文错误描述 | 用户不存在 |
| 英文消息 | ❌ 可选 | 英文错误描述 | User not found |
| 建议 | ❌ 可选 | 解决建议 | 请检查用户ID是否正确 |

**注意**：
- 列名支持中英文，系统会自动识别
- 版本号格式：`x.y` 或 `x.y.z`（如：1.0 或 1.0.0）
- 如果版本为空，系统会自动设置为 1.0

#### 3. 上传导入

1. 在网页界面选择准备好的Excel文件（.xlsx 或 .xls 格式）
2. 点击"上传并导入"按钮
3. 系统会显示导入结果统计

### 导入结果说明

导入完成后会显示详细的统计信息：

```
✅ Excel文件导入完成！
📊 总行数: 10
✅ 成功导入: 8
⚠️ 跳过重复: 1
❌ 失败: 1

错误详情:
第5行: 领域、分类、错误码、中文消息不能为空
```

### API接口

#### 上传Excel文件

```
POST /api/upload-excel
Content-Type: multipart/form-data

参数:
- file: Excel文件（.xlsx 或 .xls 格式）

响应:
{
  "code": 200,
  "message": "Excel文件解析完成",
  "data": {
    "total": 10,        // 总行数
    "success": 8,       // 成功导入数
    "failed": 1,        // 失败数
    "duplicated": 1,    // 重复数
    "errors": [         // 错误详情
      "第5行: 领域、分类、错误码、中文消息不能为空"
    ]
  }
}
```

### 支持的列名映射

系统支持以下列名（不区分大小写）：

| 标准列名 | 支持的别名 |
|----------|------------|
| 领域 | domain |
| 分类 | category |
| 错误码 | code |
| 版本 | version |
| 中文消息 | message_cn, messagecn |
| 英文消息 | message_en, messageen |
| 建议 | suggestion |

### 常见问题

#### Q: 为什么导入失败？
A: 请检查：
- Excel文件格式是否正确（.xlsx 或 .xls）
- 必需列是否完整（领域、分类、错误码、中文消息）
- 版本号格式是否正确
- 数据中是否有空行或格式错误

#### Q: 如何处理重复的错误码？
A: 系统会自动跳过已存在的错误码，不会覆盖现有数据。如需更新，请使用编辑功能。

#### Q: 可以导入多少条数据？
A: 理论上没有限制，但建议单次导入不超过1000条，以确保性能。

---

## 十、扩展功能

1. **多语言支持**：根据 `Accept-Language` 返回不同语言提示。
2. **Excel 批量导入导出**：方便维护。
3. **错误码唯一性校验**：同一 `domain-category-code` 不能重复。
4. **热更新支持**：SDK 支持运行时重新加载错误码数据。
5. **错误码统计**：支持错误码使用频率统计和分析。


