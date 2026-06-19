# 模块 D：API 层（Handler Layer）- 版本 2.0

## 模块概述

**版本**: 2.0  
**最后更新**: 2024-01-15  
**状态**: 待开发

**职责**：实现 HTTP API，处理请求和响应，提供认证、设备管理、扫描控制等功能

**核心文件**：
```
api/
├── router.go           # 路由配置（含 Session 认证）
├── middleware/
│   ├── cors.go         # CORS 中间件
│   └── session.go      # 新增：Session 认证中间件
└── handler/
    ├── auth.go         # 新增：认证 Handler
    ├── device.go       # 设备 Handler（含导出接口）
    ├── scan.go         # 扫描 Handler（含进度、历史）
    ├── settings.go     # 配置 Handler
    └── schedule.go     # 新增：自动扫描计划 Handler
config/
└── config.go
```

**依赖**：
- 模块 C（Service）

**可并行开发**：⚠️ 需等待模块 C 完成后

---

## 功能需求 D1：路由配置（增强版）

**文件**：`router.go`

### D1.1 路由表

**路由结构**：
```go
func SetupRouter(authService service.AuthService) *gin.Engine {
    r := gin.Default()
    
    // CORS 中间件
    r.Use(CORSMiddleware())
    
    // API 路由组
    api := r.Group("/api")
    {
        // 认证相关（公开）
        api.POST("/auth/login", handler.AuthHandler.Login)
        
        // 需要认证的路由
        auth := api.Group("")
        auth.Use(JWTAuthMiddleware(authService))
        {
            // 认证相关
            auth.POST("/auth/logout", handler.AuthHandler.Logout)
            auth.GET("/auth/me", handler.AuthHandler.GetCurrentUser)
            
            // 设备相关
            auth.GET("/devices", handler.DeviceHandler.ListDevices)
            auth.GET("/devices/:id", handler.DeviceHandler.GetDevice)
            auth.PUT("/devices/:id", handler.DeviceHandler.UpdateDevice)
            auth.DELETE("/devices/:id", handler.DeviceHandler.DeleteDevice)
            auth.GET("/devices/export", handler.DeviceHandler.ExportDevices)
            auth.GET("/devices/history", handler.DeviceHandler.GetHistory)
            
            // 扫描相关
            auth.POST("/scan/start", handler.ScanHandler.StartScan)
            auth.GET("/scan/status", handler.ScanHandler.GetStatus)
            auth.GET("/scan/progress", handler.ScanHandler.GetProgress)
            auth.POST("/scan/stop", handler.ScanHandler.StopScan)
            auth.GET("/scan/history", handler.ScanHandler.GetHistory)
            
            // 自动扫描计划
            auth.GET("/schedules", handler.ScheduleHandler.ListSchedules)
            auth.POST("/schedules", handler.ScheduleHandler.CreateSchedule)
            auth.PUT("/schedules/:id", handler.ScheduleHandler.UpdateSchedule)
            auth.DELETE("/schedules/:id", handler.ScheduleHandler.DeleteSchedule)
            auth.POST("/schedules/:id/toggle", handler.ScheduleHandler.ToggleSchedule)
            
            // 配置相关
            auth.GET("/settings", handler.SettingsHandler.GetSettings)
            auth.PUT("/settings", handler.SettingsHandler.UpdateSettings)
        }
    }
    
    // 静态文件（前端）
    r.Static("/static", "./apps/web/dist")
    
    // 前端路由 fallback
    r.NoRoute(func(c *gin.Context) {
        c.File("./apps/web/dist/index.html")
    })
    
    return r
}
```

### D1.2 公开 API 与认证 API

**公开 API（无需认证）**：
- `POST /api/auth/login` - 登录

**认证 API（需要 Session Cookie）**：
- 所有其他 API 端点

---

## 功能需求 D2：CORS 中间件

**文件**：`middleware/cors.go`

