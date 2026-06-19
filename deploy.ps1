# WiFi Scanner 部署脚本
# 使用方法：
# 1. 右键点击此脚本 -> 使用 PowerShell 运行
# 或
# 2. 在 PowerShell 中运行: .\deploy.ps1

Write-Host "======================================" -ForegroundColor Cyan
Write-Host "WiFi Scanner 部署脚本" -ForegroundColor Cyan
Write-Host "======================================" -ForegroundColor Cyan
Write-Host ""

# 配置
$ProjectRoot = "d:\go\ping"
$BackendDir = "$ProjectRoot\backend"
$FrontendDist = "$ProjectRoot\apps\web\dist"
$DeployDir = "$ProjectRoot\deploy"

# 步骤 1: 创建部署目录
Write-Host "📁 [1/5] 创建部署目录..." -ForegroundColor Yellow
if (!(Test-Path $DeployDir)) {
    New-Item -ItemType Directory -Path $DeployDir -Force | Out-Null
}
Write-Host "   ✅ 部署目录已创建: $DeployDir" -ForegroundColor Green

# 步骤 2: 编译后端（不嵌入前端）
Write-Host "`n🔨 [2/5] 编译后端程序..." -ForegroundColor Yellow
Set-Location $ProjectRoot

# 编译小 exe（不嵌入前端）
go build -ldflags="-X main.version=1.0.0" -o "$DeployDir\wifi-scanner.exe" .

if ($LASTEXITCODE -ne 0) {
    Write-Host "   ❌ 编译失败!" -ForegroundColor Red
    exit 1
}
Write-Host "   ✅ 后端编译完成" -ForegroundColor Green

# 步骤 3: 复制前端资源
Write-Host "`n📦 [3/5] 复制前端资源..." -ForegroundColor Yellow
if (!(Test-Path $FrontendDist)) {
    Write-Host "   ⚠️  前端未构建，正在构建..." -ForegroundColor Yellow
    Set-Location "$ProjectRoot\apps\web"
    npm run build
    if ($LASTEXITCODE -ne 0) {
        Write-Host "   ❌ 前端构建失败!" -ForegroundColor Red
        exit 1
    }
    Set-Location $ProjectRoot
}

# 创建 dist 文件夹并复制
$DeployDist = "$DeployDir\dist"
if (Test-Path $DeployDist) {
    Remove-Item $DeployDist -Recurse -Force
}
New-Item -ItemType Directory -Path $DeployDist -Force | Out-Null
Copy-Item -Path "$FrontendDist\*" -Destination $DeployDist -Recurse
Write-Host "   ✅ 前端资源已复制到 dist 文件夹" -ForegroundColor Green

# 步骤 4: 创建数据目录
Write-Host "`n📂 [4/5] 创建数据目录..." -ForegroundColor Yellow
$DataDir = "$DeployDir\data"
New-Item -ItemType Directory -Path $DataDir -Force | Out-Null

# 复制 OUI 数据库（如存在）
if (Test-Path "$ProjectRoot\data\oui.txt") {
    Copy-Item "$ProjectRoot\data\oui.txt" -Destination $DataDir
    Write-Host "   ✅ OUI 数据库已复制" -ForegroundColor Green
} else {
    Write-Host "   ℹ️  OUI 数据库不存在，跳过" -ForegroundColor Gray
}

# 步骤 5: 显示部署结果
Write-Host "`n📊 [5/5] 部署完成!" -ForegroundColor Green
Write-Host ""
Write-Host "======================================" -ForegroundColor Cyan
Write-Host "部署结构:" -ForegroundColor Cyan
Write-Host "======================================" -ForegroundColor Cyan

Get-ChildItem $DeployDir -Recurse | ForEach-Object {
    $relativePath = $_.FullName.Replace($DeployDir, "")
    $size = if (!$_.PSIsContainer) { 
        $sizeKB = [math]::Round($_.Length / 1KB, 2)
        "$sizeKB KB"
    } else { 
        "<DIR>" 
    }
    Write-Host "  $relativePath  ($size)"
}

Write-Host ""
Write-Host "======================================" -ForegroundColor Cyan
Write-Host "使用方法:" -ForegroundColor Cyan
Write-Host "======================================" -ForegroundColor Cyan
Write-Host "  1. 进入部署目录: cd $DeployDir" -ForegroundColor White
Write-Host "  2. 运行程序: .\wifi-scanner.exe" -ForegroundColor White
Write-Host "  3. 访问: http://localhost:8080" -ForegroundColor White
Write-Host ""
Write-Host "📦 打包分发:" -ForegroundColor Cyan
Write-Host "  只需分发 $DeployDir 文件夹即可" -ForegroundColor White
Write-Host "  用户解压后双击 wifi-scanner.exe" -ForegroundColor White
Write-Host ""
