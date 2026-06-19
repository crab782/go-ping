# Go 后端打包策略与安全部署指南

## 1. 打包模式对比

### 模式 A：纯后端（无前端嵌入）
```
wifi-scanner.exe  (2.85 MB)
```

**特点**：
- ✅ 文件最小
- ✅ 前后端独立升级
- ✅ 适合微服务架构
- ⚠️ 需要额外部署前端

### 模式 B：All-in-One（含前端嵌入）
```
wifi-scanner-standalone.exe  (5.17 MB)
```

**特点**：
- ✅ 单一文件，极简部署
- ✅ 用户只需下载一个文件
- ✅ 易于分发和安装
- ⚠️ 前后端需要一起升级

### 体积对比
```
纯后端：         2.85 MB
含前端嵌入：     5.17 MB
前端资源大小：   2.32 MB (HTML + CSS + JS + Assets)
```

---

## 2. 杀毒软件误报原因分析

### 2.1 为什么会被误报？

你的项目包含以下"高风险"特征：

```
❌ ICMP Ping 扫描功能
❌ ARP 网络发现功能
❌ RAW Socket 操作
❌ 体积小但功能复杂
❌ 无数字签名
❌ 无版本信息
```

**杀毒软件判断逻辑**：
```
网络工具特征 + 无签名 + 小体积 = 可疑程序 ⚠️
```

### 2.2 误报率对比

| 打包方式 | 签名状态 | 误报风险 | 解决办法 |
|---------|---------|---------|---------|
| 纯 exe | 无签名 | 🔴 高 | 添加签名 |
| 纯 exe | 自签名 | 🟡 中 | 提交白名单 |
| 纯 exe | 商业签名 | 🟢 低 | 直接发布 |
| All-in-One | 无签名 | 🔴 高 | 添加签名 |
| All-in-One | 商业签名 | 🟢 低 | 直接发布 |

---

## 3. 完整解决方案

### 方案 1：添加版本信息和元数据（免费）

#### 步骤 1：创建资源文件（version.rc）

在项目根目录创建 `version.rc`：

```rc
#define WIN32_LEAN_AND_MEAN
#include <windows.h>

VS_VERSION_INFO VERSIONINFO
    FILEVERSION     1,0,0,0
    PRODUCTVERSION  1,0,0,0
    FILEFLAGSMASK   VS_FFI_FILEFLAGSMASK
    FILEFLAGS       0
    FILEOS          VOS_NT_WINDOWS32
    FILETYPE        VFT_APP
    FILESUBTYPE     0
BEGIN
    BLOCK "StringFileInfo"
    BEGIN
        BLOCK "080404b0"
        BEGIN
            VALUE "CompanyName",      "WiFi Scanner"
            VALUE "FileDescription",  "WiFi Device Scanner - Network monitoring and device discovery tool"
            VALUE "FileVersion",      "1.0.0"
            VALUE "InternalName",     "wifi-scanner"
            VALUE "OriginalFilename", "wifi-scanner-standalone.exe"
            VALUE "ProductName",      "WiFi Device Scanner"
            VALUE "ProductVersion",   "1.0.0"
            VALUE "LegalCopyright",   "Copyright (C) 2024"
        END
    END
    BLOCK "VarFileInfo"
    BEGIN
        VALUE "Translation", 0x0804, 0x04B0
    END
END
```

#### 步骤 2：编译资源文件

Windows 自带 `rc.exe`，通常在 Visual Studio 或 Windows SDK 中：

```powershell
# 方式 1：使用 windres (MinGW)
windres -O coff -o version.syso version.rc

# 方式 2：使用 rc.exe (Visual Studio)
# 找到 rc.exe 路径后执行
& "C:\Program Files (x86)\Windows Kits\10\bin\10.0.22621.0\x64\rc.exe" version.rc
```

#### 步骤 3：编译程序

```powershell
go build -ldflags="-X main.version=1.0.0" -o wifi-scanner-standalone.exe .
```

**编译产物**：
- 右键属性 → 详细信息 → 可以看到版本信息
- 文件描述、版权信息等都会显示

---

### 方案 2：代码签名（推荐用于正式发布）

#### 签名类型对比

