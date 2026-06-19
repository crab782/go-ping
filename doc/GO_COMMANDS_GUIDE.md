# Go 项目操作完全指南

## 1. 快速参考表

| 操作 | 命令 | 适用场景 |
|------|------|----------|
| 直接运行 | `go run .` | 开发调试 |
| 编译为 exe | `go build -o app.exe .` | 生成可执行文件 |
| 安装到 GOPATH | `go install .` | 全局命令行工具 |
| 运行测试 | `go test ./...` | 验证代码正确性 |
| 交叉编译 | `SET GOOS=linux && go build .` | 编译其他平台 |
| 依赖管理 | `go get` / `go mod tidy` | 添加或整理依赖 |

---

## 2. 详细说明

### 2.1 直接运行（go run）

**用途**：快速测试和调试，无需生成可执行文件

```bash
# 运行整个项目
go run .

# 运行特定文件
go run main.go

# 带参数运行
go run . -config config.yaml
```

**特点**：
- ✅ 即时运行，无需手动编译
- ✅ 适合开发调试
- ⚠️ 每次运行都要重新编译
- ⚠️ 不生成可执行文件

**你的项目实际测试**：
```bash
go run .
```

---

### 2.2 编译为可执行文件（go build）

**用途**：生成可分发的可执行文件

```bash
# 编译为可执行文件（Windows .exe）
go build -o wifi-scanner.exe .

# 编译为可执行文件（Linux/macOS，无扩展名）
go build -o wifi-scanner .

# 编译到当前目录（使用模块名作为文件名）
go build .

# 编译并去除调试信息（减小文件大小）
go build -ldflags="-s -w" -o wifi-scanner.exe .

# 编译并指定版本信息
go build -ldflags="-X main.version=1.0.0" -o wifi-scanner.exe .
```

**特点**：
- ✅ 生成独立的可执行文件
- ✅ 可以分发给他人使用
- ✅ 编译一次，多次运行
- ⚠️ 需要手动执行编译步骤

**你的项目实际测试**：
```bash
# 编译
go build -o wifi-scanner.exe .

# 查看文件信息
Get-Item wifi-scanner.exe | Select-Object Name, Length, LastWriteTime
```
**结果**：
- 文件大小：2.85 MB
- 平台：Windows amd64

---

### 2.3 安装到 GOPATH/bin（go install）

**用途**：安装为全局命令行工具

```bash
# 安装到 GOPATH/bin
go install .

# 安装后，可以直接使用命令名运行（需要 GOPATH/bin 在 PATH 中）
wifi-scanner

# 安装特定版本
go install github.com/example/tool@v1.2.3
```

**特点**：
- ✅ 安装后全局可用
- ✅ 适合命令行工具
- ⚠️ 需要 GOPATH/bin 在 PATH 中
- ⚠️ 不适合分发给最终用户

**配置 PATH（Windows）**：
```powershell
# 添加到用户环境变量
$env:PATH += ";$env:USERPROFILE\go\bin"

# 永久添加（需要管理员权限）
[System.Environment]::SetEnvironmentVariable(
    "PATH",
    [System.Environment]::GetEnvironmentVariable("PATH", "Machine") + ";$env:USERPROFILE\go\bin",
    "Machine"
)
```

---

### 2.4 运行测试（go test）

**用途**：运行单元测试和集成测试，确保代码质量

```bash
# 运行所有测试
go test ./...

# 运行测试并显示详细信息
go test -v ./...

# 运行测试并显示代码覆盖率
go test -cover ./...

# 运行特定包的测试
go test ./scanner

# 运行特定包的测试（详细输出）
go test -v ./scanner

# 运行特定测试函数
go test -v ./scanner -run TestPing

# 运行测试并生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

**特点**：
- ✅ 确保代码质量
- ✅ 发现潜在的 bug
- ✅ 支持单元测试和集成测试
- ✅ 可以集成到 CI/CD

**你的项目实际测试**：
```bash
# 运行 scanner 包的测试
go test ./scanner -v

# 运行所有测试（带覆盖率）
go test ./... -cover
```

**测试结果**：
- ✅ `pkg/netutil`: 100% 覆盖率
- ✅ `scanner`: 80.2% 覆盖率

---

### 2.5 交叉编译（跨平台编译）

**用途**：在一台电脑上编译其他平台的可执行文件

#### Windows 编译 Linux

```powershell
# 禁用 CGO（交叉编译需要）
$env:CGO_ENABLED = "0"

# 设置目标平台
$env:GOOS = "linux"
$env:GOARCH = "amd64"

# 编译
go build -o wifi-scanner-linux .

# 恢复环境
$env:CGO_ENABLED = "1"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
```

#### Windows 编译 macOS

```powershell
# macOS AMD64
$env:CGO_ENABLED = "0"
$env:GOOS = "darwin"
$env:GOARCH = "amd64"
go build -o wifi-scanner-macos-amd64 .

