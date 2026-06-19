# 认证方案变更说明 - JWT Token → Session + Cookie

**变更时间**: 2024-01-15  
**版本**: 2.0

---

## 变更原因

### 原方案（JWT Token）

**特点**：
- Token 存储在客户端（localStorage）
- 无状态认证
- 适合分布式系统

**缺点**：
- Token 无法在服务端撤销（除非使用黑名单）
- Token 泄露风险高（XSS 攻击）
- 需要额外的 Token 刷新机制
- 对于单体应用过于复杂

---

### 新方案（Session + Cookie）

**特点**：
- Session 存储在服务端（内存）
- Cookie 存储在客户端（HttpOnly）
- 有状态认证
- 适合单体应用

**优点**：
- ✅ Session 可立即在服务端撤销
- ✅ HttpOnly Cookie 防止 XSS 读取
- ✅ 实现简单，无需 Token 刷新
- ✅ 浏览器自动处理 Cookie
- ✅ 前端代码更简洁

**缺点**：
- ❌ 服务端需要存储 Session（内存）
- ❌ 不适合分布式系统（需要 Session 共享）
- ❌ CSRF 攻击风险（通过 SameSite Cookie 属性缓解）

---

## 方案对比

| 对比项 | JWT Token | Session + Cookie |
|--------|-----------|------------------|
| **存储位置** | 客户端 localStorage | 服务端内存 + 客户端 Cookie |
| **防 XSS** | ❌ 可被 JS 读取 | ✅ HttpOnly 无法读取 |
| **防 CSRF** | ✅ 自动防护 | ⚠️ 需 SameSite Cookie |
| **撤销支持** | ❌ 困难（需黑名单） | ✅ 立即撤销 |
| **扩展性** | ✅ 无状态，易扩展 | ❌ 有状态，需 Session 共享 |
| **实现复杂度** | ⭐⭐⭐ 中等 | ⭐⭐ 简单 |
| **前端代码** | 需要 Token 管理 | 浏览器自动处理 |
| **适用场景** | 分布式系统 | 单体应用 |

---

## 实现细节

### Session 存储

**方案**：使用 Go 的 `sync.Map` 存储在内存中

```go
type SessionManager struct {
    sessions sync.Map  // map[sessionID]*Session
}

type Session struct {
    UserID    uint
    Username  string
    CreatedAt time.Time
    ExpiresAt time.Time
}
```

**优点**：
- 无需额外依赖
- 性能高（内存操作）
- 实现简单

**缺点**：
- 重启后 Session 丢失
- 无法跨实例共享

---

### Session 生命周期

```
1. 用户登录成功
   ↓
2. 创建 Session（生成 UUID 作为 SessionID）
   ↓
3. 设置 Cookie（HttpOnly, Max-Age=86400）
   ↓
4. 后续请求自动携带 Cookie
   ↓
5. 服务端验证 Session
   ↓
6. 登出时删除 Session
```

---

### Cookie 配置

```go
http.SetCookie(w, &http.Cookie{
    Name:     "session_id",
    Value:    sessionID,
    Path:     "/",
    HttpOnly: true,      // 防止 XSS
    MaxAge:   86400,     // 24 小时
    SameSite: http.SameSiteLaxMode,  // 防止 CSRF
    Secure:   false,     // HTTPS 时设为 true
})
```

**配置说明**：
- `HttpOnly: true` - JavaScript 无法读取，防止 XSS
- `Path: /` - 所有路径可用
- `Max-Age: 86400` - 24 小时后过期
- `SameSite: Lax` - 防止 CSRF 攻击
- `Secure: false` - 开发环境 HTTP，生产环境应为 true

---

## API 变化

### 登录 API

**原方案（JWT）**：
```http
POST /api/auth/login
Body: { "username": "admin", "password": "password" }

Response: {
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": { "id": 1, "username": "admin" }
}
```

**新方案（Session）**：
```http
POST /api/auth/login
Body: { "username": "admin", "password": "password" }

Response: {
  "success": true,
  "user": { "id": 1, "username": "admin" }
}

Set-Cookie: session_id=abc123; Path=/; HttpOnly; Max-Age=86400; SameSite=Lax
```

**变化**：
- ❌ 移除响应中的 `token` 字段
- ✅ 新增 `Set-Cookie` 响应头

---

### 登出 API

**原方案（JWT）**：
```http
POST /api/auth/logout
Headers: { "Authorization": "Bearer xxx" }

Response: { "success": true }
```

**新方案（Session）**：
```http
POST /api/auth/logout
（浏览器自动携带 Cookie）

Response: { "success": true }

Set-Cookie: session_id=; Path=/; Max-Age=0
```

