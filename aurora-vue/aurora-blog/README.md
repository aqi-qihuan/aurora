# Aurora Blog - 现代化个人博客系统

[![Vue](https://img.shields.io/badge/Vue-3.5.34-brightgreen.svg)](https://vuejs.org/)
[![Vite](https://img.shields.io/badge/Vite-8.0.12-646CFF.svg)](https://vitejs.dev/)
[![Element Plus](https://img.shields.io/badge/Element%20Plus-2.14.0-409EFF.svg)](https://element-plus.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-6.0.3-3178C6.svg)](https://www.typescriptlang.org/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind%20CSS-3.4.19-06B6D4.svg)](https://tailwindcss.com/)

> 一个基于 Vue 3 + Vite 8 + Element Plus 的现代化个人博客系统，支持 Markdown 渲染、国际化、代码高亮、数学公式等丰富功能。

## ✨ 特性

- 🚀 **极速构建** - Vite 8.0.12 (Rolldown) 提供 60% 构建速度提升
- 📝 **Markdown 增强** - 支持 Mermaid 图表、KaTeX 数学公式、Emoji、脚注等
- 🎨 **现代化 UI** - Element Plus 组件库 + Tailwind CSS 样式
- 🌍 **国际化** - 内置 Vue I18n 多语言支持
- 💾 **状态持久化** - Pinia 状态管理 + 持久化插件
- 🖼️ **图片预览** - 支持图片懒加载和全屏预览
- 📱 **响应式设计** - 完美适配桌面端和移动端
- 🔍 **无限滚动** - 文章列表无限滚动加载
- 💬 **评论系统** - 完整的文章评论和回复功能
- 🏷️ **标签归档** - 文章分类、标签、归档功能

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
cd aurora/aurora-vue/aurora-blog
```

#### 3. 安装依赖

```bash
# 使用 npm 安装
npm install

# 或使用 pnpm (推荐)
pnpm install
```

**⚠️ 注意事项：**

1. **Postinstall 脚本**: 项目包含 `patch-cytoscape.js` 脚本，会在 `npm install` 后自动运行，用于修复 Cytoscape.js 在 Vite 8 中的兼容性问题。

2. **可选依赖**: `@rolldown/binding-win32-x64-msvc` 是 Vite 8 (Rolldown) 的 native binding，Windows 系统会自动安装。

#### 4. 配置后端连接与站点参数

本项目 API 请求统一走相对路径 **`/api`**（代码中只使用 `import.meta.env` 的 `BASE_URL` / `DEV` / `PROD`），**不读取** `VITE_AURORA_PATH`、`VITE_SITE_TITLE` 或 `VITE_API_BASE_URL` 之类的环境变量——因此**不需要为 API 地址创建 `.env.local`**。

开发环境如何把 `/api` 转发到后端：

- 修改 `vite.config.ts` 中的 `server.proxy['/api'].target`（仓库默认是 `'https://www.aqi125.cn'`，即本地开发直连线上接口）。
- 若要联调本地启动的 `aurora-go`，把它改成 `'http://127.0.0.1:8080'`（保持 `changeOrigin: true`），保存后重启 `npm run dev`。

可修改的业务配置文件：

- **`src/config/config.ts`**：
  - `qqLogin.QQ_APP_ID`、`qqLogin.QQ_REDIRECT_URI`：QQ 互联登录 APPID 与回调地址（改动时同步修改根目录 `index.html` 中 `qc_jssdk.js` 的 `data-redirecturi` 参数）。
  - `routes`：顶部导航菜单的路由名称、路径与中英日三语文案。
- **站点名称、Logo、作者头像、社交链接、公告**：存储在后端数据库，通过管理后台「网站配置」在线修改，前台启动时调用 `GET /api/website/config` 获取。

#### 5. 启动后端服务

Aurora Blog 需要后端服务支持。你可以选择：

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

启动后访问: http://localhost:5173

## 📦 使用指南

### 基础命令

以 `package.json` 中真实 `scripts` 为准（Vite 项目，**没有**旧 Vue CLI 的 `npm run serve`）：

| 命令 | 实际执行 | 说明 |
|:-----|:---------|:-----|
| `npm run dev` | `vite` | 启动开发服务器（默认 http://localhost:5173，带 `/api` 代理） |
| `npm run build` | `vite build` | 生产构建，输出到 `dist/`（使用 Vite 8 / Rolldown 构建） |
| `npm run preview` | `vite preview` | 本地预览 `dist/` 构建产物（注意 `preview.proxy` 若未单独配置默认沿用 `server.proxy`） |
| `npm run deploy` | `node deploy.js` | ⚠️ **历史遗留脚本，当前生产勿用**（硬编码 SSH 删除 `/usr/local/vue/blog` 并使用 `VUE_APP_*` 变量） |

```bash
# 安装依赖（Node >=26.14.0，npm >=11.21.3；postinstall 会自动执行 node patch-cytoscape.cjs）
npm ci

# 开发调试
npm run dev

# 生产构建（构建前无需配 API 地址，产物请求相对 /api）
npm run build

# 预览构建产物
npm run preview
```

**部署到当前生产环境（`aurora-nginx` bind mount）**：把 `dist/` 打成 `.tar.gz` 上传服务器（或经 GitHub Release 中转校验 SHA256），备份到 `/tmp` 后**原地清空 `/opt/aurora/vue/blog` 目录内容（`find ... -mindepth 1 -delete`，切勿删除目录本身改变 bind mount inode）**再解压，恢复 `chown -R ubuntu:ubuntu`，无需重启 Nginx，浏览器强刷即可。完整可复制脚本见仓库根目录 `项目部署文档.md` 的 **5.3 节** 与 **第 10 章**。

### 实际使用示例

#### 1. 配置博客信息

编辑 `src/config/` 目录下的配置文件：

```typescript
// src/config/site.ts
export const siteConfig = {
  title: '我的博客',
  description: '基于 Aurora 的个人博客',
  author: 'Your Name',
  logo: '/logo.png',
  // ... 更多配置
}
```

#### 2. 写文章（Markdown 示例）

在后端管理面板中创建文章，Markdown 内容支持以下扩展：

````markdown
# 文章标题

## Mermaid 图表

```mermaid
graph TD
    A[开始] --> B{判断条件}
    B -->|是| C[执行操作]
    B -->|否| D[结束]
```

## 数学公式

行内公式：$E = mc^2$

块级公式：
$$
\frac{d}{dx}\left( \int_{a}^{x} f(t) dt \right) = f(x)
$$

## Emoji

:smile: :heart: :thumbsup:

## 自定义容器

::: info
这是一个信息提示
:::

::: warning
这是一个警告
:::

::: danger
这是一个危险提示
:::

## 代码高亮

```javascript
const greeting = 'Hello, World!';
console.log(greeting);
```

## 脚注

这是一个脚注示例[^1]。

[^1]: 这是脚注的内容。
````

#### 3. 自定义主题（Token 设计体系）

自 2026-12 审美统一后，前台采用 **Aurora Neon Tech** Token 体系，主题变量统一写在 **`src/styles/theme-variables.scss`** 的 `.theme-light` 与 `.theme-dark` 中（作用在 `body` 元素上）：

| Token | 作用 | 浅色值 / 深色值（默认） |
|:------|:-----|:------------------------|
| `--main-gradient`（在 `:root`） | 品牌主渐变（横幅/Logo/激活胶囊背景） | `linear-gradient(130deg, #24c6dc, #5433ff 41.07%, #ff0099 76.05%)` |
| `--text-accent` | 主文字/交互强调色 | `#0e9bb8` / `#24c6dc` |
| `--text-accent-rgb` | 强调色 RGB 分量（供 `rgba(var(--text-accent-rgb), α)` 使用） | `14, 155, 184` / `36, 198, 220` |
| `--text-sub-accent` | 次级强调色（紫） | `#5433ff` / `#d946ef` |
| `--text-a` / `--text-a-hover` | 链接常态 / 悬停色 | 浅 `#0e9bb8`/`#0b7f96`；深 `#24c6dc`/`#6be2f2` |
| `--accent-contrast` | 实心强调色按钮上的文字色 | `#ffffff` / `#06222b` |
| `--accent-soft` / `--accent-glow` | 浅强调底色 / 强调光晕 | 配套 `rgba(...)` |
| `--card-border` / `--card-shadow` / `--card-shadow-hover` | 卡片边框与常态/悬停阴影 | 明暗两套分别调校 |
| `--glass-bg` / `--glass-blur` / `--glass-border` | 玻璃拟态背景与模糊 | 明暗两套 |
| `--radius-card` / `--radius-control`（`:root`） | 大卡片圆角 `16px` / 内嵌块与控件圆角 `10px` | 同左 |

**改主题色的正确做法**：

1. 在 `theme-variables.scss` 同步修改 `.theme-light` 和 `.theme-dark` 中的相关 Token；如果改了 `--text-accent` 的色值，**务必同时修改配套的 `--text-accent-rgb`、`--accent-soft`、`--accent-glow`、`--text-a`**，否则边框光晕和新颜色不一致。
2. 主题类切换机制：`appStore.initializeTheme` / `toggleTheme` 会在 `document.body` 上切换 `theme-light` / `theme-dark` 类，并用 `js-cookie` 把 `theme` 写入 cookie（默认 `theme-dark`），下次打开按 cookie 恢复。
3. Tailwind 颜色类已映射到上述 CSS 变量（见 `tailwind.config.cjs`），写模板优先使用这些主题工具类而非硬编码颜色：
   - `text-ob`（`var(--text-accent)`）、`text-ob-secondary`（`var(--text-sub-accent)`）、`text-ob-bright`（`var(--text-bright)`）、`text-ob-dim`（`var(--text-dim)`）、`text-ob-normal`（`var(--text-normal)`）；
   - `bg-ob-deep-800`（`var(--background-secondary)`，卡片底）、`bg-ob-deep-900`（`var(--background-primary)`，页面底）；
   - `shadow-ob`（`var(--accent-shadow)`）。
4. **不要**在 `App.vue` 里往 `cssVariables` 写回 `--text-accent` 局部覆盖（该 computed 现在刻意返回 `{}`）：只在容器注入会让 teleport 到 `body` 的搜索/登录弹窗落回全局默认色，造成“页面内青、弹窗里金色”的分裂。

#### 4. 配置国际化

编辑 `src/locales/` 目录下的语言文件：

```json
// src/locales/zh-CN.json
{
  "home": "首页",
  "articles": "文章",
  "archives": "归档",
  "tags": "标签",
  "about": "关于"
}
```

```json
// src/locales/en.json
{
  "home": "Home",
  "articles": "Articles",
  "archives": "Archives",
  "tags": "Tags",
  "about": "About"
}
```

#### 5. 添加自定义页面

1. 在 `src/views/` 创建 Vue 组件：

```vue
<!-- src/views/CustomPage.vue -->
<template>
  <div class="custom-page">
    <h1>自定义页面</h1>
    <p>这是一个自定义页面</p>
  </div>
</template>

<script setup>
// 页面逻辑
</script>

<style scoped>
.custom-page {
  padding: 2rem;
}
</style>
```

2. 在 `src/router/index.ts` 添加路由：

```typescript
// src/router/index.ts
const routes = [
  // ... 其他路由
  {
    path: '/custom',
    name: 'CustomPage',
    component: () => import('@/views/CustomPage.vue')
  }
]
```

#### 6. 使用 API 接口

在 `src/api/` 创建 API 文件：

```typescript
// src/api/custom.ts
import request from '@/utils/request'

export const customAPI = {
  // 获取自定义数据
  getCustomData: () => request.get('/api/custom'),
  
  // 创建自定义数据
  createCustomData: (data: any) => request.post('/api/custom', data)
}
```

在组件中使用：

```vue
<script setup>
import { customAPI } from '@/api/custom'

const fetchData = async () => {
  const { data } = await customAPI.getCustomData()
  console.log(data)
}
</script>
```

## 📁 项目结构

按仓库真实目录整理的核心结构：

```
aurora-blog/
├── index.html                   # Vite 入口 HTML（项目根目录，含 QQ qc_jssdk.js 等外部脚本）
├── vite.config.ts               # Vite 8 配置（插件、alias、manualChunks、/api 代理）
├── tailwind.config.cjs          # Tailwind 3 配置（ob-* 颜色映射到主题 CSS 变量）
├── package.json                 # engines: node >=26.14.0, npm >=11.21.3
├── deploy.js                    # ⚠️ 历史遗留 scp 脚本（勿用于当前生产）
└── src/
    ├── main.ts                  # 应用入口（按 normalize -> EP CSS -> 自定义 index.scss 顺序引入样式）
    ├── App.vue                  # 根组件（主题 body 类、横幅 .app-banner、移动端抽屉壳、全局弹窗样式）
    ├── api/
    │   └── api.ts               # 全部 REST 接口封装（axios 请求相对 /api）
    ├── assets/                  # 静态图片等资源（含 default-cover.jpg 兜底封面）
    ├── components/              # 业务与公共组件（按功能分子目录）
    │   ├── Header/src/          # 顶栏 Logo、导航、Controls.vue（登录/QQ/搜索/密码弹窗）、Navigation.vue
    │   ├── Sidebar/src/         # 侧栏 Profile、RecentComment、TagBox、Navigator、Notice、WebsiteInfo
    │   ├── Article/             # 文章详情子组件、ArticleCard（在 ArticleCard/src）
    │   ├── Comment/src/         # 评论列表、表单、回复项
    │   ├── Tag/src/             # TagList、TagItem 标签胶囊
    │   ├── Portfolio/src/       # 作品集与 PortfolioCard（已统一主题 Token）
    │   ├── ToggleSwitch/        # Toggle.vue 开关、ThemeToggle.vue 深浅切换
    │   ├── ArticleFooter.vue / CopyrightStatement.vue / Reward.vue
    │   ├── SearchModel.vue / UserCenter.vue / MobileMenu.vue / AuroraNavigator.vue / Dia.vue / Sticky.vue
    │   └── ...
    ├── config/
    │   └── config.ts            # qqLogin 配置与前台导航 routes 定义
    ├── icons/                   # SVG 图标源文件（由 vite-plugin-svg-icons 打包为 sprite）
    ├── locales/                 # vue-i18n 多语言包（cn / en / ja）
    ├── router/
    │   ├── index.ts             # 路由表（/, /articles/:articleId, /talks, /archives, /article-list/:tagId, /tags, /about, /message, /friends, /photos/:albumId, /oauth/login/qq 等）
    │   └── guard.ts             # 路由守卫
    ├── stores/                  # Pinia stores（app.ts 主题与站点配置、user.ts 登录态与文章凭证、common.ts 移动端标记等）
    ├── styles/
    │   ├── theme-variables.scss # 【核心】Aurora Neon Tech 主题 Token（.theme-light / .theme-dark）、.tab 胶囊、全局链接
    │   ├── index.scss           # 全局基础样式与滚动条 Token 色
    │   ├── transitions.scss     # 过渡动画
    │   ├── prism-aurora-future.css # 唯一代码高亮主题（变量前缀 --prism-）
    │   └── components/          # article.scss（文章卡、正文 .post-html、TOC #toc1/#toc2、.inner-page-base）、sidebar-box.scss、search-modal.scss 等
    ├── utils/                   # markdown.ts、aurora-dia/（自定义弹层指令/工具）、mitt.ts、validate.ts
    └── views/                   # Home.vue、Article.vue、ArticleList.vue、Tags.vue、Archives.vue、TalkList.vue、Talk.vue、About.vue、Message.vue、FriendLink.vue、Photos.vue、404.vue、Oauth 等
```

## ⚙️ 配置

### Vite 配置

项目使用 Vite 8（Rolldown 内核），配置文件为 `vite.config.ts`，实际启用的配置如下：

- **插件**：
  - `@vitejs/plugin-vue`：Vue 3 SFC 支持。
  - `unplugin-auto-import`：**只自动导入** `vue`、`vue-router`、`pinia` 的 Composition API 函数（如 `ref`、`computed`、`watch`、`useRouter`），生成类型声明到 `src/auto-imports.d.ts`。**没有启用组件自动导入**，组件在模板中使用时必须显式 `import` 或全局注册（`components/index.ts` 或手动注册）。
  - `vite-plugin-svg-icons`：扫描 `src/icons/svg` 生成 SVG symbol sprite，symbol id 格式 `icon-[name]`，注入到 `body-last`，供 `<svg-icon icon-class="...">` 使用。
- **UMD 兼容**：`define: { global: 'globalThis' }` 解决 `tocbot`、`prismjs` 等 UMD 包在 ESM 浏览器环境下找不到 `global` 的问题（勿删）。
- **路径别名**：`@` 指向 `src/`，`dedupe: ['vue']` 保证 `vue-i18n` 共用同一个 Vue 实例。
- **代码分包 `manualChunks`**：将 Vue 核心、Pinia、Router、i18n、Element Plus、Markdown/Prism、Tocbot、Axios 及第三方库拆成独立 vendor chunk。
- **代理 `/api`**：`server.proxy['/api']` 默认代理到 `https://www.aqi125.cn`（`changeOrigin: true`），本地联调改这里。
- **代码高亮**：Prism 是在 `Article.vue` / `About.vue` 中 `import Prism from 'prismjs'` 并引入 `@/styles/prism-aurora-future.css`（不是 `vite-plugin-prismjs` 插件）。全局 `main.ts` **不再引入**默认的 `prismjs/themes/prism.css`，避免白底主题覆盖深色代码块；`prism-aurora-future.css` 的 `:root` 变量均已加 `--prism-` 前缀防止污染全局 `--cyan`/`--purple`/`--background`。

### TypeScript 配置

TypeScript 6.0.3 配置位于 `tsconfig.json`，支持：

- Vue 3 类型检查
- 严格模式
- 路径别名配置（`@/` 映射到 `src/`）

### Tailwind CSS 配置

Tailwind CSS 3.4.19 配置位于 `tailwind.config.cjs`，可自定义主题、颜色和字体。

### 国际化配置

国际化文件位于 `src/locales/`，支持多语言切换。

## 🎯 主要功能

### 1. 首页

展示博客统计信息、文章列表、网站配置等。

### 2. 文章系统

- 文章列表（支持分页和无限滚动）
- 文章详情（Markdown 渲染、代码高亮、目录导航）
- 文章归档（按日期分类）
- 标签系统

### 3. Markdown 支持

- **Mermaid 图表** - 流程图、时序图、类图等
- **KaTeX 数学公式** - 行内和块级公式
- **Emoji 表情** - 丰富的 Emoji 支持
- **代码高亮** - Prism.js 语法高亮
- **自定义容器** - Info、Warning、Danger 等
- **脚注** - 文章脚注支持

### 4. 评论系统

- 评论列表
- 回复功能
- 评论点赞

### 5. 相册系统

- 相册列表
- 照片预览

### 6. 说说系统

- 说说列表
- 说说详情

### 7. 其他功能

- 友链页面
- 关于页面
- 留言板
- 搜索功能

## 🔧 开发指南

### 添加新页面

1. 在 `src/views/` 创建 Vue 组件（`<script lang="ts">` + SCSS 或 Tailwind）。
2. 在 `src/router/index.ts` 注册路由，并在 `src/config/config.ts` 的 `routes`（若是顶部导航页）与后端网站菜单/多语言文案中同步入口。
3. 路由守卫在 `src/router/guard.ts`；加密或登录态逻辑不要绕过 `userStore`。
4. **若新增的是单段英文路由**（如 `/works`），且生产 Nginx 配置了根域短链正则 `^/[0-9a-zA-Z]+$`，需同步把该路径加入 Nginx 的 SPA 路由白名单正则（见 `aurora-go/docs/ops/nginx.conf.server`），否则刷新会被短链拦截。

### 添加新组件

1. 在 `src/components/` 下按功能目录创建组件（目录组件配 `index.ts` 导出，参考 `Sidebar`、`Tag` 等现有写法）。
2. **本项目没有启用 `unplugin-vue-components`**：在页面中使用必须显式 `import`，或在入口做全局注册，不要假设写标签名就会自动解析。
3. 样式优先使用主题 Token / Tailwind `ob-*` 变量类；图标使用 `<svg-icon icon-class="svg文件名" />`。

### 添加与修改 API 接口

1. 统一在 **`src/api/api.ts`** 的默认导出对象中添加方法（`import api from '@/api/api'` 在页面/store 中调用，不是按文件分散的 API 模块，也不会被 `unplugin-auto-import` 自动导入）。
2. 使用相对路径 `'/api/...'` 请求后端（例如 `axios.get('/api/articles/all', { params })`）。
3. 涉及用户登录态或加密文章的接口按需带 header；受保护文章详情调用 `api.getArticeById(articleId, accessToken)`，会自动附带 **`X-Article-Access-Token`** 请求头。
4. 后端分页响应数组字段为 **`records`**，业务成功/失败优先判断 **`flag`**（失败时后端 JSON `code` 为 `0`、`message` 为提示文字）。

### 状态管理与本地凭证

- Store 位于 `src/stores/`（`app.ts` 主题/网站配置/统计数、`user.ts` 登录用户信息、`articleTokens` 与已解锁文章 ID `accessArticles`、`common.ts` 是否移动端 `isMobile` 与横幅图、`search.ts` 搜索等）。使用时显式 `import { useXxxStore } from '@/stores/xxx'`。
- `user.ts` 的 `accessArticles`（无密码时快速判断本机已验证过的文章）配合 `articleTokens` 一起决定前端是否携带 `X-Article-Access-Token`；服务端仍会独立做 HMAC 签名校验，前端状态只是体验层缓存。
- 主题保存在 cookie `theme`（`theme-light` / `theme-dark`，7 天有效）。

### 样式与防回归约束（必看）

以下每一条都是线上真实踩坑后沉淀的规则，改样式时请遵守：

1. **Token 同源**：颜色/边框/圆角/阴影变量定义在 `theme-variables.scss` 的 `.theme-light` / `.theme-dark`（挂在 `body`）。弹窗、抽屉、下拉菜单会 teleport 到 `body`，只有在 `body` 上定义它们才能拿到正确主题色。
2. **严禁 scoped 内裸 `:global` 污染全局**：在 `<style scoped>` 中写 `:global(html:not(.dark)) ...` 会被编译出裸全局选择器污染 `html` 背景；需要按主题覆盖时写 `.theme-light .my-card { ... }`（编译后仍带 `[data-v-xxx]` 限定作用域）。
3. **深度选择器写 `:deep()` 不写 `::deep()`**：Vue 3 不编译 `::deep`，浏览器会把它当非法伪元素忽略。
4. **移动端宽度防撑爆（Grid/Flex `min-width: auto` 陷阱）**：卡片网格列给 `grid-cols-1`（即 `minmax(0,1fr)`）或在网格/弹性子项加 `min-width: 0`；摘要与长文本用 `overflow-wrap: anywhere`（参与 min-content 收缩，长 URL 不会撑宽布局视口）+ `word-break: normal`，不要用 `word-break: break-all` 把正常英文单词从中间切碎。曾因去掉 `break-all` 后未加 `min-width:0`/`anywhere` 导致移动端布局视口被撑到 944px。
5. **折叠标签栏 `.tab` 结构**：折叠态用 `flex-wrap: nowrap` 保持单行居中（56px 高），只有 `.expanded-tab` 才允许 `flex-wrap: wrap` + `height: auto`；激活背景渐变放在 `li.active` 上，`span`/`b` 背景透明文字白色，不要给 `span` 单独刷渐变。
6. **既有防回归修复勿删**：
   - `ArticleList.vue` 中 `watch(() => route.params.tagId, ...)`（保证在同一标签列表页切换不同标签时重新拉取数据）；
   - `Sticky.vue`、`App.vue`、`SearchModel.vue`、`utils/aurora-dia/index.ts` 中对 `getBoundingClientRect` 结果的判空守卫；
   - 内页底板使用 `.inner-page-base` + `p-5 md:p-8 lg:px-12 lg:py-12`（不要回退成 `px-14 py-16` 挤压手机屏）。
7. **Element Plus 2.14 组件规范**：自定义弹窗类名直接写 `class="..."`（如 `class="auth-dialog"`），不要写已移除的 `custom-class`；当类名直接挂在 `el-dialog` 根节点上时，全局样式应写 `.el-dialog.auth-dialog`（同一元素），而写 `.auth-dialog .el-dialog`（后代选择器）匹配不到它自己。

## 🤝 贡献指南

我们欢迎任何形式的贡献！

### 贡献流程

1. **Fork 项目**

   ```bash
   # 点击 GitHub 右上角的 Fork 按钮
   ```

2. **创建特性分支**

   ```bash
   git checkout -b feature/amazing-feature
   ```

3. **提交更改**

   ```bash
   git commit -m 'Add some AmazingFeature'
   ```

4. **推送到分支**

   ```bash
   git push origin feature/amazing-feature
   ```

5. **打开 Pull Request**

   访问 GitHub 项目页面，点击 "New Pull Request"

### 代码规范

- 使用 TypeScript 编写代码
- 遵循 Vue 3 风格指南
- 使用 Prettier 格式化代码（配置文件：`.prettierrc`）
- 组件名称使用 PascalCase
- 变量和函数使用 camelCase
- 常量使用 UPPER_SNAKE_CASE

### 提交规范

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
- 环境信息（浏览器、操作系统、Node.js 版本等）

### 开发环境设置

1. **安装依赖**

   ```bash
   npm install
   ```

2. **启动开发服务器**

   ```bash
   npm run dev
   ```

3. **运行类型检查**

   ```bash
   vue-tsc --noEmit
   ```

4. **构建生产版本**

   ```bash
   npm run build
   ```

### 测试与浏览器冒烟指南

博客前台当前未配置 Vitest 单元测试脚本（后台 `aurora-admin-v3` 有 51 项 Vitest 测试），质量验证主要依赖构建检查与浏览器 E2E 冒烟：

1. **构建检查**：Node 26.14.0 环境下执行 `npm run build`（要求 0 编译报错）。
2. **本地构建联调**：`npm run preview`（确认 `/api` 代理可达）或静态服务挂 `dist/` 并反向代理 `/api` 到后端。
3. **Playwright 浏览器实测重点（桌面 1440×900 与移动 375×812，深浅双主题）**：
   - 首页 `/`、文章 `/articles/:id`、标签 `/tags`、归档 `/archives`、说说 `/talks`、关于 `/about`、友链 `/friends`、留言 `/message` 均无页面横向溢出；移动端同时检查 `document.documentElement.clientWidth === 375`（确认布局视口没有被撑宽）。
   - 搜索弹窗：能输入关键词并返回真实结果，边框/高亮色跟随 `--text-accent`，`<mark>` 高亮不为浏览器默认黄色，无金色阴影。
   - 登录弹窗：`.el-dialog.auth-dialog` 圆角 `16px`、主按钮为 `--text-accent` 且无金色 hover 阴影。
   - 标签列表切换：在 `/article-list/:tagId` 内切换不同标签会重新请求 `/api/articles/tagId` 并刷新列表。
   - 加密文章：输对密码后请求 `GET /api/articles/:id` 带上了 `X-Article-Access-Token` 且正文完整显示；代码块 `pre` 为深色圆角容器无白底冲突。
   - 移动端：悬浮导航球可点开移动抽屉菜单，语言切换按钮激活态文字清晰可读。

### 文档贡献

文档是项目的重要组成部分！

- 修复文档错误
- 添加使用示例
- 翻译文档
- 添加 API 文档

### 社区行为准则

请阅读并遵守我们的 [行为准则](CODE_OF_CONDUCT.md)（如果有的话）。

## 📝 更新日志

查看 [升级评估报告.md](./升级评估报告.md) 了解详细的版本升级记录。

### 最新版本

- **2026-12 全链路修复与移动端/视觉统一上线**（Node 26.14.0 基线）：
  - 加密文章改用后端 HMAC 短时凭证（`POST /api/articles/access` + 请求头 `X-Article-Access-Token` + `userStore.articleTokens`），正文安全由后端强制把关。
  - 修复标签列表参数变化不刷新（`watch tagId`）、多处 DOM `getBoundingClientRect` 判空守卫、首页作品卡 scoped `:global` 污染 html 背景。
  - 主题 Token 全面统一到 `theme-variables.scss` 的 `.theme-light`/`.theme-dark`：消灭弹窗金色回退、修复 `--text-dim` 对比度、补齐 `--text-accent-rgb` 等缺失变量；代码高亮统一为带 `--prism-` 前缀的 `prism-aurora-future.css`。
  - 作品卡 `PortfolioCard`、打赏 `Reward`、搜索弹窗、个人中心弹窗、Tag/Profile/Social/Footer/404 组件视觉收敛到统一圆角/阴影/排版阶梯；内页底板改为响应式 `p-5 md:p-8 lg:px-12 lg:py-12`。
  - 修复移动端布局视口被 Grid 长文本撑宽到 944px 的问题（`min-width:0` + `overflow-wrap:anywhere`），精选卡在浅色下补齐深色压暗层保证白字可读；折叠 Tab 栏改为折叠 `nowrap`、展开 `wrap` 精确居中。
- **Vite 8.0.12** - 升级到 Vite 8 (Rolldown)，构建速度提升 60%
- **Vue 3.5.34** - 最新稳定版 Vue 3
- **Element Plus 2.14.0** - 最新 UI 组件库
- **TypeScript 6.0.3** - 最新 TypeScript 版本
- **依赖全面升级** - 所有依赖升级到最新版本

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

**问题**: `npm install` 报错 `ETIMEDOUT` 或 `ENETUNREACH`。

**解决方案**:
```bash
# 使用国内镜像
npm install --registry=https://registry.npmmirror.com

# 或使用 pnpm
pnpm install
```

### 后端 API 连接失败

**问题**: 前端启动后，API 请求失败，控制台报错 `ECONNREFUSED` 或 `404`。

**解决方案**:
1. 确认后端服务已启动（aurora-go 或 aurora-springboot）
2. 检查 `.env.local` 中的 `VITE_AURORA_PATH` 是否正确
3. 检查 Vite 开发服务器代理配置（`vite.config.ts` 中的 `server.proxy`）

```bash
# 测试后端 API 是否可访问
curl http://localhost:8080/api/articles/topAndFeatured
```

### TypeScript 类型错误

**问题**: 运行 `npm run build` 时 TypeScript 类型检查失败。

**解决方案**:
```bash
# 查看具体错误
npx vue-tsc --noEmit

# 临时跳过类型检查（不推荐）
# 修改 vite.config.ts，设置 ignoreBuildErrors: true
```

### 图片预览不工作

**问题**: 文章中的图片无法点击预览。

**原因**: 图片点击事件监听器未正确绑定。

**解决方案**: 检查 `Article.vue` 中的 `addImageClickListeners()` 函数是否正确执行。

### 国际化不工作

**问题**: 切换语言后，页面文字没有更新。

**解决方案**:
1. 检查 `src/locales/` 目录下是否有对应的语言文件
2. 检查 `vue-i18n` 配置是否正确
3. 确保组件中使用 `$t()` 或 `t()` 函数

```vue
<script setup>
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
console.log(t('home'))  // 调试输出
</script>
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

### Q: 如何自定义主题颜色？

**A**: 修改 `src/styles/theme-variables.scss` 中 `.theme-light` / `.theme-dark` 的主题 Token（推荐调整 `--text-accent`、`--text-accent-rgb`、`--accent-soft`、`--text-a` 与 `--main-gradient` 品牌渐变），不要再只改 `tailwind.config.cjs`（那里的 `ob-*` 颜色本来就映射到 CSS 变量，改 Tailwind 静态 hex 不会驱动弹窗和 CSS 变量类组件）。完整 Token 表见上文「自定义主题」小节。

### Q: 如何添加新的页面？

**A**: 3 步完成：

1. 在 `src/views/` 创建 Vue 组件
2. 在 `src/router/index.ts` 添加路由
3. 如果需要，在后端添加对应的 API 接口

### Q: 如何修改网站标题和 Logo？

**A**: 编辑 `src/config/site.ts`（或类似配置文件），修改 `title`、`logo` 等字段。

### Q: 如何部署到生产环境？

**A**: 参考 [使用指南 - 部署](#部署) 部分，或使用 `deploy.js` 脚本：

```bash
# 配置 .env.local 中的服务器信息
npm run deploy
```

### Q: 为什么我的 Markdown 公式不渲染？

**A**: 确保：
1. 后端返回的文章内容包含正确的 KaTeX 语法（`$inline$` 或 `$$block$$`）
2. 前端已安装并配置 `markdown-it-katex` 插件
3. 已引入 KaTeX CSS 样式

### Q: 如何优化网站性能？

**A**: 参考以下建议：
1. 开启图片懒加载（已内置）
2. 使用路由懒加载（`() => import('@/views/...')`）
3. 开启 Gzip 压缩（`vite-plugin-compression`）
4. 使用 CDN 加速静态资源
5. 优化图片大小（使用 `image-conversion` 压缩）

### Q: 如何贡献代码？

**A**: 参考 [贡献指南](#-贡献指南) 部分，遵循 Conventional Commits 规范提交 PR。

---

## 📄 开源协议

本项目采用 MIT 协议开源 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

- [Vue.js](https://vuejs.org/) - 渐进式 JavaScript 框架
- [Vite](https://vitejs.dev/) - 下一代前端构建工具
- [Element Plus](https://element-plus.org/) - Vue 3 UI 组件库
- [Pinia](https://pinia.vuejs.org/) - Vue 3 状态管理
- [markdown-it](https://github.com/markdown-it/markdown-it) - Markdown 解析器
- [Prism.js](https://prismjs.com/) - 代码高亮库

## 📧 联系方式

- **作者**: 七七
- **QQ**: 2316364297
- **网站**: https://www.aqi125.cn
- **GitHub**: [aqi-qihuan/aurora: 基于SpringBoot4.1.X+Vue3开发的个人博客系统](https://github.com/aqi-qihuan/aurora)

---

⭐ 如果这个项目对你有帮助，请给它一个 Star！