# macOS ARM64 (Apple Silicon)
$env:CGO_ENABLED = "0"
$env:GOOS = "darwin"
$env:GOARCH = "arm64"
go build -o wifi-scanner-macos-arm64 .

# 恢复环境
$env:CGO_ENABLED = "1"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
```

#### Linux/macOS 编译 Windows

```bash
# Linux 编译 Windows
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o wifi-scanner.exe .

# macOS 编译 Windows
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o wifi-scanner.exe .
```

**常见平台组合**：
| GOOS | GOARCH | 说明 |
|------|--------|------|
| windows | amd64 | Windows 64位 |
| windows | 386 | Windows 32位 |
| linux | amd64 | Linux 64位 |
| linux | arm64 | Linux ARM64 |
| darwin | amd64 | macOS Intel |
| darwin | arm64 | macOS Apple Silicon |

**特点**：
- ✅ 一台电脑编译所有平台
- ✅ 适合 CI/CD 流程
- ⚠️ 不能编译需要 CGO 的包（如 sqlite）

---

### 2.6 模块管理（go mod）

**用途**：管理项目依赖

#### 初始化项目

```bash
# 创建新项目
mkdir myproject
cd myproject
go mod init myproject

# 初始化为可执行项目
go mod init github.com/username/myproject
```

#### 添加依赖

```bash
# 添加最新版本
go get github.com/some/package

# 添加指定版本
go get github.com/some/package@v1.2.3

# 添加特定提交
go get github.com/some/package@abc123

# 添加所有依赖（从 go.mod）
go mod download
```

#### 整理依赖

```bash
# 整理 go.mod 和 go.sum
go mod tidy

# 移除未使用的依赖
go mod tidy

# 下载所有依赖
go mod download
```

#### 查看依赖

```bash
# 查看所有依赖
go list -m all

# 查看依赖树
go mod graph

# 验证依赖完整性
go mod verify
```

#### 清理缓存

```bash
# 清理 Go 模块缓存
go clean -modcache

# 查看缓存位置
go env GOMODCACHE
```

**你的项目实际测试**：
```bash
# 查看所有依赖
go list -m all | Select-Object -First 10

# 整理依赖
go mod tidy
```

**依赖列表（前10个）**：
```
check-go-env
github.com/bytedance/gopkg v0.1.3
github.com/bytedance/sonic v1.15.0
github.com/cloudwego/base64x v0.1.6
github.com/davecgh/go-spew v1.1.1
github.com/gabriel-vasile/mimetype v1.4.12
github.com/gin-contrib/sse v1.1.0
github.com/gin-gonic/gin v1.12.0
github.com/go-ping/ping v1.1.0
```

---

## 3. 项目结构说明

### 3.1 标准 Go 项目结构

```
myproject/
├── main.go              # 程序入口
├── go.mod               # 模块定义
├── go.sum               # 依赖校验和
│
├── cmd/                 # 应用入口点
│   └── app/
│       └── main.go
│
├── internal/            # 私有包
│   ├── api/            # API 层
│   ├── service/        # 业务逻辑
│   ├── repository/     # 数据访问
│   └── model/          # 数据模型
│
├── pkg/                # 公共包（可被外部使用）
│   └── utils/
│
├── api/                # API 定义（OpenAPI/Proto）
│
├── configs/            # 配置文件
│
├── scripts/            # 构建和安装脚本
│
├── test/               # 集成测试
│
└── docs/               # 文档
```

### 3.2 你的项目结构

```
d:\go\ping/
├── main.go              # 程序入口点
├── go.mod               # 模块定义和依赖
├── go.sum               # 依赖的校验和
│
├── api/                 # HTTP API 层
│   ├── handler/         # 请求处理器
│   │   ├── scan.go      # 扫描相关 API
│   │   ├── schedule.go  # 定时任务 API
│   │   └── settings.go  # 设置 API
│   └── middleware/      # 中间件
│       └── cors.go      # CORS 跨域
│
├── models/              # 数据模型
│   ├── device.go       # 设备模型
│   ├── scan_history.go # 扫描历史
│   ├── user.go         # 用户模型
│   └── ...
│
├── repository/          # 数据访问层
│   ├── device.go       # 设备数据访问
│   ├── scan_history.go# 扫描历史访问
│   └── ...
│
├── service/            # 业务逻辑层
│   ├── scan.go        # 扫描服务
│   ├── auth.go        # 认证服务
│   ├── export.go      # 导出服务
│   └── ...
│
├── scanner/           # 扫描功能核心
│   ├── ping.go        # Ping 扫描
│   ├── arp.go         # ARP 扫描
│   ├── oui.go         # OUI 厂商查询
│   └── progress.go    # 进度跟踪
│
├── database/          # 数据库连接
│   └── sqlite.go      # SQLite 连接
│
├── middleware/        # 通用中间件
│   └── session.go     # Session 管理
│
├── config/            # 配置管理
│   └── config.go      # 配置加载
│
├── pkg/               # 公共工具包
│   └── netutil/       # 网络工具
│
├── data/              # 静态数据
│   └── oui.txt       # 厂商 OUI 数据库
│
└── apps/web/          # 前端应用（React）
    ├── src/           # 源代码
    ├── public/        # 静态资源
    └── package.json   # 前端依赖
