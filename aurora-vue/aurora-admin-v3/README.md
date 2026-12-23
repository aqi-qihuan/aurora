# Aurora Admin V3 - Vue 3 后台管理系统

[![Version](https://img.shields.io/badge/version-3.0.0--js-blue)](https://github.com/nicenkg/aurora)
[![Vue](https://img.shields.io/badge/Vue-3.5.34-brightgreen.svg)](https://vuejs.org/)
[![Vite](https://img.shields.io/badge/Vite-8.0.12-646CFF.svg)](https://vitejs.dev/)
[![Element Plus](https://img.shields.io/badge/Element%20Plus-2.14.0-409EFF.svg)](https://element-plus.org/)
[![License](https://img.shields.io/badge/license-MIT-green)](https://opensource.org/licenses/MIT)
[![Tests](https://img.shields.io/badge/tests-51%20passed-brightgreen)](https://github.com/nicenkg/aurora)

> 一个基于 Vue 3 + Vite 8 + Element Plus 的现代化博客后台管理系统，提供完整的文章管理、用户管理、权限控制等功能。

## ✨ 特性

- 🚀 **极速构建** - Vite 8.0.12 (Rolldown) 提供 60% 构建速度提升
- 📝 **Vue 3 Composition API** - 更好的逻辑复用和类型推断
- 🎨 **Element Plus** - Vue 3 官方 UI 组件库
- 🎯 **Pinia 状态管理** - Vue 3 官方推荐的状态管理方案
- 🔐 **动态路由** - 基于权限的动态路由系统
- 🛡️ **权限控制** - 完整的 RBAC 权限管理
- 🧪 **Vitest 测试** - 51 个单元测试全部通过
- 🌓 **极客风主题系统** - 完整的双主题设计系统，深色模式霓虹发光效果
- 🛡️ **安全防护** - DOMPurify XSS 防护，安全 HTML 渲染
- 📊 **ECharts 按需引入** - 减少 ~280KB 包体积
- 🎨 **代码分割优化** - Vite manualChunks 优化

## 🚀 快速开始

### 前置条件

- **Node.js** >= 26.14.0（推荐 v26.14.0，以 `package.json` `engines` 为准）
- **npm** >= 11.21.3
- **Git**
- **Aurora 后端服务**（需要 `aurora-go` 或 `aurora-springboot` 后端运行）

### 完整安装步骤

#### 1. 安装 Node.js（使用 nvm 管理版本 - 推荐）

```bash
# Windows 安装 nvm
# 下载并安装 nvm-windows: https://github.com/coreybutler/nvm-windows/releases

# 安装 Node.js v26.14.0
nvm install 26.14.0

# 切换到 v26.14.0
nvm use 26.14.0

# 验证版本
node -v  # v26.14.0
npm -v   # 对应版本
```

#### 2. 克隆项目

```bash
# 克隆主仓库
git clone https://github.com/nicenkg/aurora.git
cd aurora/aurora-vue/aurora-admin-v3
```

#### 3. 安装依赖

```bash
# 使用 npm 安装
npm install

# 或使用 pnpm (推荐)
pnpm install
```

**⚠️ 注意事项：**

项目使用 TypeScript，所有 `.js` 文件已迁移到 `.ts`，确保类型安全。

#### 4. 配置后端连接与代理

本项目 API 请求全部通过 **`src/utils/request.ts`** 发起（Axios 实例 `baseURL: '/api'`），使用**相对路径 `/api`**。源码中不读取 `VITE_AURORA_PATH`、`VITE_SITE_TITLE` 或 `VITE_API_BASE_URL` 环境变量，因此**无需创建 `.env.local` 来配置后端地址**。

开发联调切换后端地址的方法：

- 修改 `vite.config.ts` 中 `server.proxy['/api'].target`（仓库默认 `https://www.aqi125.cn`）。
- 本地启动 `aurora-go` 联调时改为 `'http://127.0.0.1:8080'`（保持 `changeOrigin: true`），保存后重启 `npm run dev`。
- 开发服务器端口在 `vite.config.ts` 中固定为 **`8080`**，启动后访问 **http://localhost:8080**。

#### 5. 启动后端服务

Aurora Admin 需要后端服务支持。你可以选择：

- **aurora-go** (推荐)：https://github.com/nicenkg/aurora-go
- **aurora-springboot**：https://github.com/nicenkg/aurora

按照后端项目的 README 启动服务。

**快速启动后端（以 aurora-go 为例）：**

```bash
# 克隆后端项目
git clone https://github.com/nicenkg/aurora-go.git
cd aurora-go

# 配置 config.yaml
# 启动服务
go run main.go
```

#### 6. 启动开发服务器

```bash
npm run dev
```

启动后访问: http://localhost:8080

## 📦 技术栈

### 核心框架
- **Vue 3.5.34** - 渐进式 JavaScript 框架
- **Vite 8.0.12** - 下一代前端构建工具（基于 Rolldown）
- **TypeScript 6.0.3** - 类型安全的 JavaScript 超集

### UI 组件
- **Element Plus 2.14.0** - Vue 3 组件库
- **@element-plus/icons-vue 2.3.2** - Element Plus 图标库

### 状态管理
- **Pinia 3.0.4** - Vue 3 官方状态管理
- **pinia-plugin-persistedstate 4.7.1** - 状态持久化插件

### 路由
- **Vue Router 5.0.7** - Vue 3 官方路由

### 数据可视化
- **ECharts 6.0.0** - 数据可视化图表库
- **vue-echarts 8.0.1** - ECharts Vue 3 封装

### 开发工具
- **Vitest 4.1.6** - 单元测试框架
- **@vitest/ui 4.1.6** - Vitest UI 界面
- **@vitest/coverage-v8 4.1.6** - 代码覆盖率（V8）
- **@vue/test-utils 2.4.6** - Vue 官方测试工具
- **jsdom 22.1.0** - DOM 模拟环境
- **Sass 1.71.1** - CSS 预处理器
- **Terser 5.46.1** - JavaScript 压缩工具
- **vite-plugin-compression 0.5.1** - Gzip 压缩插件

### 功能库
- **Axios 1.16.0** - HTTP 客户端
- **Day.js 1.11.10** - 日期处理库
- **DOMPurify 3.4.3** - HTML 消毒库（XSS 防护）
- **markdown-it 14.0.0** - Markdown 解析器
- **md-editor-v3 6.4.0** - Markdown 编辑器
- **Mermaid 10.8.0** - 图表生成库
- **image-conversion 2.1.1** - 图片压缩转换
- **nprogress 0.2.0** - 页面加载进度条
- **mitt 3.0.1** - 事件总线
- **vue-calendar-heatmap 0.8.4** - 日历热力图

## 🚀 使用指南

### 基础命令

以 `package.json` 中的真实 `scripts` 为准（Node `>=26.14.0`、npm `>=11.21.3`）：

| 命令 | 实际执行 | 说明 |
|:-----|:---------|:-----|
| `npm run dev` | `vite` | 启动开发服务器（http://localhost:8080） |
| `npm run build` | `vite build` | 生产构建，输出到 `dist/`（含 `vite-plugin-compression` 生成的 `.gz` 预压缩文件，不删原文件） |
| `npm run preview` | `vite preview` | 本地预览 `dist/` |
| `npm run test:run` | `vitest run` | 单次运行全部单元测试（当前 6 个文件、**51 项测试**） |
| `npm test` | `vitest` | 启动 Vitest 监听模式（开发时自动重跑） |
| `npm run test:ui` | `vitest --ui` | 打开 Vitest 可视化 UI |
| `npm run test:coverage` | `vitest run --coverage` | 运行测试并生成覆盖率报告（`@vitest/coverage-v8`） |

```bash
# 1. 安装依赖
npm ci

# 2. 运行单元测试（建议构建前通过）
npm run test:run

# 3. 生产构建
npm run build
```

### 实际使用示例

#### 1. 登录系统

```javascript
// 导入 axios 实例
import request from '@/utils/request'

// 用户登录
const login = async (username, password) => {
  try {
    const { data } = await request.post('/api/users/login', {
      username,
      password
    })
    // 保存 token
    sessionStorage.setItem('token', data.data.token)
    // 跳转到首页
    router.push('/home')
  } catch (error) {
    ElMessage.error(error.message)
  }
}
```

#### 2. 文章管理

```vue
<template>
  <div>
    <!-- 文章列表 -->
    <el-table :data="articleList">
      <el-table-column prop="title" label="标题" />
      <el-table-column prop="category" label="分类" />
      <el-table-column label="操作">
        <template #default="scope">
          <el-button @click="editArticle(scope.row.id)">编辑</el-button>
          <el-button type="danger" @click="deleteArticle(scope.row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    
    <!-- 分页 -->
    <el-pagination
      v-model:current-page="currentPage"
      :page-size="pageSize"
      :total="total"
      @current-change="handlePageChange"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getArticleList, deleteArticleById } from '@/api/article'

const articleList = ref([])
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)

// 获取文章列表
const fetchArticles = async () => {
  const { data } = await getArticleList({
    current: currentPage.value,
    size: pageSize.value
  })
  articleList.value = data.data.records
  total.value = data.data.total
}

// 编辑文章
const editArticle = (id) => {
  router.push(`/article/edit/${id}`)
}

// 删除文章
const deleteArticle = async (id) => {
  try {
    await ElMessageBox.confirm('确定删除这篇文章吗？', '提示', {
      type: 'warning'
    })
    await deleteArticleById(id)
    ElMessage.success('删除成功')
    fetchArticles()
  } catch (error) {
    // 用户取消删除
  }
}

onMounted(() => {
  fetchArticles()
})
</script>
```

#### 3. Markdown 编辑器

```vue
<template>
  <div>
    <md-editor-v3
      v-model="articleContent"
      :toolbars="toolbars"
      :footers="footers"
      @on-upload-img="handleUploadImg"
    />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import MdEditorV3 from 'md-editor-v3'
import 'md-editor-v3/lib/style.css'

const articleContent = ref('')

// 工具栏配置
const toolbars = [
  'bold',
  'underline',
  'italic',
  'strikethrough',
  '-',
  'title',
  'sub',
  'sup',
  'quote',
  'unorderedList',
  'orderedList',
  '-',
  'codeRow',
  'code',
  'link',
  'image',
  '-',
  'table',
  'mermaid',
  'katex',
  '-',
  'revoke',
  'next',
  'save'
]

// 图片上传
const handleUploadImg = async (files, callback) => {
  const form = new FormData()
  files.forEach(file => {
    form.append('file', file)
  })
  
  const { data } = await request.post('/api/upload', form)
  callback(data.data.urls)
}
</script>
```

#### 4. 数据统计图表

```vue
<template>
  <div>
    <vue-echarts :option="chartOption" style="height: 400px" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import VueEcharts from 'vue-echarts'
import { use } from 'echarts/core'
import { LineChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  GridComponent,
  LegendComponent
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

// 按需引入 ECharts 组件
use([
  LineChart,
  TitleComponent,
  TooltipComponent,
  GridComponent,
  LegendComponent,
  CanvasRenderer
])

const chartOption = ref({
  title: {
    text: '网站访问量趋势'
  },
  tooltip: {
    trigger: 'axis'
  },
  xAxis: {
    type: 'category',
    data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
  },
  yAxis: {
    type: 'value'
  },
  series: [
    {
      name: '访问量',
      type: 'line',
      data: [820, 932, 901, 1034, 1290, 1330, 1520]
    }
  ]
})

// 获取统计数据
const fetchStatistics = async () => {
  const { data } = await request.get('/api/admin/statistics')
  chartOption.value.series[0].data = data.data.visits
  chartOption.value.xAxis.data = data.data.dates
}
</script>
```

#### 5. 权限控制

```vue
<template>
  <div>
    <!-- 方式1: 使用 v-permission 指令 -->
    <el-button v-permission="['user:create']">新增用户</el-button>
    
    <!-- 方式2: 使用 AuthWrapper 组件 -->
    <AuthWrapper :permissions="['user:edit']">
      <el-button>编辑用户</el-button>
    </AuthWrapper>
    
    <!-- 方式3: 使用权限 Store -->
    <el-button 
      v-if="permissionStore.hasPermission('user:delete')" 
      type="danger"
    >
      删除用户
    </el-button>
  </div>
</template>

<script setup>
import { usePermissionStore } from '@/stores/permission'
import AuthWrapper from '@/components/AuthWrapper.vue'

const permissionStore = usePermissionStore()
</script>
```

#### 6. 主题切换与强调色设置

管理后台同时支持 **明暗模式切换**（`ThemeToggle` / `ThemeSettings` 抽屉）与 **全局强调色设置**（`ThemeSettings` 抽屉调色板）。

**通过组件使用**：

- `<ThemeSettings ref="..." v-model:visible="..." />`：主题设置抽屉（顶栏 `.theme-toggle` 按钮可打开），提供主题模式卡片（浅白色 / 极客风 / 跟随系统）、8 个预设强调色、动画开关/速度与布局开关。
- 顶栏的 `ThemeToggle.vue` / `ThemeSettings.vue` 均使用 CSS Token 着色。

**通过 Store 或工具函数控制**（以真实代码签名为准）：

```ts
import { useAppStore } from '@/stores/app'
import { applyAccentColor, resetAccentColor } from '@/utils/themeColor'

const appStore = useAppStore()

// 主题模式切换（appStore.toggleTheme() 不接受字符串参数；切换明暗模式请用 setThemeMode）
appStore.setThemeMode('dark')    // 极客深色
appStore.setThemeMode('light')   // 浅白浅色
appStore.setThemeMode('system')  // 跟随系统 prefers-color-scheme
appStore.toggleTheme()           // 翻转 isDark（基于当前 themeMode 对应的 currentTheme 计算属性）

// 读取当前解析后的明暗状态（getter 名是 currentTheme，不是 theme）
console.log(appStore.currentTheme) // 'light' | 'dark'

// 设置/恢复强调色（会同步 --primary、--el-color-primary、--primary-light、--primary-glow 等）
applyAccentColor('#8B5CF6')
resetAccentColor() // 移除内联覆盖，恢复 variables.css 默认 #3B82F6
```

**主题 DOM 与本地存储机制（写样式前必读）**：

- **明暗属性挂在 `document.documentElement`（`<html>`）上**：深色模式设置 `data-theme="dark"`；**浅色模式是 `removeAttribute('data-theme')`（即没有 `data-theme` 属性）**！因此：
  - 写浅色样式直接用 `:root` 变量或无 `[data-theme]` 前缀的基础规则，**不要写 `[data-theme="light"]` 选择器**（该选择器在浅色下永远不命中，曾导致浅色下表格 loading 遮罩仍是深色）。
  - 写深色覆盖用 `[data-theme="dark"] ...`。
- 主题模式持久化在 `localStorage`：`aurora-theme`、`aurora-theme-follow-system`（`App.vue` 与 `ThemeSettings.loadSettings` 恢复）。
- 强调色持久化在 `localStorage` 的 **`aurora-accent-color`**：`applyAccentColor` 负责把强调色同步写入 `--color-primary`、`--primary`、`--primary-hover`、`--el-color-primary`、`--primary-light`、`--primary-glow`、`--border-glow`、`--border-focus`；`stores/app.ts` 的 `applyThemeColor` 也复用该函数，保证与旧 store 逻辑同源（默认主色统一为 `#3B82F6`，不再是旧 EP 蓝 `#409EFF`）。`EP` 的 `light-3/5/7/8/9` 与 `dark-2` 色阶在 `variables.css` 中用 `color-mix` 基于 `--el-color-primary` 计算，因此改主色后按钮 hover 等色阶会自动跟随。

## 📁 项目结构

按当前真实目录整理的核心结构：

```
aurora-admin-v3/
├── index.html                    # Vite 入口 HTML
├── vite.config.ts                # Vite 8 配置（端口 8080、/api 代理、manualChunks、gzip 插件、scss additionalData）
├── vitest.config.* / vite.config.ts # Vitest 配置（见下方 Vitest 配置说明）
├── package.json                  # engines: node >=26.14.0, npm >=11.21.3；Vitest 4.1
└── src/
    ├── main.ts                   # 入口：注册 Pinia / Router / Element Plus(zhCn) / 自定义指令，单次引入 variables.css、components.css
    ├── App.vue                   # 根组件：恢复主题与强调色（applyAccentColor），按序引入 geek-animations.css 与 geek-admin.css（最后）
    ├── permission.ts             # 【核心】路由守卫 beforeEach、动态路由加载与 processMenuData、addStaticRoutes 静态兜底路由
    ├── assets/                   # 静态资源（图片等）
    ├── components/               # 公共组件（AuthWrapper、Crontab 目录、Editor.vue、GlobalSearch.vue、TagCloud.vue、ThemeSettings.vue、ThemeToggle.vue）
    ├── directives/               # 权限指令（permission.ts，指令如 v-permission）
    ├── layout/
    │   ├── index.vue             # 主布局（侧栏、顶栏 NavBar、.main-content > .fade-transform-box(padding 20px/移动 12px)）
    │   └── components/           # NavBar.vue（顶栏+标签栏+scrollActiveTabIntoView）、SideBar.vue（侧栏菜单与移动抽屉）
    ├── router/
    │   ├── index.ts              # 基础/白名单路由定义
    │   └── modules/              # 路由模块
    ├── stores/
    │   ├── index.ts              # Pinia 实例与持久化插件配置
    │   ├── app.ts                # 侧栏折叠、标签页 tabList、主题模式/themeColor（applyThemeColor 调用 themeColor.ts）、持久化 localStorage 'app'
    │   ├── user.ts               # 登录态、userInfo、userMenus；token 存 sessionStorage['token']，persist 到 sessionStorage 'user'
    │   ├── permission.ts         # 权限/菜单状态
    │   └── pageState.ts          # 分页页码记忆等页面状态
    ├── styles/                   # 全局样式层
    │   ├── variables.css         # 【核心】双主题 Token、别名补全、--radius-card、EP --el-color-* color-mix 色阶、变量重置
    │   ├── components.css        # 公共卡片/表格/弹窗基础类（.main-card、.stat-card、.elegant-dialog 等）
    │   ├── geek-animations.css   # 可选极客动画工具类（业务模板默认未使用）
    │   ├── geek-admin.css        # 【核心】桌面统一规范层（按钮/输入/表头/sticky 列/弹窗）+ 末尾移动端媒体查询（务必保持最后）
    │   └── element-plus.scss     # 旧的 Sass @forward 主题配置（当前组件不编译，见下方避坑说明）
    ├── utils/
    │   ├── request.ts            # Axios 封装（baseURL '/api'，Bearer token，统一错误弹窗）
    │   ├── themeColor.ts         # applyAccentColor / resetAccentColor / adjustColor（强调色单一真源）
    │   ├── responsive.ts         # useMediaQuery(query) 与 useIsMobile()（匹配 (max-width: 768px)）
    │   ├── auth.ts / logger.ts / imageUtils.ts / dateUtils.ts / chinaMap.ts
    ├── views/                    # 各业务页面（home、article、category、tag、comment、user、role、menu、resource、quartz、log、album、portfolio、link/talk、website、setting、login、about、error 等）
    └── App.vue / main.ts
```

## ⚙️ 配置

### Vite 配置

配置文件为 `vite.config.ts`（Vite 8.0.12）：

- **插件**：`@vitejs/plugin-vue`；`vite-plugin-compression`（gzip 算法，大于 10KB 的文件生成 `.gz` 旁路文件，`deleteOriginFile: false` 保留原始文件）。
- **开发服务器**：`port: 8080`、`host: true`、`cors: true`；`/api` 代理到 `server.proxy['/api'].target`（默认 `https://www.aqi125.cn`，本地联调改 `http://127.0.0.1:8080`）。
- **构建优化**：
  - `manualChunks` 拆分 `vue-core`、`element-plus`、`echarts`、`axios`、`utils`、`vendor`；产物路径分别为 `dist/assets/js/` 与 `dist/assets/css/`。
  - Terser 压缩，生产构建配置 `drop_console: true`、`drop_debugger: true`（本地排查线上问题时不要依赖 `console.log` 一定存在，业务日志使用 `src/utils/logger.ts`）。
  - `sourcemap: false`，`cssCodeSplit: true`。
- **关于 `element-plus.scss` 的特别注意（重要避坑）**：
  - `vite.config.ts` 的 `css.preprocessorOptions.scss.additionalData` 配置了 `` `@use "@/styles/element-plus.scss" as *;` ``，它**只对 `lang="scss"` 的样式块生效**。
  - 项目所有 SFC 的 `<style>` 均为纯 CSS（不带 `lang="scss"`），因此 `element-plus.scss`（含 `@forward 'element-plus/theme-chalk/src/common/var.scss' with (...)` 主题变量覆盖）**不会被编译**——Element Plus 的统一色板完全由 `src/styles/variables.css` 中的 `--el-color-*` CSS 变量控制。
  - **不要随便给 SFC 的 `<style>` 加上 `lang="scss"`**：一旦加上会触发 `additionalData` 注入 `element-plus.scss` 的旧 Sass 变量配置（其中写死了旧的 fill/border 色值与主题色），可能在按需路由 CSS 中重新覆盖全局 EP 变量。需要 SCSS 嵌套语法时请先评估该注入影响或改用纯 CSS。

### Vitest 配置

Vitest 4.1.6 配置位于 `vitest.config.ts`，支持：

- **jsdom** 环境模拟
- **@vitest/ui** 可视化界面
- **@vitest/coverage-v8** 代码覆盖率

```typescript
// vitest.config.ts 示例
export default defineConfig({
  test: {
    environment: 'jsdom',
    globals: true,
    coverage: {
      provider: 'v8',
      reporter: ['text', 'json', 'html'],
      thresholds: {
        lines: 60,
        functions: 60,
        branches: 50,
        statements: 60
      }
    }
  }
})
```

### TypeScript 配置

TypeScript 6.0.3 配置位于 `tsconfig.json`，支持：

- Vue 3 类型检查
- 严格模式
- 路径别名配置（`@/` 映射到 `src/`）

## 🎯 主要功能

### 1. 首页仪表盘

展示网站统计信息、访问趋势图表、系统信息等。

### 2. 文章管理

- 文章列表（支持分页、搜索、筛选）
- 文章编辑（Markdown 编辑器）
- 文章分类和标签管理
- 文章置顶和推荐

### 3. 评论管理

- 评论列表
- 评论审核
- 评论回复

### 4. 用户管理

- 用户列表
- 在线用户管理
- 用户角色分配
- 用户禁用/启用

### 5. 权限管理

- 角色管理
- 菜单权限
- 按钮权限
- 权限指令 `v-permission`
- 权限组件 `<AuthWrapper>`

### 6. 系统管理

- 菜单管理
- 资源管理
- 定时任务管理
- 日志管理（操作日志、异常日志）

### 7. 内容管理

- 相册管理
- 照片管理
- 友链管理
- 说说管理

### 8. 网站配置

- 网站信息配置
- 社交信息配置
- 其他设置

## 🔧 开发指南

### 添加新页面

1. 在 `src/views/<模块>/` 下创建 Vue 组件（使用 `<script setup>` + 纯 CSS `<style scoped>`）。
2. 让后端菜单表配置对应的前端组件路径（例如 `/src/views/xxx/Xxx.vue`），确保路径能被 `src/permission.ts` 中的 `modules`（显式 `import('@/views/...')` 映射表）匹配到——**新增页面时要把新视图加入 `src/permission.ts` 的 `modules` 字典**，否则动态路由无法解析组件而退回登录或 404。
3. 特殊不在常规后台菜单表内的页面（如文章编辑 `/articles/:id`、定时任务日志 `/quartz/log/...`、说说独立路由、相册内照片/回收站等）由 **`src/permission.ts` 的 `addStaticRoutes()`** 在登录后和刷新恢复菜单时注册；**修改路由守卫时务必保留 `addStaticRoutes()` 与通配符 `404` 的注册顺序**（先动态路由与静态路由，最后注册 `/:pathMatch(.*)*` 404 通配，避免刷新深链直接命中 404）。
4. 给菜单/按钮配置权限标识时沿用后端资源表（`t_resource`）与 `v-permission` 指令或 `AuthWrapper.vue` 包装。

### 添加 API 请求

- 本项目**没有 `src/api/` 目录**，也没有 API 模块自动导入。组件或 Store 中统一使用：

```ts
import request from '@/utils/request'

const { data } = await request.get('/admin/articles', { params: { current: 1, size: 10 } })
// data 是后端 ResultVO：{ code, flag, data, message }；列表数据在 data.data.records
```

- `request.ts` 请求拦截器自动读取 `sessionStorage.getItem('token')` 并设置 `Authorization: 'Bearer ' + token`；接口路径写 `/admin/...` 或 `/users/...`（自动拼到 `baseURL: '/api'` 后面），不要重复写 `/api`。
- 响应拦截器在 `data.code !== 20000 && data.code !== 200` 时弹出 `ElMessage.error(data.message)` 并原样返回响应（不会 reject，除了 HTTP 网络异常走 `error` 分支 reject）。业务判断仍建议检查 `data.flag`。
- 若接口返回 `401`（HTTP 401 或后端业务码 `code === 40001` 分支——当前后端统一返回 `code:0` + `flag:false` 并配合 HTTP 401 的情况请按实际后端鉴权中间件返回核对），注意 `request.ts` 检查的是 `data.code === 40001`（历史约定），普通业务失败 `code:0` 只弹 `message` 不强制跳登录；跳登录由路由守卫的 `hasToken` 和 Session 校验兜底。

### 状态管理

- Store 文件位于 `src/stores/`：`user.ts`（登录信息、菜单、登出清理 token 与 tab 状态）、`app.ts`（侧栏折叠 `collapse`/`sidebarOpen`、`tabList`、`themeMode`/`themeColor` 等，开启 `persist` 到 `localStorage` 键 `app`）、`permission.ts`、`pageState.ts`。组件中显式 `import { useUserStore } from '@/stores/user'` 使用。
- `stores/app.ts` 的 `tabList` 与标签页关闭操作与 `NavBar.vue` 联动；顶栏标签横向滚动定位由 `NavBar.vue` 的 `scrollActiveTabIntoView` 实现（移动端标签自动居中可见，修改 NavBar 逻辑时请保留）。

### 代码规范

- 使用 Composition API (`<script setup>`)
- 代码风格保持与现有文件一致（项目未配置独立的 `npm run lint` 脚本，以构建 `npm run build` 与测试 `npm run test:run` 为质量门禁）
- 组件命名使用 PascalCase
- 变量和函数使用 camelCase
- 常量使用 UPPER_SNAKE_CASE
- 提交信息遵循 Conventional Commits 规范

### Git 提交规范

遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Type 类型：**

- `feat`: 新功能
- `fix`: 修复 Bug
- `docs`: 文档更新
- `style`: 代码格式（不影响代码运行的变动）
- `refactor`: 重构（既不是新功能也不是修复 Bug）
- `perf`: 性能优化
- `test`: 测试相关
- `chore`: 构建过程或辅助工具的变动
- `ci`: CI 配置文件和脚本的变动

**示例：**

```bash
feat(article): 添加文章目录功能

- 集成 tocbot 生成文章目录
- 添加目录样式
- 优化移动端目录显示

Closes #123
```

## 🎨 主题设计系统与样式规范（2026-12 统一收敛后）

后台采用 **Aurora Console Tech** 规范：科技蓝主色 + 克制的青色微光点缀，统一圆角、高度、阴影与排版阶梯。改样式优先在全局层统一，不要在业务页写新的异色硬编码。

### 1. 样式加载顺序（严格保持）

- **`src/main.ts`**（按顺序）：
  1. `element-plus/dist/index.css`（EP 原生样式先加载）
  2. `./styles/variables.css`（双主题 Token 与 EP `--el-color-*` 色板）
  3. `./styles/components.css`（公共组件基础类）
- **`src/App.vue` 全局 `<style>`**（非 scoped，按顺序）：
  1. `./styles/geek-animations.css`（可选动画类）
  2. `./styles/geek-admin.css`（**最后加载的统一桌面规范层**；文件末尾是 `@media (max-width: 768px)` 与 `@media (max-width: 480px)` 移动端规则）

> `variables.css` 与 `components.css` **只准在 `main.ts` 引入一次**（此前曾在 `App.vue` 重复 import 导致产物翻倍、`!important` 重复）。`App.vue` 的 `<style>` 不要再写 `margin/padding` 之外的新全局污染规则。

### 2. 核心 Token 速查（`src/styles/variables.css`）

| 类别 | 变量名 | 浅色值 | 深色值（`[data-theme="dark"]`） |
|:-----|:-------|:-------|:-------------------------------|
| 主色 | `--primary` / `--primary-hover` | `#3B82F6` / `#2563EB` | `#3B82F6` / `#60A5FA`（强调色自定义时同步覆盖） |
| 主色浅底 / 光晕 | `--primary-light` / `--primary-glow` | `rgba(59,130,246,0.08)` / `0.15` | `0.1` / `0.3`（强调色自定义时按比例同步） |
| 主渐变 | `--gradient-primary` | `135deg, #3B82F6 → #4F46E5` | `135deg, #2563EB → #0EA5E9` |
| 表面层级 | `--bg-deep`（页面画布） | `#F4F6FA` | `#0F172A` |
| | `--bg-base` / `--bg-card` | `#FFFFFF`（卡片/侧栏/顶栏） | `#1B2336` |
| | `--bg-elevated`（弹窗/下拉/统计卡浮层） | `#FFFFFF` | `#272F42` |
| | `--bg-surface`（表头/次表面） | `#F8FAFC` | `#222C42` |
| | `--bg-hover` | `#F1F5F9` | `#2B3650` |
| 文字层级 | `--text-primary` / `--text-secondary` / `--text-muted` | `#1E293B` / `#64748B` / `#94A3B8` | `#F8FAFC` / `#94A3B8` / `#64748B` |
| 边框 | `--border-default` / `--border-light` / `--border-glow` | `#E2E8F0` / `#E9EEF5` / `rgba(59,130,246,0.3)` | `#475569` / `#334155` / `rgba(59,130,246,0.5)` |
| 功能色 | `--success` / `--warning` / `--danger` / `--info` | `#10B981` / `#F59E0B` / `#EF4444` / `#6366F1` | `#22C55E` / `#F59E0B` / `#EF4444` / `#6366F1`（暗色 success 另为 `#22C55E`） |
| 圆角 | `--radius-sm/md/lg/xl`、`--radius-card` | `4 / 8 / 12 / 16px`；**`--radius-card: 14px`**（主卡片） | 同左（弹窗统一 `16px`、控件 `8px`） |
| 输入高度 | `--form-input-height` | `40px` | 继承 40px |

**已补齐的兼容性别名（业务页可直接用）**：`--bg-card`、`--bg-body`、`--bg-secondary`、`--border-color`、`--border-hover`、`--text-tertiary`，以及 `--color-primary`、`--color-primary-light`、`--color-border` 等 `--color-*` 别名。新增公共变量时优先同时给官方名和别名赋值，避免再出现未定义变量回退到旧灰色。

**Element Plus 色板联动**：`variables.css` 的 `:root` 与 `[data-theme="dark"]` 中为 `primary/success/warning/danger/error/info` 写了 `--el-color-*` 及 `light-3/5/7/8/9`、`dark-2`（用 `color-mix` 基于 `var(--el-color-primary)` 等计算）。所以只要改 `--primary` 或调用 `applyAccentColor` 改变 `--el-color-primary`，EP 按钮、分页、Tabs、Radio/Checkbox、日期选中等全部跟着变色，**不需要也不应该写死 `#409EFF` 或覆盖 `--el-color-primary` 为固定 hex 的内联样式**。开关颜色通过 CSS（如 `.el-switch` 或 `--el-switch-on-color`）控制，**不要用已废弃的 `active-color` 属性**。

### 3. 组件视觉标准

- **按钮**：桌面 `.el-button` 高 `38px`、圆角 `8px`、`padding: 0 16px`、字重 `500`；`--small` `28px`；`is-link`/`is-text` 高度自适应；主按钮为纯色 `var(--primary)` + 轻阴影，不做蓝紫/青紫渐变。登录页主按钮保留品牌页 `46px` 高度。
- **输入/选择框**：`.el-input__wrapper` / `.el-select__wrapper` / `.el-textarea__inner` 高（`min-height`）`40px`、圆角 `8px`、底色 `var(--bg-elevated)`、`box-shadow: 0 0 0 1px var(--border-default) inset`；focus 为 `0 0 0 1px var(--primary) inset, 0 0 0 3px var(--primary-glow)`（不要再用 border 叠加 box-shadow:none 的写法抵消 focus 光晕）。表单 label `13px/500` 使用 `--text-secondary`。
- **表格**：
  - 表头背景 `var(--bg-surface)`、文字 `var(--text-secondary)`、`13px/600`、`letter-spacing: 0.02em`、**`border-bottom: 1px solid var(--border-light) !important`**（禁止 2px 青色边、禁止 `text-transform: uppercase` 和大字距拉伸中文）；`.cell` 使用 `word-break: normal; overflow-wrap: break-word` 避免英文分类名被拦腰截断。
  - 斑马纹使用不透明的 `var(--bg-surface)`；行 hover 用 `var(--primary-light)`。
  - **固定列（sticky）背景必须不透明**：`td.el-table-fixed-column--right/left` 统一 `var(--bg-base) !important`（斑马纹行为 `var(--bg-surface)`），sticky 单元格 hover 用 `color-mix(in srgb, var(--primary) 10%, var(--bg-base))` 不透明色；表头固定列用 `var(--bg-surface)`。**严禁给 `.el-table td` 设 `background: transparent !important`**——那会让底层被 `fixed="right"` 盖住的列文字/开关透过固定列显示出来（已踩坑修复）。
- **统计卡 `.stat-card`**：背景 `var(--bg-elevated)`、圆角 `var(--radius-card)`（14px）、padding `20px`、`1px solid var(--border-light)`、阴影 `var(--shadow-sm)`；hover 统一 `translateY(-2px)` + `var(--shadow-md)`。顶部 3px 渐变伪元素顶条只保留给 `.geek-stat-card::before`，业务 `.stat-card::before` 必须是 `none`。图标容器 `.stat-icon` 统一 `48×48`、圆角 `12px`、22px 图标，配低饱和语义 tint 底 + 语义色图标（`.primary/.success/.warning/.danger/.info/.purple` 已在页面层统一为 Token tint，深浅共用一套变量，无需再写深色覆盖块）；数值 `.stat-value` `26px/700/1.2`，标签 `.stat-label` `12px` `--text-secondary`。
- **统计行 `.stats-row`**：`gap: 16px`、`margin-bottom: 20px`（列数按各页 `repeat(3|4, ...)` 及各自移动端 `1fr`/`repeat(2,1fr)` 媒体查询保留）。
- **卡片留白与外边距**：`.fade-transform-box` 已提供外层留白（桌面 `padding: 20px`，移动 `12px`）；页面根节点和 `.main-card` **不要再加左右 margin 或 `padding: 4px`**。`.main-card` 统一 `margin: 0 0 20px`（移动端 `0 0 16px`）、圆角 `var(--radius-card)`、`border: 1px solid var(--border-light)`，卡片体 `.main-card :deep(.el-card__body)` 桌面 `padding: 20px`，`.toolbar` 底部间距 `16px`。

### 4. 弹窗规范与命名（Element Plus 2.14）

`class` 透传到 `el-dialog` 根节点（`.el-dialog` 元素本身携带该 class），因此**选择器要写 `.el-dialog.类名`（同一元素），不要写 `.类名 .el-dialog`（后代）**。同时 `custom-class` prop 已被移除，全部写 `class`：

| 弹窗类别 | class | 适用结构 | 全局规范（桌面） |
|:---------|:------|:---------|:-----------------|
| 自定义图标确认/表单 | `modern-dialog` | 隐藏原生 header（`:show-close="false"`），body 内 `.dialog-icon-wrapper` + `.dialog-content` + `#footer` | 原生 header `display:none`；body `padding: 24px`；图标容器 `56×56`、圆角 `14px`、`margin: 0 auto 16px`、浅 Token 底色；`.dialog-content h3` `18px/600`；footer `padding: 0 24px 24px` 无边框线、按钮居中、按钮高 `38px` |
| 自定义头部表单/确认 | `elegant-dialog`（及 User/Online/TalkList 头部行） | 使用 `#header` 插槽（`.dialog-title-container`：40px 小图标 + `.dialog-title-text`），或 `Article.vue` 的特殊结构 | 通用 `.elegant-dialog` header `16px 20px` + 底线、body `20px 24px`、footer `14px 20px` 顶线；头部行图标 `.dialog-icon-wrapper` 在 User/Online/TalkList 局部设为 `40×40` `margin: 0`（避免 `margin: auto` 推偏标题文字） |
| 无标题确认弹窗 | `delete-dialog` | 标题在 body 的 `.delete-confirm` 内，原生 header 只有关闭按钮 | 全局 `.el-dialog.delete-dialog .el-dialog__header` 折叠为 `height:0; padding:0; border:none`（右上角绝对定位关闭按钮 `.el-dialog__headerbtn` 仍然保留可点） |
| 发布文章弹窗 | `elegant-dialog article-form-dialog` | `Article.vue` 标题写在 body 的 `.dialog-title-container` | 全局 `.el-dialog.article-form-dialog` 折叠空原生 header，保留右上角关闭按钮 |

移动端全局弹窗保护（位于 `geek-admin.css` 末尾媒体查询内）：

- `.el-dialog`：`--el-dialog-width: calc(100vw - 24px) !important; width: calc(100vw - 24px) !important; max-width: calc(100vw - 24px) !important;`（覆盖 EP 行内 `--el-dialog-width`）。
- `.el-dialog__header` / `.el-dialog__body` / `.el-dialog__footer` 内边距带 `!important`（`16px` 等），防止各页 scoped 的桌面 `padding: 24px/32px`（带 `data-v` 高优先级）在手机上胜出导致挤压。
- `.modern-dialog` 在移动端仍隐藏 header，footer 无顶线且底部按钮居中。

### 5. Vue 3 与 scoped 样式硬约束

1. **必须写 `:deep()`，严禁写 `::deep()`**：`::deep` 不会被 Vue 编译而原样输出为 `[data-v-x]::deep(...)`，浏览器按非法伪元素丢弃整条规则。本项目曾因此丢失侧栏与面包屑 23 条样式。
2. **注意 scoped `:deep` 的特异度**：`.foo :deep(.el-dialog__body)` 编译为 `.foo[data-v-hash] .el-dialog__body`（特异度高于全局 `.el-dialog__body`）。因此 `geek-admin.css` 的全局桌面规则用于统一基础基准，需要各页一致的属性应同步清理页面 scoped 中的旧重复覆盖块；移动端差异由页面内 `@media` 或文件末尾带 `!important` 的移动端规则兜底。
3. 所有颜色、边框、阴影优先引用 `var(--*)` Token，禁止新引入 `#00D4FF`、`rgba(0,212,255,...)` 亮青色、`#1a73e8` Google 蓝、`#667eea→#764ba2` 紫渐变等旧杂色（少量语义图表色如 ECharts 饼图色板除外——**注意 ECharts 在 Canvas 中绘制颜色不能识别 `var(--...)` 字符串，JS 配置对象里必须给具体 hex 色值**，只有 DOM CSS 才支持 `var()`）。

---

## 📱 移动端适配与防横向溢出规范（已全量落地）

### 1. `useIsMobile` 与断点统一

- `src/utils/responsive.ts` 导出 `useMediaQuery(query)` 与 **`useIsMobile()`**，后者就是 `useMediaQuery('(max-width: 768px)')`（基于 `matchMedia` 实时监听并在组件卸载时移除监听）。
- **JS 与 CSS 断点必须统一为 `<= 768px`**：页面里隐藏列的 `v-if="!isMobile"` 和 `@media (max-width: 768px)` 的 CSS 必须一致。曾出现 JS `< 768` 而 CSS `<= 768` 的偏差，导致 768px 宽度时 CSS 进入移动布局而抽屉判断不生效。

### 2. 列表页列裁剪与操作按钮（保护现有成果）

- 各列表页在 `<el-table-column>` 上对次要列使用 **`v-if="!isMobile"`** 做裁剪（保留复选框、主名称/标题、核心状态与操作列；当前全项目共 56 处 `v-if="!isMobile"`）。新增列表页沿用同一模式，不要只靠外层 `overflow-x: auto` 让用户在手机上狂滑横向滚动条。
- **操作按钮移动端尺寸铁律**：`.el-table .action-btn` 在 `geek-admin.css` 末尾移动端媒体查询中固定为：

```css
.el-table .action-btn {
  width: 32px !important;
  height: 32px !important;
  flex-shrink: 0;
  font-size: 14px;
}
```

  同时 `.action-btns` 在移动端 `gap: 4px !important`、允许按设计换行（如定时任务 4 个按钮 2×2 排列属于设计预期，单个按钮本身必须保持 `32×32`）。**注意 `flex-shrink: 0` 不能删**：删掉后 flex 会把 32px 按钮压成 23–29px 并换行错位。
- 调整桌面按钮高度或 padding 时：桌面规则放在文件前部普通选择器，**不要给通用 `.el-button` 加 `height: 38px !important`**——否则会压过移动端的 `32px !important` 表格按钮规则。利用 CSS `min-height` 与 `height` 不同属性的特性（移动端 `min-height: 40px` 自动生效为 40px，而表格按钮的 `32px !important` 依然胜出）最安全。
- 操作列 `width` 需按“单元格左右 padding + 按钮总宽 + gap”预留；少列裁剪后注意弹性布局不要挤压操作列导致按钮越界到相邻单元格。

### 3. 移动端其他已内置的全局规则

- 顶栏抽屉式侧栏：`SideBar.vue` 在 `max-width: 768px` 下通过 `transform: translateX(-100%)` 隐藏，`.mobile-visible` 打开为 `translateX(0)`、宽 `280px !important`、`max-width: 85vw`；头部含 `.mobile-close-btn` 关闭按钮；菜单项高度 `46px`（侧栏桌面为 `44px`）。打开/关闭逻辑由 `layout/index.vue` 控制。
- 顶栏标签栏：`.tabs-view-item` 与 `.tabs-view-item-active` 移动端统一 `36px` 高（桌面均为 `32px`），外层 `.tabs-view-container` 移动端 `44px`；切换标签时 `scrollActiveTabIntoView` 让激活标签自动滚入可视区。
- 分页：`.pagination-container` 与 `.el-pagination` 移动端 `flex-wrap: wrap` 居中；`.el-pager li` 移动端最小 `34px`；`max-width: 480px` 下隐藏跳转输入框 `.el-pagination__jump` 防挤压。
- 编辑器工具栏：移动端 `.md-editor-toolbar-wrapper` `overflow-x: visible`、`.md-editor-toolbar` `flex-wrap: wrap`，避免工具条单独横向滚动。
- `ThemeSettings.vue` 移动端抽屉尺寸 `85%`，关闭按钮与色板 `.color-item` 在移动端 `44×44` 触控尺寸。

---

## 🔐 登录鉴权、菜单加载与数据统计约定

### 1. 登录、Token 与 Pinia 持久化

- 登录接口：`POST /api/users/login`（`Login.vue` 用 `URLSearchParams` 以 `application/x-www-form-urlencoded` 提交 `username` 与 `password`）。成功返回 `data.flag === true` 与 `data.data.token`（JWT）、`data.data` 用户信息字段（`id`、`username`、`nickname`、`avatar` 等，`token` 在 `data` 根上，不是 `accessToken`）。
- `userStore.login(user)`：把 `user.token` 写入 `sessionStorage.setItem('token', ...)`，并设置 `userInfo` ref。
- Pinia 持久化配置（`stores/user.ts`）：使用 `sessionStorage`，持久化键名为 store id `'user'`，`paths: ['userInfo', 'userMenus']`。因此刷新页面后 sessionStorage 中同时存在 `'token'` 和 `'user'`（含 `userInfo` 与 `userMenus`）。
- 登出（`userStore.logout`）：清空 `userInfo`/`userMenus`、`sessionStorage.removeItem('token')`、调用 `appStore.resetAppState()` 并跳转 `/login`。注意 `appStore.resetAppState()` 只重置 Pinia 状态，若需清理持久化的 localStorage `'app'` 请注意一并检查。

### 2. 动态路由与刷新恢复（`src/permission.ts`）

- 路由守卫读取 `userStore.token`（即 `userInfo.token` 计算属性——Pinia 从 sessionStorage 恢复 `userInfo` 后即可取得 token；注意 `request.ts` 直接读 sessionStorage `'token'`）。
- 动态路由来自后端返回的 `menus`（登录时若返回则存 `userStore.saveUserMenus`，否则首次进入通过 `loadDynamicRoutes(userStore)` 拉取）。
- 守卫分支：
  - `!dynamicRoutesLoaded && hasMenus`（典型刷新场景）：用 sessionStorage 里的 `userMenus` 通过 `processMenuData` 重新 `router.addRoute`，**紧接着调用 `addStaticRoutes()` 注册静态特殊路由，最后才 `router.addRoute` 注册 `/:pathMatch(.*)*` 404 通配**，再 `next({ ...to, replace: true })` 重导航——所以刷新 `/article-list` 或编辑页深链不会掉进 404。
  - 开发/测试模拟路由跳转时，不要用裸 `history.pushState`（缺少 Vue Router 内部 state 不会触发 Vue Router 导航），应点击页面真实 `<router-link>`/菜单，或调用 Vue 应用实例的 `router.push(...)`。

### 3. 全量统计数字 `statusCounts` 的使用

- 后台文章列表 `GET /api/admin/articles` 返回 `data.statusCounts = { public, private, draft }`（全量未删除文章按状态分组，不受当前页码和筛选影响）。
- 后台评论列表 `GET /api/admin/comments` 返回 `data.statusCounts = { approved, pending }`。
- `ArticleList.vue` 与 `Comment.vue` 的顶部统计卡应消费后端返回的 `statusCounts`（在 `fetchData` 更新响应时保存到 `statusCounts` ref），**不要**用当前页的 `records.filter(...)` 计算状态总数（否则切分页时统计数字会乱跳）。后端在部分筛选下 `statusCounts` 仍返回全量口径（代码实现在 `service` 中固定按全量分组统计）。

## 🤝 贡献指南

我们欢迎任何形式的贡献！

### 贡献流程

1. **Fork 本仓库**

   ```bash
   # 点击 GitHub 右上角的 Fork 按钮
   ```

2. **创建特性分支**

   ```bash
   git checkout -b feature/amazing-feature
   ```

3. **提交更改**

   ```bash
   git commit -m 'feat: add some amazing feature'
   ```

4. **推送到分支**

   ```bash
   git push origin feature/amazing-feature
   ```

5. **提交 Pull Request**

   访问 GitHub 项目页面，点击 "New Pull Request"

### Issue 报告

发现 Bug 或有新功能建议？请创建 Issue：

1. 访问 GitHub 项目页面
2. 点击 "Issues" 标签
3. 点击 "New Issue"
4. 选择合适的模板（Bug report / Feature request）
5. 填写详细信息

**Bug 报告应包括：**

- 问题描述
- 复现步骤
- 预期行为
- 实际行为
- 截图（如果有）
- 环境信息（浏览器、操作系统等）

### 开发环境设置

1. **安装依赖**

   ```bash
   npm install
   ```

2. **启动开发服务器**

   ```bash
   npm run dev
   # 访问 http://localhost:8080
   ```

3. **运行测试**

   ```bash
   # 运行所有测试
   npm run test:run
   
   # 监听模式
   npm test
   
   # UI 界面
   npm run test:ui
   
   # 生成覆盖率报告
   npm run test:coverage
   ```

4. **构建生产版本**

   ```bash
   npm run build
   ```

5. **类型检查**

   ```bash
   vue-tsc --noEmit
   ```

### 测试指南

项目包含 51 个单元测试，全部通过：

- **工具函数测试** - `tests/utils/`
- **组件测试** - `tests/components/`
- **Store 测试** - `tests/stores/`
- **API 测试** - `tests/api/`

**编写测试：**

```typescript
// tests/utils/example.test.ts
import { describe, expect, it } from 'vitest'
import { formatDate } from '@/utils/date'

describe('formatDate', () => {
  it('should format date correctly', () => {
    const date = new Date('2026-05-13')
    expect(formatDate(date)).toBe('2026-05-13')
  })
})
```

### 测试报告

#### 测试统计

```
 Test Files  6 passed (6)
      Tests  51 passed (51)
   Duration  ~1.5s
```

#### 测试覆盖

| 模块 | 测试文件 | 测试数量 | 状态 |
|------|---------|---------|------|
| 基础测试 | basic.test.ts | 4 | ✅ |
| 环境验证 | vitest.test.ts | 10 | ✅ |
| 工具函数 | utils/utils.test.ts | 9 | ✅ |
| 组件测试 | components/Button.test.ts | 9 | ✅ |
| Store 测试 | stores/user.test.ts | 11 | ✅ |
| API 测试 | api/request.test.ts | 8 | ✅ |

> 合计 **4 + 10 + 9 + 9 + 11 + 8 = 51**（旧表把 `Button.test.ts` 误写为 10 导致合计对不上，已修正）。运行环境为 Node 26（Vitest 4.1.6）；测试运行时 Node 会打印关于未提供 `--localstorage-file` 的 ExperimentalWarning，属 Node 26 内置 `localStorage` 提示，不影响测试结果。

### 文档贡献

文档是项目的重要组成部分！

- 修复文档错误
- 添加使用示例
- 更新 API 文档
- 添加代码注释

### 社区行为准则

请尊重其他贡献者，保持友好和专业的交流氛围。

## 📝 更新日志

查看 [升级评估最终报告-2026-05-13.md](./升级评估最终报告-2026-05-13.md) 了解详细的版本升级记录。

### 最新版本

- **2026-12 移动端适配、全链路修复与视觉 Token 统一上线**（Node 26.14.0 基线）：
  - 移动端适配：新增 `useIsMobile` 列裁剪（`v-if="!isMobile"`）消除各子菜单表格横向滑动；统一 `32×32` 不压缩表格按钮；弹窗 `--el-dialog-width` 与宽度移动端限制 `calc(100vw - 24px)`；分页与 `md-editor` 工具栏移动端换行；侧栏抽屉 768px 断点 JS/CSS 对齐、新增 `.mobile-close-btn`；顶栏激活标签自动滚入视图；`Website` 7 个上传组件显式传 `:data` 类型。
  - 数据与状态修复：文章/评论统计卡改用后端全量 `statusCounts`（不再按当前页计算）；评论、在线用户等接口修复同步受益；`statusCounts` 定义见根目录 API 文档。
  - 设计系统 Token 统一：`main.ts`/`App.vue` 去重样式引入；`variables.css` 补齐别名与 EP `--el-color-*` `color-mix` 色板、统一 `--gradient-primary` 与表面层级（`--bg-deep` 画布 → `--bg-base` 卡片 → `--bg-surface` 表头）；主色统一为 `#3B82F6` 并接入 `src/utils/themeColor.ts` 同步强调色设置与恢复；`stores/app.ts` 默认色改为 `#3B82F6` 并复用 `applyAccentColor`。
  - 组件规范统一：按钮（桌面 38px/8px 圆角、主色纯色）、输入框（40px/8px、focus `--primary-glow`）、表头（13px/600、1px 底线）、sticky 固定列不透明底色（防下层透出重叠）、`.stat-card` 统一规格与柔和 tint 图标、`.main-card` 消除双重留白；弹窗统一 16px 圆角并修复 4 处 `custom-class` 失效；修复 `SideBar`/`NavBar` 23 处 `::deep` 未编译问题。
  - 页面细节收敛：仪表盘消除双内边距与柔和统计图标；登录页去掉琥珀与三色霓虹撞色、统一品牌渐变；侧栏去流动渐变与霓虹发光、顶栏标签激活/非激活统一 32px 等高；替换 `Setting` 等页面旧 Google 蓝/紫杂色为 Token。
- **Vite 8.0.12** - 升级到 Vite 8 (Rolldown)，构建速度提升 60%
- **Vue 3.5.34** - 最新稳定版 Vue 3
- **Element Plus 2.14.0** - 最新 UI 组件库
- **TypeScript 6.0.3** - 最新 TypeScript 版本
- **依赖全面升级** - 所有依赖升级到最新版本

### 迁移记录

#### 从 Vue 2 到 Vue 3

##### 已完成迁移

**页面组件（28个，全部完成）**：
- ✅ Home.vue - 首页仪表盘
- ✅ Category.vue - 分类管理
- ✅ Tag.vue - 标签管理
- ✅ Article.vue - 文章管理
- ✅ ArticleList.vue - 文章列表
- ✅ ArticleEdit.vue - 文章编辑
- ✅ Comment.vue - 评论管理
- ✅ Album.vue - 相册管理
- ✅ Delete.vue - 回收站
- ✅ Photo.vue - 照片管理
- ✅ Resource.vue - 资源管理
- ✅ Website.vue - 网站配置
- ✅ FriendLink.vue - 友链管理
- ✅ User.vue - 用户管理
- ✅ Online.vue - 在线用户
- ✅ Role.vue - 角色管理
- ✅ Menu.vue - 菜单管理
- ✅ Quartz.vue - 定时任务
- ✅ Setting.vue - 个人设置
- ✅ Talk.vue - 发布说说
- ✅ TalkList.vue - 说说列表
- ✅ About.vue - 关于页面
- ✅ Login.vue - 登录页面
- ✅ 403.vue / 404.vue - 错误页面
- ✅ ExceptionLog.vue - 异常日志
- ✅ OperationLog.vue - 操作日志
- ✅ QuartzLog.vue - 调度日志

**布局组件（3个）**：
- ✅ index.vue - 主布局
- ✅ NavBar.vue - 导航栏
- ✅ SideBar.vue - 侧边栏

**核心组件（4个）**：
- ✅ Editor.vue - 富文本编辑器
- ✅ GlobalSearch.vue - 全局搜索
- ✅ ThemeSettings.vue - 主题设置
- ✅ ThemeToggle.vue - 主题切换

**Crontab 组件（9个）**：
- ✅ index.vue - 主组件
- ✅ second.vue - 秒配置
- ✅ min.vue - 分钟配置
- ✅ hour.vue - 小时配置
- ✅ day.vue - 日配置
- ✅ month.vue - 月配置
- ✅ week.vue - 周配置
- ✅ year.vue - 年配置
- ✅ result.vue - 结果展示

**JS → TS 迁移（18个文件）**：
- ✅ `src/stores/*.js` → `*.ts` (3个)
- ✅ `src/main.js` → `main.ts`
- ✅ `src/permission.js` → `permission.ts`
- ✅ `src/router/index.js` → `index.ts`
- ✅ `src/directives/permission.js` → `permission.ts`
- ✅ `src/router/modules/dynamicRoutes.js` → `dynamicRoutes.ts`
- ✅ `vitest.config.js` → `vitest.config.ts`
- ✅ `src/assets/js/china.js` → 删除（ replaced by `chinaMap.ts`）
- ✅ `tests/*.js` (6个) → `*.ts`

##### 迁移改进

- 📉 代码量减少约 15%
- 🚀 性能提升 20-30%
- 🎯 类型推断更好
- 🔄 逻辑复用更方便

## 🔧 故障排查

### Node.js 版本问题

**问题**: `npm install` 或 `npm run dev` 失败，报错版本不兼容。

**解决方案**:
```bash
# 检查 Node.js 版本
node -v

# 如果版本低于 26.14.0，使用 nvm 安装推荐版本（engines 要求 >=26.14.0）
nvm install 26.14.0
nvm use 26.14.0
```

### 依赖安装失败

**问题**: `npm install` 报错 `ETIMEOUT` 或 `ENETUNREACH`。

**解决方案**:
```bash
# 使用国内镜像
npm install --registry=https://registry.npmmirror.com

# 或使用 pnpm
pnpm install
```

### 后端 API 连接失败

**问题**: 页面接口报错、网络超时或返回 401/403。

**排查步骤**:
1. 确认后端服务健康：`curl http://127.0.0.1:8080/health`（或线上 `https://www.aqi125.cn/api/website/config`）。
2. 检查 `vite.config.ts` 中 `server.proxy['/api'].target` 指向的后端地址是否正确，修改后是否重启了 `npm run dev`（前端不使用 `VITE_AURORA_PATH` 环境变量）。
3. 浏览器 DevTools Network 面板查看 `/api/...` 请求：请求 URL 应为 `/api/admin/...` 而非重复的 `/api/api/...`；请求头是否带上了 `Authorization: Bearer <token>`（可在 Console 执行 `sessionStorage.getItem('token')` 检查 token 是否存在）。
4. 若返回 `flag: false`，读取响应体中的 `message`（后端参数错误会返回 `"请求参数格式错误，请检查输入"`，重名返回 `"分类名已存在"` / `"标签名已存在"`，重复点赞返回 `"已经点赞过"`）。若是 401/403，检查登录是否过期、账号是否具备后台角色（`admin`）或对应接口资源权限。
5. 若提示跨域（直接跨域请求非 `/api` 代理地址时），确认来源域名在后端 `internal/middleware/cors.go` 白名单内；日常通过同源 `/api` 代理不会触发跨域。

### TypeScript 类型错误

**问题**: 运行 `npm run build` 时 TypeScript 类型检查失败。

**解决方案**:
```bash
# 查看具体错误
npx vue-tsc --noEmit

# 临时跳过类型检查（不推荐）
# 修改 vite.config.ts，设置 ignoreBuildErrors: true
```

### 权限控制不工作

**问题**: 使用 `v-permission` 指令或 `AuthWrapper` 组件后，权限控制不生效。

**解决方案**:
1. 检查用户是否登录（有有效的 JWT token）
2. 检查用户角色是否包含对应的权限
3. 检查后端返回的权限列表是否正确
4. 查看浏览器控制台是否有错误信息

```vue
<script setup>
import { usePermissionStore } from '@/stores/permission'

const permissionStore = usePermissionStore()
console.log(permissionStore.permissions) // 调试输出权限列表
</script>
```

### 主题切换不工作

**排查步骤**:
1. 确认 `document.documentElement` 的 `data-theme` 属性：深色应为 `"dark"`，浅色应为 `null`（移除属性）。CSS 浅色规则不要写成 `[data-theme="light"]`。
2. 确认 `src/main.ts` 只引入了一次 `variables.css`，`App.vue` 只引入了一次 `geek-admin.css` 且位于最后，未被后加载的 scoped 样式以更高特异度覆盖。
3. 若自定义强调色不生效，检查是否在某处直接写了内联 `style.setProperty('--el-color-primary', ...)` 或硬编码颜色覆盖了 Token；统一使用 `src/utils/themeColor.ts` 的 `applyAccentColor` 设置。
4. 深度选择器必须写 `:deep(...)`，写 `::deep(...)` 会原样输出导致规则被浏览器丢弃；控制台执行 `getComputedStyle(document.documentElement).getPropertyValue('--el-color-primary')` 确认主色是否为预期值。

### 图表不显示

**问题**: ECharts 图表区域空白，或报 `Cannot read properties of undefined (reading 'init')`。

**解决方案**:
1. 确保已按需引入 ECharts 组件（参考 `vue-echarts` 文档）
2. 检查图表容器是否有明确的高度（如 `style="height: 400px"`）
3. 检查 `chartOption` 数据格式是否正确

```vue
<template>
  <vue-echarts :option="chartOption" style="height: 400px" />
</template>
```

### 测试失败

**问题**: 运行 `npm run test:run` 时测试失败。

**解决方案**:
```bash
# 运行单个测试文件
npx vitest run tests/utils/example.test.ts

# 查看详细错误
npx vitest run --reporter=verbose

# 更新快照
npx vitest run --update
```

### 构建产物过大

**问题**: `npm run build` 后 `dist/` 目录体积过大。

**解决方案**:
1. 检查 `vite.config.ts` 中的 `build.rollupOptions.output.manualChunks` 配置
2. 使用 `vite-plugin-compression` 开启 Gzip 压缩
3. 检查是否有未使用的依赖被打包

```bash
# 分析打包体积
npm install -D rollup-plugin-visualizer
# 然后在 vite.config.ts 中配置 visualizer 插件
```

---

## 💡 常见问题 (FAQ)

### Q: 如何添加新页面？

**A**: 3 步完成：

1. 在 `src/views/` 创建 Vue 组件
2. 在 `src/router/modules/dynamicRoutes.ts` 添加路由
3. 在后端添加对应的 API 接口和权限

### Q: 如何添加新组件？

**A**: 
1. 在 `src/components/` 创建组件
2. 组件会自动导入（unplugin-vue-components），无需手动导入
3. 如果需要在多个页面使用，确保组件名称唯一

### Q: 如何添加新的 API 接口？

**A**: 
1. 在 `src/api/` 创建 API 文件
2. 使用 Axios 封装的请求函数
3. API 会自动导入（unplugin-auto-import）

```typescript
// src/api/custom.ts
import request from '@/utils/request'

export const customAPI = {
  getData: () => request.get('/api/custom'),
  createData: (data: any) => request.post('/api/custom', data)
}
```

### Q: 如何修改网站标题和 Logo？

**A**: 编辑 `src/stores/app.ts` 中的状态，或在后端管理界面的"网站配置"中修改。

### Q: 如何部署到生产环境？

**A**: 当前线上不是独立 Docker 前端镜像部署，而是静态产物 bind mount 到 Nginx 容器 `aurora-nginx`（宿主机 `/opt/aurora/vue/admin` → 容器 `/usr/share/nginx/admin`，对应域名 `admin.aqi125.cn`）。

```bash
# 1. 使用 Node >=26.14.0 构建与测试
npm run test:run
npm run build

# 2. 打包 dist 内容（注意在 dist 目录内打包 .，使解压后 index.html 位于目标根目录）
cd dist && tar -czf /tmp/aurora-admin-dist.tar.gz . && gzip -t /tmp/aurora-admin-dist.tar.gz
```

上传到服务器后，先备份 `/opt/aurora/vue/admin` 到 `/tmp`，再用 `find /opt/aurora/vue/admin -mindepth 1 -delete` **只清空目录内容（保留挂载点目录 inode，不能 `rm -rf` 整个目录）** 后解压，`chown -R ubuntu:ubuntu` 并 `chmod -R u=rwX,go=rX`，**无需重启 Nginx**，浏览器 `Ctrl+F5` 强刷验证入口 JS/CSS 哈希更新。

> 后台必须部署在独立域名根路径（Nginx `location / { root /usr/share/nginx/admin; try_files $uri $uri/ /index.html; }`），不要挂载在 `/admin` 子路径下（产物默认以 `/assets/` 绝对路径引用资源）。详细可执行步骤与回滚命令见仓库根目录 `项目部署文档.md` 的 5.3 节与第 10 章。

### Q: 如何优化后台性能？

**A**: 参考以下建议：
1. 开启 Gzip 压缩（`vite-plugin-compression`）
2. 使用路由懒加载（`() => import('@/views/...')`）
3. 按需引入 ECharts 组件（已内置）
4. 使用 CDN 加速静态资源
5. 优化图片大小（使用 `image-conversion` 压缩）

### Q: 如何自定义主题？

**A**: 优先直接使用顶栏「主题设置」抽屉（`ThemeSettings.vue`）在线切换浅白/极客风与预设强调色（保存到 localStorage 并实时生效）。若要从代码层面调整全局默认配色，编辑 `src/styles/variables.css` 中 `:root` 和 `[data-theme="dark"]` 的 Token（注意正确的变量名是 `--primary` 而不是 `--primary-color`）：

```css
:root {
  --primary: #3B82F6;
  --primary-hover: #2563EB;
  --bg-deep: #F4F6FA;     /* 页面画布色 */
  --bg-base: #FFFFFF;     /* 卡片、侧栏、顶栏表面色 */
  --radius-card: 14px;    /* 主卡片圆角（弹窗固定 16px） */
}

[data-theme="dark"] {
  --bg-deep: #0F172A;
  --bg-base: #1B2336;
}
```

Element Plus 的按钮、分页、Tabs 等颜色由 `variables.css` 里的 `--el-color-primary` 及 `color-mix` 色阶自动跟随 `--primary`，修改 `--primary` 即可全站联动；业务组件里请使用 `var(--primary)`、`var(--bg-base)`、`var(--text-primary)` 等 Token，不要写死 hex 色值。

### Q: 测试覆盖率不达标怎么办？

**A**: 
1. 检查 `vitest.config.ts` 中的 `coverage.thresholds` 配置
2. 为未覆盖的代码添加单元测试
3. 如果某些代码难以测试，可以在覆盖率配置中排除

```typescript
// vitest.config.ts
export default defineConfig({
  test: {
    coverage: {
      exclude: ['src/types/**', 'src/utils/mock.ts']
    }
  }
})
```

### Q: 如何调试路由守卫？

**A**: 在 `src/router/guard/` 目录下的文件中添加 `console.log` 调试：

```typescript
// src/router/guard/authGuard.ts
router.beforeEach((to, from, next) => {
  console.log('To:', to.path)
  console.log('From:', from.path)
  console.log('Token:', getToken())
  // ...
})
```

---

## 📄 开源协议

本项目基于 MIT 协议开源 - 查看 [LICENSE](../../LICENSE) 文件了解详情。

## 🙏 致谢

- [Vue.js](https://vuejs.org/) - 渐进式 JavaScript 框架
- [Vite](https://vitejs.dev/) - 下一代前端构建工具
- [Element Plus](https://element-plus.org/) - Vue 3 UI 组件库
- [Pinia](https://pinia.vuejs.org/) - Vue 3 状态管理
- [Vitest](https://vitest.dev/) - 单元测试框架
- [ECharts](https://echarts.apache.org/) - 数据可视化图表库

## 📧 联系方式

- **作者**: 七七
- **QQ**: 2316364297
- **网站**: https://www.aqi125.cn
- **GitHub**: [aqi-qihuan/aurora](https://github.com/aqi-qihuan/aurora)

---

⭐ 如果这个项目对你有帮助，请给它一个 Star！

---

**当前版本**: v3.0.0-ts  
**Git 标签**: `v3.0.0-ts`  
**最后更新**: 2026-05-18