**配置要求**：
- 允许所有来源（开发环境）
- 允许方法：GET, POST, PUT, DELETE, OPTIONS
- 允许头部：Content-Type, Authorization
- 允许凭证：true
- 预检请求缓存：24 小时

**实现示例**：
```go
func CORSMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Max-Age", "86400")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

---

## 功能需求 D3：Session 认证中间件（新增）

**文件**：`middleware/session.go`

### D3.1 SessionAuthMiddleware

**功能需求**：
1. 从 Cookie 读取 session_id
2. 验证 Session 有效性
3. 将用户信息注入上下文
4. 处理 Session 过期情况

**实现示例**：
```go
func SessionAuthMiddleware(authService service.AuthService) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 从 Cookie 读取 session_id
        sessionID, err := c.Cookie("session_id")
        if err != nil {
            c.JSON(401, gin.H{
                "error": gin.H{
                    "code":    "UNAUTHORIZED",
                    "message": "missing session cookie",
                },
            })
            c.Abort()
            return
        }
        
        // 2. 验证 Session
        user, err := authService.GetSession(c.Request.Context(), sessionID)
        if err != nil {
            c.JSON(401, gin.H{
                "error": gin.H{
                    "code":    "UNAUTHORIZED",
                    "message": "invalid or expired session",
                },
            })
            c.Abort()
            return
        }
        
        // 3. 将用户信息注入上下文
        c.Set("user_id", user.ID)
        c.Set("username", user.Username)
        c.Set("role", user.Role)
        
        c.Next()
    }
}
```

### D3.2 跳过认证的路径

**配置示例**：
```go
var skipAuthPaths = []string{
    "/api/auth/login",
    "/health",
    "/ready",
}

