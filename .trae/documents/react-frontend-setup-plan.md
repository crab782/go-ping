# React 前端项目初始化计划

## 目标
为 WiFi 设备检测项目初始化一个基于 React + TypeScript + shadcn/ui 的前端项目。

## 技术栈
- **框架**: React 18.2.0
- **语言**: TypeScript 5.3.0
- **构建工具**: Vite 5.0.0
- **UI 组件库**: shadcn/ui (latest)
- **样式**: Tailwind CSS 3.4.0
- **HTTP 客户端**: Axios 1.6.0
- **状态管理**: TanStack Query 5.0.0

## 目录结构
```
apps/
└── web/
    ├── public/                # 静态资源
    ├── src/                   # 源码
    │   ├── components/        # UI 组件
    │   │   ├── ui/            # shadcn/ui 组件
    │   │   └── ...
    │   ├── hooks/             # React Hooks
    │   ├── api/               # API 客户端
    │   ├── types/             # TypeScript 类型
    │   ├── lib/               # 工具函数
    │   ├── App.tsx            # 主应用
    │   ├── main.tsx           # 入口
    │   └── index.css          # 样式
    ├── package.json           # 依赖配置
    ├── vite.config.ts         # Vite 配置
    ├── tailwind.config.js     # Tailwind 配置
    ├── tsconfig.json          # TypeScript 配置
    └── components.json        # shadcn/ui 配置
```

## 实施步骤

### 步骤 1: 使用 Vite 创建 React + TypeScript 项目
```bash
# 在项目根目录执行
npm create vite@latest apps/web -- --template react-ts
```

### 步骤 2: 安装基础依赖
```bash
cd apps/web
npm install

# 安装核心依赖
npm install axios @tanstack/react-query react-router-dom
```

### 步骤 3: 安装 Tailwind CSS
```bash
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
```

### 步骤 4: 配置 Tailwind CSS
- 编辑 `tailwind.config.js`，配置内容路径
- 编辑 `src/index.css`，添加 Tailwind 指令

### 步骤 5: 初始化 shadcn/ui
```bash
npx shadcn-ui@latest init
```

### 步骤 6: 安装 shadcn/ui 基础组件
```bash
npx shadcn-ui@latest add button
npx shadcn-ui@latest add card
npx shadcn-ui@latest add input
npx shadcn-ui@latest add label
npx shadcn-ui@latest add dialog
npx shadcn-ui@latest add toast
npx shadcn-ui@latest add table
npx shadcn-ui@latest add progress
npx shadcn-ui@latest add dropdown-menu
npx shadcn-ui@latest add avatar
npx shadcn-ui@latest add badge
npx shadcn-ui@latest add skeleton
```

### 步骤 7: 清理默认模板
- 删除 `src/App.css`
- 简化 `src/App.tsx`
- 简化 `src/main.tsx`
- 删除 `src/assets/react.svg`

### 步骤 8: 创建基础目录结构
```bash
mkdir -p src/components/ui
mkdir -p src/components/layout
mkdir -p src/hooks
mkdir -p src/api
mkdir -p src/types
mkdir -p src/lib
mkdir -p src/pages
```

### 步骤 9: 创建基础类型定义
- 创建 `src/types/index.ts`
- 定义 Device、User、Settings 等类型

### 步骤 10: 创建 API 客户端配置
- 创建 `src/api/client.ts`
- 配置 Axios 实例（baseURL、withCredentials 等）

### 步骤 11: 创建工具函数
- 创建 `src/lib/utils.ts`
- 导出 `cn` 函数（用于 class 合并）

### 步骤 12: 创建基础布局组件
- 创建 `src/components/layout/Header.tsx`
- 创建 `src/pages/LoginPage.tsx`

### 步骤 13: 配置 Vite 代理
- 编辑 `vite.config.ts`
- 配置 `/api` 代理到后端 `http://localhost:8080`

### 步骤 14: 验证项目
```bash
npm run dev
```
访问 `http://localhost:5173` 确认项目正常运行

## 验收标准
- ✅ React + TypeScript 项目成功创建
- ✅ Tailwind CSS 配置完成
- ✅ shadcn/ui 初始化成功并安装基础组件
- ✅ 目录结构符合要求
- ✅ 类型定义文件已创建
- ✅ API 客户端配置完成
- ✅ 开发服务器可以正常启动
- ✅ 代码无 TypeScript 类型错误

## 注意事项
1. 确保 Node.js 版本 >= 18
2. 确保在项目根目录 `d:\go\ping` 下执行
3. shadcn/ui 组件会安装到 `src/components/ui/` 目录
4. 所有组件和 Hooks 必须使用 TypeScript
5. 遵循现有代码风格和规范
