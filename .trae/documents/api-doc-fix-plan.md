# API 文档修正计划

## 目标
修正模块 D、E、F 文档中发现的 API 接口不匹配问题，确保三个文档的接口定义完全一致。

## 发现的问题

### 1. 模块 D 缺少 `/scan/progress` 路由
- **问题**：模块 F 前端调用了 `GET /scan/progress` 接口，但模块 D 的路由表中未定义此路由
- **影响**：前端无法获取扫描进度
- **修复位置**：`doc/module-d-api.md`

### 2. 模块 E 缺少设备历史类型定义
- **问题**：模块 D 和模块 F 都涉及设备历史接口，但模块 E 的类型定义中缺少 `DeviceHistoryResponse`
- **影响**：前端调用设备历史接口时缺少类型支持
- **修复位置**：`doc/module-e-frontend-base.md`

### 3. 模块 D 缺少 `GetProgress` Handler 说明
- **问题**：模块 F 调用了 `scanAPI.getProgress()`，但模块 D 的 ScanHandler 中未说明此方法
- **影响**：后端实现缺少指导
- **修复位置**：`doc/module-d-api.md`

## 修正步骤

### 步骤 1：修正模块 D 文档
**文件**：`doc/module-d-api.md`

#### 1.1 更新路由表
在 `D1.1 路由表` 部分，扫描相关路由组中添加：
```go
// 扫描相关
auth.POST("/scan/start", handler.ScanHandler.StartScan)
auth.GET("/scan/status", handler.ScanHandler.GetStatus)
auth.GET("/scan/progress", handler.ScanHandler.GetProgress)  // 新增
auth.POST("/scan/stop", handler.ScanHandler.StopScan)
auth.GET("/scan/history", handler.ScanHandler.GetHistory)
```

#### 1.2 补充 ScanHandler 的 GetProgress 方法
在 `D6.1 API 端点增强` 部分添加：
```markdown
**GET /api/scan/progress**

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
```

### 步骤 2：修正模块 E 文档
**文件**：`doc/module-e-frontend-base.md`

#### 2.1 补充设备历史类型
在 `E4.4 响应类型` 部分添加：
```typescript
// 设备历史响应
export interface DeviceHistoryResponse {
  success: boolean
  data: {
    devices: Device[]
    total: number
  }
}
```

### 步骤 3：验证修正
- [ ] 确认模块 D 的路由表包含所有前端调用的接口
- [ ] 确认模块 E 的类型定义覆盖所有前端使用的响应类型
- [ ] 确认模块 F 的 API 调用与模块 D 的路由一致
- [ ] 确认三个文档的接口路径、HTTP 方法、响应格式完全匹配

## 验收标准
1. 所有 API 接口在三个文档中定义一致
2. 路由表完整覆盖所有前端调用的接口
3. 类型定义完整覆盖所有响应格式
4. 文档中的代码示例正确且可执行

## 影响范围
- **修改文档**：3 个（module-d-api.md, module-e-frontend-base.md）
- **影响模块**：模块 D（API 层）、模块 E（前端基础）
- **开发影响**：无代码修改，仅文档修正