**变化**：
- ❌ 无需 Authorization Header
- ✅ 服务器删除 Session 并清除 Cookie

---

### 受保护 API

**原方案（JWT）**：
```http
GET /api/devices
Headers: { "Authorization": "Bearer xxx" }
```

**新方案（Session）**：
```http
GET /api/devices
（浏览器自动携带 Cookie）
```

**变化**：
- ❌ 无需 Authorization Header
- ✅ 浏览器自动携带 Cookie

---

## 前端代码变化

### 登录成功处理

**原方案（JWT）**：
```typescript
const handleLogin = async () => {
  const response = await authAPI.login(credentials)
  localStorage.setItem('token', response.token)  // ❌ 保存 Token
  navigate('/')
}
```

**新方案（Session）**：
```typescript
const handleLogin = async () => {
  const response = await authAPI.login(credentials)
  // ✅ Cookie 由浏览器自动保存，无需手动处理
  navigate('/')
}
```

---

### 登出处理

**原方案（JWT）**：
```typescript
const handleLogout = async () => {
  await authAPI.logout()
  localStorage.removeItem('token')  // ❌ 移除 Token
  navigate('/login')
}
```

**新方案（Session）**：
```typescript
const handleLogout = async () => {
  await authAPI.logout()
  // ✅ 服务器删除 Session，Cookie 自动过期
  navigate('/login')
}
```

---

### API 客户端配置

**原方案（JWT）**：
```typescript
const apiClient = axios.create({
  baseURL: '/api',
})

// 注入 Token
apiClient.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Token 过期处理
apiClient.interceptors.response.use(..., error => {
  if (error.response?.status === 401) {
    localStorage.removeItem('token')
    window.location.href = '/login'
  }
  return Promise.reject(error)
})
```

**新方案（Session）**：
```typescript
const apiClient = axios.create({
  baseURL: '/api',
  withCredentials: true,  // ✅ 自动携带 Cookie
})

// 无需 Token 注入
// 无需 Token 过期处理（浏览器自动处理）
```

---

## 安全考虑

### XSS 防护

**Session + Cookie 优势**：
- HttpOnly Cookie 无法被 JavaScript 读取
- 即使页面被注入恶意脚本，也无法窃取 SessionID

**配置**：
```go
http.SetCookie(w, &http.Cookie{
    HttpOnly: true,  // ✅ 防止 XSS
})
```

---

### CSRF 防护

**Session + Cookie 风险**：
- Cookie 会自动携带，可能被恶意网站利用

**防护措施**：
1. **SameSite Cookie 属性**：
```go
http.SetCookie(w, &http.Cookie{
    SameSite: http.SameSiteLaxMode,  // ✅ 防止 CSRF
})
```

2. **检查 Referer Header**（可选）：
```go
func CSRFMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        if c.Request.Method != "GET" {
            referer := c.Request.Referer()
            if !strings.HasPrefix(referer, "https://yourdomain.com") {
                c.AbortWithStatus(403)
                return
            }
        }
        c.Next()
    }
}
```

---

## 性能考虑

### Session 存储

**内存存储**：
- 优点：性能高，实现简单
- 缺点：重启丢失，无法跨实例

**优化方案**（可选）：
- Redis 存储 Session（支持分布式）
- 数据库存储 Session（持久化）

---

### Session 清理

**定期清理过期 Session**：
```go
func (sm *SessionManager) CleanupExpired() {
    sm.sessions.Range(func(key, value interface{}) bool {
        session := value.(*Session)
        if time.Now().After(session.ExpiresAt) {
            sm.sessions.Delete(key)
        }
        return true
    })
}

// 每小时清理一次
go func() {
    ticker := time.NewTicker(time.Hour)
    for range ticker.C {
        manager.CleanupExpired()
    }
}()
```

---

## 迁移指南

### 从 JWT 迁移到 Session

**步骤**：
1. 更新 AuthService 实现
2. 更新 AuthHandler
3. 更新中间件
4. 更新前端 API 客户端
5. 更新前端登录/登出逻辑
6. 测试认证流程

**注意事项**：
- 已登录用户需要重新登录
- 清除旧的 Token 相关代码
- 更新 API 文档

---

## 相关文档

- [模块 A：数据层](./module-a-data-layer.md)
- [模块 C：业务层](./module-c-service.md)
- [模块 D：API 层](./module-d-api.md)
- [模块 E：前端基础](./module-e-frontend-base.md)
- [模块 F：前端功能](./module-f-frontend-features.md)

---

## 版本历史

| 版本 | 日期 | 修改内容 |
|------|------|----------|
| 1.0 | 2024-01-15 | 初始版本（JWT Token 方案） |
| 2.0 | 2024-01-15 | 改为 Session + Cookie 方案 |