func shouldSkipAuth(path string) bool {
    for _, skip := range skipAuthPaths {
        if strings.HasPrefix(path, skip) {
            return true
        }
    }
    return false
}
```

---

## 功能需求 D4：AuthHandler（新增）

**文件**：`handler/auth.go`

### D4.1 AuthHandler 结构体

**结构体定义**：
```go
type AuthHandler struct {
    authService service.AuthService
}
```

### D4.2 API 端点

**1. POST /api/auth/login**

**请求**：
```json
{
  "username": "admin",
  "password": "password123"
}
```

**成功响应（200）**：
```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@example.com",
      "role": "admin"
    }
  }
}
```

**响应头（Set-Cookie）**：
```
Set-Cookie: session_id=xxx; Path=/; HttpOnly; Max-Age=86400; SameSite=Lax
```

**失败响应（401）**：
```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "invalid username or password"
  }
}
```

**实现示例**：
```go
func (h *AuthHandler) Login(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, ErrorResponse(err))
        return
    }
    
    // 参数验证
    if req.Username == "" || req.Password == "" {
        c.JSON(400, gin.H{
            "error": gin.H{
                "code":    "INVALID_PARAMS",
                "message": "username and password are required",
            },
        })
        return
    }
    
    // 调用服务
    sessionID, user, err := h.authService.Login(c.Request.Context(), req.Username, req.Password)
    if err != nil {
        c.JSON(401, gin.H{
            "error": gin.H{
                "code":    "UNAUTHORIZED",
                "message": err.Error(),
            },
        })
        return
    }
    
    // 设置 HttpOnly Cookie
    http.SetCookie(c.Writer, &http.Cookie{
        Name:     "session_id",
        Value:    sessionID,
        Path:     "/",
        HttpOnly: true,
        MaxAge:   86400, // 24 小时
        SameSite: http.SameSiteLaxMode,
    })
    
    c.JSON(200, gin.H{
        "success": true,
        "data": gin.H{
            "user": user,
        },
    })
}
```

**2. POST /api/auth/logout**

**请求**：
- 无需请求头（浏览器自动携带 Cookie）

**响应（200）**：
```json
{
  "success": true
}
```

**实现示例**：
```go
func (h *AuthHandler) Logout(c *gin.Context) {
    // 从 Cookie 获取 session_id
    sessionID, err := c.Cookie("session_id")
    if err == nil {
        // 调用服务删除 Session
        h.authService.DeleteSession(c.Request.Context(), sessionID)
    }
    
    // 删除 Cookie
    http.SetCookie(c.Writer, &http.Cookie{
        Name:     "session_id",
        Value:    "",
        Path:     "/",
        HttpOnly: true,
        MaxAge:   -1, // 立即删除
    })
    
    c.JSON(200, gin.H{"success": true})
}
```

**3. GET /api/auth/me**

**请求**：
- 浏览器自动携带 Cookie

**响应（200）**：
```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@example.com",
      "role": "admin"
    }
  }
}
```

**实现示例**：
```go
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
    userID, _ := c.Get("user_id")
    
    user, err := h.authService.GetUserByID(c.Request.Context(), userID.(uint))
    if err != nil {
        c.JSON(404, gin.H{
            "error": gin.H{
                "code":    "NOT_FOUND",
                "message": "user not found",
            },
        })
        return
    }
    
    c.JSON(200, gin.H{
        "success": true,
        "data": gin.H{
            "user": user,
        },
    })
}
```

---

## 功能需求 D5：DeviceHandler（增强版）

**文件**：`handler/device.go`

### D5.1 API 端点增强

**新增端点**：

**1. PUT /api/devices/:id**

**请求**：
```json
{
  "notes": "客厅主路由器",
  "is_favorite": true
}
```

**响应（200）**：
```json
{
  "success": true,
  "data": {
    "device": {...}
  }
}
```

**2. DELETE /api/devices/:id**

**响应（200）**：
```json
{
  "success": true
}
```

**3. GET /api/devices/export（新增）**

**查询参数**：
- `format`: 导出格式（csv）
- `online`: 过滤在线状态（true/false/all）
- `search`: 搜索关键词

**响应**：
- Content-Type: text/csv
- Content-Disposition: attachment; filename="devices.csv"

**CSV 内容示例**：
```csv
ID,IP,MAC,Hostname,Vendor,IsOnline,FirstSeen,LastSeen,Notes,IsFavorite,LastLatency,AvgLatency
1,192.168.1.100,a4:83:e7:xx:xx:xx,iPhone-13,Apple,Inc.,true,2024-01-10T08:00:00Z,2024-01-15T10:30:00Z,客厅主路由器,true,5,8
```

**实现示例**：
```go
func (h *DeviceHandler) ExportDevices(c *gin.Context) {
    var filter models.DeviceFilter
    if err := c.ShouldBindQuery(&filter); err != nil {
        c.JSON(400, ErrorResponse(err))
        return
    }
    
    // 设置响应头
    c.Header("Content-Type", "text/csv")
    c.Header("Content-Disposition", "attachment; filename=\"devices.csv\"")
    
    // 调用导出服务
    if err := h.exportService.ExportToCSV(c.Request.Context(), filter, c.Writer); err != nil {
        c.JSON(500, ErrorResponse(err))
        return
    }
}
```

---

## 功能需求 D6：ScanHandler（增强版）

**文件**：`handler/scan.go`

### D6.1 API 端点增强

**新增端点**：

**1. GET /api/scan/progress**

**响应**：
```json
{
  "success": true,
  "data": {
    "total_ips": 254,
    "scanned_ips": 128,
    "found_devices": 15,
    "progress": 0.5,
    "current_ip": "192.168.1.128",
    "elapsed_time": 60000,
    "is_running": true,
    "start_time": "2024-01-15T10:30:00Z"
  }
}
```

**实现示例**：
```go
func (h *ScanHandler) GetProgress(c *gin.Context) {
    progress, err := h.scanService.GetScanProgress(c.Request.Context())
    if err != nil {
        c.JSON(500, ErrorResponse(err))
        return
    }
    
    c.JSON(200, gin.H{
        "success": true,
        "data":    progress,
    })
}
```

**2. GET /api/scan/history**

**查询参数**：
- `page`: 页码（默认 1）
- `size`: 每页数量（默认 20）

**响应**：
```json
{
  "success": true,
  "data": {
    "histories": [
      {
        "id": 1,
        "started_at": "2024-01-15T10:30:00Z",
        "completed_at": "2024-01-15T10:35:00Z",
        "status": "completed",
        "ip_range": "192.168.1.0/24",
        "total_ips": 254,
        "scanned_ips": 254,
        "found_devices": 15,
        "progress": 1.0,
        "triggered_by": "manual"
      }
    ],
    "total": 100,
    "page": 1,
    "size": 20
  }
}
```

**实现示例**：
```go
func (h *ScanHandler) GetHistory(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
    
    histories, total, err := h.scanService.GetScanHistory(c.Request.Context(), page, size)
    if err != nil {
        c.JSON(500, ErrorResponse(err))
        return
    }
    
    c.JSON(200, gin.H{
        "success": true,
        "data": gin.H{
            "histories": histories,
            "total":     total,
            "page":      page,
            "size":      size,
        },
    })
}
```

---

## 功能需求 D7：ScheduleHandler（新增）

**文件**：`handler/schedule.go`

### D7.1 ScheduleHandler 结构体

**结构体定义**：
```go
type ScheduleHandler struct {
    scheduler service.ScanScheduler
}
```

### D7.2 API 端点

**1. GET /api/schedules**

**响应**：
```json
{
  "success": true,
  "data": {
    "schedules": [
      {
        "id": 1,
        "name": "每 30 分钟扫描",
        "is_active": true,
        "ip_range": "192.168.1.0/24",
        "interval_seconds": 1800,
        "last_run_at": "2024-01-15T10:00:00Z",
        "next_run_at": "2024-01-15T10:30:00Z"
      }
    ]
  }
}
```

**2. POST /api/schedules**

**请求**：
```json
{
  "name": "每 30 分钟扫描",
  "ip_range": "192.168.1.0/24",
  "interval_seconds": 1800
}
```

**3. PUT /api/schedules/:id**

**请求**：
```json
{
  "name": "每小时扫描",
  "ip_range": "192.168.1.0/24",
  "interval_seconds": 3600,
  "is_active": true
}
```

**4. DELETE /api/schedules/:id**

**响应**：
```json
{
  "success": true
}
```

**5. POST /api/schedules/:id/toggle**

**请求**：
```json
{
  "is_active": false
}
```

---

## 功能需求 D8：错误处理（增强版）

**统一错误响应格式**：
```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "错误描述信息",
    "details": {}
  }
}
```

**错误码定义**：
| 错误码 | HTTP 状态 | 说明 |
|--------|-----------|------|
| SUCCESS | 200 | 成功 |
| BAD_REQUEST | 400 | 请求参数错误 |
| UNAUTHORIZED | 401 | 未授权（Token 无效或过期） |
| FORBIDDEN | 403 | 禁止访问（权限不足） |
| NOT_FOUND | 404 | 资源不存在 |
| CONFLICT | 409 | 资源冲突（如扫描已在运行） |
| INTERNAL_ERROR | 500 | 服务器内部错误 |

**实现示例**：
```go
type ErrorResponse struct {
    Error struct {
        Code    string      `json:"code"`
        Message string      `json:"message"`
        Details interface{} `json:"details,omitempty"`
    } `json:"error"`
}