| 类型 | 费用 | 信任度 | 适用场景 |
|------|------|--------|---------|
| 个人自签名 | 免费 | ❌ 浏览器不信任 | 仅测试 |
| 免费证书 (Let's Encrypt) | 免费 | ⚠️ 仅 HTTPS | 不能签 exe |
| OV 代码签名 | ¥500-1000/年 | ✅ 中等 | 商业软件 |
| EV 代码签名 | ¥2000-5000/年 | ✅✅ 最高 | 商业软件分发 |

#### Windows 自签名（仅测试用）

```powershell
# 1. 创建代码签名证书
$cert = New-SelfSignedCertificate `
    -Type CodeSigningCert `
    -Subject "CN=WiFi Scanner, O=Your Name, C=CN" `
    -KeyUsage DigitalSignature `
    -CertStoreLocation Cert:\CurrentUser\My

# 2. 导出为 PFX
$password = ConvertTo-SecureString -String "your-password" -Force -AsPlainText
Export-PfxCertificate -Cert $cert -FilePath "certificate.pfx" -Password $password

# 3. 签名程序
# 需要下载 signtool.exe (Windows SDK)
& "C:\Program Files (x86)\Windows Kits\10\bin\10.0.22621.0\x64\signtool.exe" sign `
    /f certificate.pfx `
    /p your-password `
    /fd SHA256 `
    /tr http://timestamp.digicert.com `
    /td SHA256 `
    wifi-scanner-standalone.exe

# 4. 验证签名
& "C:\Program Files (x86)\Windows Kits\10\bin\10.0.22621.0\x64\signtool.exe" verify /pa /v wifi-scanner-standalone.exe
```

**签名后的效果**：
- Windows SmartScreen："发布者：WiFi Scanner" ✅
- 右键属性 → 数字签名 → 显示证书信息 ✅
- 杀毒软件降低误报率 ✅

#### 商业签名证书购买

**推荐机构**：
- DigiCert（EV 代码签名，最权威）
- Sectigo / Comodo（OV/EV 代码签名，性价比高）
- 沃通（国内，中文支持）

---

### 方案 3：代码签名 + 杀毒软件白名单提交

#### 步骤 1：签名程序

按照上述方案 2 完成代码签名

#### 步骤 2：提交白名单申请

**主要杀毒软件白名单申请入口**：

1. **Windows Defender**
   - URL: https://www.microsoft.com/wdsi/filesubmission
   - 需要 Microsoft 账户
   - 提交后 1-3 工作日审核

2. **VirusTotal**
   - URL: https://www.virustotal.com
   - 免费
   - 提交后可查看各杀毒软件检测结果

3. **Avast / AVG**
   - URL: https://www.avast.com/false-positive-submission-form
   - 需要签名后再提交

4. **Kaspersky**
   - URL: https://falsepositives.kaspersky.com
   - 需要提供软件说明

5. **McAfee**
   - URL: https://www.mcafee.com/enterprise/en-us/partners/pProgram.html
   - 需要商业合作

**提交信息模板**：

```
Software Name: WiFi Device Scanner
Version: 1.0.0
File Hash (SHA-256): [使用 PowerShell: (Get-FileHash file.exe).Hash]
Description: 
  - Network device scanner for WiFi monitoring
  - Uses ICMP ping and ARP to discover devices
  - Features local network device management
  - Not a virus or malware
  - Developed using Go programming language
  - Source code available at: [GitHub URL]
```

---

## 4. 部署方案推荐

### 方案 A：All-in-One 单文件部署（适合分发给用户）

**适用场景**：
- Windows 桌面应用
- 小型团队内部使用
- 需要简单部署的环境

**部署步骤**：

```powershell
# 1. 添加版本信息和签名
windres -O coff -o version.syso version.rc
go build -ldflags="-X main.version=1.0.0" -o wifi-scanner-standalone.exe .

# 2. 代码签名（如有证书）
signtool sign /f cert.pfx /p password /tr http://timestamp.digicert.com /td SHA256 /fd SHA256 wifi-scanner-standalone.exe

# 3. 创建数据目录（可选）
mkdir data

# 4. 分发
# 将 wifi-scanner-standalone.exe 分发给用户即可
```

**用户使用**：

```powershell
# 运行
.\wifi-scanner-standalone.exe

# 或双击运行
# 程序会：
# 1. 启动 Web 服务 (http://localhost:8080)
# 2. 自动打开浏览器
# 3. 前端页面自动加载
```

---

### 方案 B：前后端分离部署（适合生产环境）

**适用场景**：
- 需要水平扩展
- 高并发访问
- 专业的运维团队

**部署结构**：

```
/opt/wifi-scanner/
├── backend/
│   ├── wifi-scanner     (可执行文件)
│   ├── devices.db       (数据库)
│   └── oui.txt         (OUI 数据库)
├── frontend/
│   ├── index.html
│   ├── assets/
│   └── static/
└── nginx.conf          (反向代理配置)
```

**Nginx 配置**（nginx.conf）：

```nginx
server {
    listen 80;
    server_name your-domain.com;

    # 前端静态文件
    root /var/www/wifi-scanner/frontend;
    index index.html;

    # API 反向代理
    location /api/ {
        proxy_pass http://127.0.0.1:8080/api/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # WebSocket 支持（如需要）
    location /ws/ {
        proxy_pass http://127.0.0.1:8080/ws/;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }

    # SPA 路由支持
    location / {
        try_files $uri $uri/ /index.html;
    }
}
```

**部署步骤**：

```bash
# 1. 编译纯后端（无前端嵌入）
go build -o backend/wifi-scanner .

# 2. 构建前端
cd apps/web
npm install
npm run build
cp -r dist/* /var/www/wifi-scanner/frontend/

# 3. 配置 Nginx
sudo cp nginx.conf /etc/nginx/sites-available/wifi-scanner
sudo ln -s /etc/nginx/sites-available/wifi-scanner /etc/nginx/sites-enabled/

# 4. 启动后端服务
./backend/wifi-scanner &

# 5. 重启 Nginx
sudo systemctl restart nginx
```

---

## 5. 实际测试结果

### 5.1 当前项目编译状态

| 打包方式 | 文件名 | 大小 | 说明 |
|---------|-------|------|------|
| 纯后端 | wifi-scanner.exe | 2.85 MB | 无前端嵌入 |
| All-in-One | wifi-scanner-standalone.exe | 5.17 MB | 含前端资源 |

### 5.2 前端构建信息

```
dist/index.html                   0.45 kB │ gzip:   0.29 kB     
dist/assets/index-D_0ej3VU.css   46.19 kB │ gzip:   8.72 kB     
dist/assets/index-UNBqaq-Y.js   515.74 kB │ gzip: 163.63 kB     

总计：562.38 kB (gzip 后约 172.64 kB)
```

### 5.3 嵌入代码已创建

已创建 `embed.go` 文件，实现了：
- ✅ 静态文件嵌入
- ✅ SPA 路由处理
- ✅ Content-Type 自动识别
- ✅ 404 fallback 到 index.html

**使用方法**：

```go
// main.go 中集成
func main() {
    // ... 其他初始化代码 ...
    
    // 启动静态文件服务
    go ServeStaticFiles(":8080")
    
    // ... 其他路由 ...
}
```

---

## 6. 最佳实践建议

### 6.1 开发阶段

```bash
# 使用纯后端编译（快速）
go build -o wifi-scanner.exe .

# 前端单独开发
cd apps/web
npm run dev
```

### 6.2 发布阶段

```bash
# 1. 构建前端
cd apps/web
npm run build

# 2. All-in-One 编译
go build -ldflags="-X main.version=1.0.0" -o wifi-scanner-standalone.exe .

# 3. 添加资源文件（可选）
windres -O coff -o version.syso version.rc
go build -ldflags="-X main.version=1.0.0" -o wifi-scanner-standalone.exe .

# 4. 代码签名（如有证书）
signtool sign /f cert.pfx /p password /tr http://timestamp.digicert.com /td SHA256 /fd SHA256 wifi-scanner-standalone.exe

# 5. 提交白名单
# 使用 VirusTotal 检查：https://www.virustotal.com
```

### 6.3 防误报建议

1. **✅ 添加版本信息和公司信息**
2. **✅ 使用代码签名**
3. **✅ 提交主要杀软白名单**
4. **✅ 提供官方下载链接和源码仓库**
5. **✅ 在软件说明中明确用途**
6. **❌ 避免使用壳加密或加壳工具**
7. **❌ 避免捆绑其他软件**

---

## 7. 推荐部署流程

```
开发完成 → 代码签名 → 构建发布包 → 提交白名单 → 正式发布
```

**预计时间**：
- 添加版本信息：5 分钟
- 代码签名：1-2 天（购买证书）
- 杀软白名单：1-3 天

**总成本**：
- OV 代码签名：¥500-1000/年
- 或使用免费的个人证书（仅测试）

---

**文档版本**：v1.0
**更新日期**：2026-05-27