```

### 3.3 分层架构说明

```
┌─────────────────────────────────────────┐
│            HTTP API 层                   │
│    (api/handler/*.go)                   │
│  - 处理 HTTP 请求                        │
│  - 参数验证                              │
│  - 返回 JSON 响应                        │
└──────────────────┬──────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────┐
│           业务逻辑层                      │
│    (service/*.go)                       │
│  - 核心业务逻辑                          │
│  - 权限检查                              │
│  - 数据转换                              │
└──────────────────┬──────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────┐
│          数据访问层                      │
│    (repository/*.go)                   │
│  - 数据库操作                            │
│  - CRUD 操作                            │
│  - 缓存管理                              │
└──────────────────┬──────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────┐
│           数据存储层                      │
│    (database/sqlite.go)                 │
│  - SQLite 连接管理                       │
│  - 数据库迁移                            │
└─────────────────────────────────────────┘
```

---

## 4. 常见问题处理

### 4.1 编译错误

#### 缺少依赖

```bash
# 自动下载缺失的依赖
go mod tidy
go mod download
```

#### 模块版本冲突

```bash
# 查看依赖冲突
go mod graph

# 升级或降级特定依赖
go get github.com/package@latest
go get github.com/package@v1.2.3
```

#### 交叉编译 CGO 错误

```bash
# 确保禁用 CGO
$env:CGO_ENABLED = "0"
```

### 4.2 测试失败

```bash
# 查看详细错误
go test -v ./...

# 运行单个测试
go test -v ./... -run TestFunctionName

# 调试模式（显示打印语句）
go test -v -count=1 ./...
```

### 4.3 依赖下载慢

```bash
# 使用国内镜像
go env -w GOPROXY=https://goproxy.cn,direct

# 查看当前代理
go env GOPROXY
```

---

## 5. 最佳实践

### 5.1 开发流程

```bash
# 1. 克隆项目
git clone https://github.com/user/project.git
cd project

# 2. 下载依赖
go mod download

# 3. 运行测试
go test ./...

# 4. 开发调试
go run .

# 5. 编译发布
go build -ldflags="-s -w" -o app.exe .
```

### 5.2 CI/CD 集成

```yaml
# GitHub Actions 示例
name: Build and Test
on: [push, pull_request]
jobs:
  build:
    runs-on: windows-latest
    steps:
      - uses: actions/checkout@v3
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      - name: Download dependencies
        run: go mod download
      - name: Build
        run: go build -o app.exe .
      - name: Test
        run: go test ./...
```

### 5.3 发布流程

```bash
# 1. 确保所有测试通过
go test ./...

# 2. 更新版本号（在代码中）
# 编辑 main.go 中的 version 变量

# 3. 清理依赖
go mod tidy

# 4. 编译各平台版本
# Windows
go build -ldflags="-s -w" -o wifi-scanner-windows-amd64.exe .

# Linux
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o wifi-scanner-linux-amd64 .
$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="1"

# macOS
$env:GOOS="darwin"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o wifi-scanner-darwin-amd64 .
$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="1"

# 5. 创建 Release 并上传文件
```

---

## 6. 常用命令速查

### 开发

```bash
go run .                    # 运行项目
go build .                  # 编译
go test ./...                # 测试
go get package@version       # 添加依赖
go mod tidy                 # 整理依赖
```

### 编译

```bash
go build -o app.exe .       # Windows
go build -o app .           # Linux/macOS
go build -ldflags="-s -w"   # 去除调试信息
```

### 交叉编译

```bash
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"; go build .
$env:CGO_ENABLED="0"; $env:GOOS="darwin"; $env:GOARCH="amd64"; go build .
```

### 测试

```bash
go test ./...                # 所有测试
go test -v ./...            # 详细输出
go test -cover ./...        # 覆盖率
```

---

## 7. 参考资料

- [Go 官方文档](https://go.dev/doc/)
- [Go Modules 文档](https://go.dev/blog/using-go-modules)
- [Go 测试文档](https://go.dev/doc/testing)
- [Go 命令行工具](https://pkg.go.dev/cmd/go)

---

**生成时间**：2026-05-27
**适用版本**：Go 1.21+