func ErrorResponse(err error) ErrorResponse {
    var resp ErrorResponse
    resp.Error.Message = err.Error()
    
    switch err {
    case service.ErrScanRunning:
        resp.Error.Code = "SCAN_RUNNING"
    case service.ErrDeviceNotFound:
        resp.Error.Code = "DEVICE_NOT_FOUND"
    case service.ErrUnauthorized:
        resp.Error.Code = "UNAUTHORIZED"
    default:
        resp.Error.Code = "INTERNAL_ERROR"
    }
    
    return resp
}
```

---

## 验收标准

- [ ] 所有 API 端点实现
- [ ] JWT 认证中间件正常工作
- [ ] 登录/登出功能正常
- [ ] Token 自动注入和验证
- [ ] 设备导出 CSV 功能正常
- [ ] 扫描历史记录查询正常
- [ ] 自动扫描计划 CRUD 正常
- [ ] CORS 配置正确
- [ ] 错误处理统一（包含 401）
- [ ] 参数验证完善
- [ ] API 文档完整
- [ ] 服务器优雅关闭

---

## 开发任务清单

### 任务 D1：路由配置增强
- [ ] 更新 `api/router.go`
- [ ] 配置认证路由组
- [ ] 添加 JWT 中间件
- [ ] 配置公开 API 和认证 API

### 任务 D2：Session 中间件（新增）
- [ ] 创建 `api/middleware/session.go`
- [ ] 实现 SessionAuthMiddleware 函数
- [ ] 实现从 Cookie 读取 session_id
- [ ] 实现 Session 验证
- [ ] 实现用户信息注入上下文
- [ ] 添加中间件测试

### 任务 D3：AuthHandler（新增）
- [ ] 创建 `api/handler/auth.go`
- [ ] 定义 AuthHandler 结构体
- [ ] 实现 Login 方法
- [ ] 实现 Logout 方法
- [ ] 实现 GetCurrentUser 方法
- [ ] 定义 LoginRequest 结构体
- [ ] 添加单元测试

### 任务 D4：DeviceHandler 增强
- [ ] 更新 `api/handler/device.go`
- [ ] 实现 UpdateDevice 方法
- [ ] 实现 DeleteDevice 方法
- [ ] 实现 ExportDevices 方法（新增）
- [ ] 添加导出测试

### 任务 D5：ScanHandler 增强
- [ ] 更新 `api/handler/scan.go`
- [ ] 实现 GetHistory 方法（新增）
- [ ] 完善 GetStatus 方法（添加更多字段）
- [ ] 添加单元测试

### 任务 D6：ScheduleHandler（新增）
- [ ] 创建 `api/handler/schedule.go`
- [ ] 定义 ScheduleHandler 结构体
- [ ] 实现 ListSchedules 方法
- [ ] 实现 CreateSchedule 方法
- [ ] 实现 UpdateSchedule 方法
- [ ] 实现 DeleteSchedule 方法
- [ ] 实现 ToggleSchedule 方法
- [ ] 添加单元测试

### 任务 D7：错误处理增强
- [ ] 更新 `api/handler/errors.go`
- [ ] 添加 UNAUTHORIZED 错误码
- [ ] 添加 FORBIDDEN 错误码
- [ ] 完善 ErrorResponse 函数

---

## 外部依赖

| 依赖库 | 用途 | 版本 |
|--------|------|------|
| github.com/gin-gonic/gin | Web 框架 | v1.9.1 |
| github.com/google/uuid | SessionID 生成 | v1.5.0 |

---

## 依赖模块

| 模块 | 依赖内容 |
|------|----------|
| 模块 C | DeviceService, ScanService, SettingsService, AuthService, ScanScheduler, ExportService |

---

## 相关文档

- [架构设计文档](../../../.trae/documents/wifi-device-scanner-architecture.md)
- [并行开发计划](../../../.trae/documents/parallel-development-plan.md)
- [功能补充计划](../../../.trae/documents/feature-enhancement-plan.md)
- [模块 A：数据层](./module-a-data-layer.md)
- [模块 B：扫描层](./module-b-scanner.md)
- [模块 C：业务层](./module-c-service.md)
- [模块 E：前端基础](./module-e-frontend-base.md)
