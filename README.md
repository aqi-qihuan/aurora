<div align="center">
![Spring Boot](https://img.shields.io/badge/Spring%20Boot-4.1.0--M4-6DB33F?style=for-the-badge&logo=springboot)
![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=for-the-badge&logo=go)
![Node](https://img.shields.io/badge/Node.js-26.14-339933?style=for-the-badge&logo=node.js)
![JDK](https://img.shields.io/badge/JDK-25-ED8B00?style=for-the-badge&logo=openjdk)
![Vue](https://img.shields.io/badge/Vue-3.5-4FC08D?style=for-the-badge&logo=vue.js)
![MySQL](https://img.shields.io/badge/MySQL-8.4_LTS-4479A1?style=for-the-badge&logo=mysql)
![Redis](https://img.shields.io/badge/Redis-8.x-DC382D?style=for-the-badge&logo=redis)
![Elasticsearch](https://img.shields.io/badge/ES-9.5-FEC514?style=for-the-badge&logo=elasticsearch)
![RabbitMQ](https://img.shields.io/badge/RabbitMQ-4.x-FF6600?style=for-the-badge&logo=rabbitmq)
![RustFS](https://img.shields.io/badge/RustFS-1.0.0-DE5843?style=for-the-badge)

<br/>

# 🌌 Aurora

**前后端分离博客系统 · 双后端架构**

*Spring Boot 4.x / Go 1.27 · JDK 25 · Vue 3 · Elasticsearch 9.x*

🚀 [快速开始](#-快速开始) · 🌐 [在线演示](#-在线地址) · 🛠️ [技术栈](#-技术栈) · 📦 [部署指南](#-部署)

</div>

---

## 📖 前言

> ⭐ 开源不易，希望大家 **Star** 支持一下！

由于本人还在上班，主语言并不是 Java，所以项目更新频率较慢，但是本项目会**长期维护**。有问题可以提 [Issue](https://github.com/zhouyqxy/aurora/issues)，也欢迎大家来共建此项目，包括但不限于：🐛 **Bug 修复**、✨ **代码优化**、🎉 **功能开发** 等。

---

## 🌐 在线地址

| 🖥️ 站点 | 🔗 链接 | 🔑 账号 |
|:--------|:--------|:--------|
| 🏠 前台 | [www.aqi125.cn](https://www.aqi125.cn) | — |
| ⚙️ 后台 | [admin.aqi125.cn](https://admin.aqi125.cn) | `test@163.com` / `123456` |

---

## 🎨 效果图

<div align="center">

<img src="https://ws.aqi125.cn/aurora/articles/a850a2955e44fb4728efba2a51590b1f.png" alt="首页展示" width="45%" /> &nbsp; <img src="https://ws.aqi125.cn/aurora/articles/d4e0269e395ae411c2d1187f0f51844a.png" alt="文章详情" width="45%" />

🏠 **首页展示** &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; 📄 **文章详情**

<br/>

<img src="https://ws.aqi125.cn/aurora/articles/46a2d83d8060fcd824ebb1c6c84f9fab.png" alt="博客列表" width="45%" /> &nbsp; <img src="https://ws.aqi125.cn/aurora/articles/864628ec3af76aa3fa33d8dea209e90b.png" alt="管理后台" width="45%" />

📋 **博客列表** &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; 🖥️ **管理后台**

</div>

---

## 🏗️ 项目结构

```
aurora/
├── aurora-go/               🐹 Go 后端（当前生产主力版本，Go 1.27.5）
│   ├── internal/            # handler / service / middleware / scheduler / strategy
│   ├── configs/             # config.yaml / config.example.yaml
│   ├── docs/                # API.md、运维手册、docs/ops/nginx.conf.server
│   └── docker-compose-go.yml # Docker Compose 编排文件（生产对应 /opt/aurora/docker-compose-go.yml）
├── aurora-springboot/       ☕ Java Spring Boot 后端（历史/备选实现，当前生产未运行）
├── aurora-vue/
│   ├── aurora-blog/         🏠 前台（Vue 3.5 + Vite 8 + Tailwind 3）
│   └── aurora-admin-v3/     ⚙️ 后台（Vue 3.5 + Element Plus 2.14 + Vite 8）
├── 项目部署文档.md          📘 部署与线上运维手册（含当前生产 Go 编排说明）
├── aurora.sql               📄 数据库初始化脚本
└── README.md
```

### 双后端架构

Aurora 提供 **Java** 和 **Go** 两种后端实现，共享同一套前端和数据库：

| 对比项 | ☕ Spring Boot | 🐹 Go |
|:-------|:--------------|:------|
| 状态 | ⚠️ 历史/备选实现（当前生产未部署） | ✅ **当前生产主力后端** |
| 内存占用 | ~280 MiB | ~29 MiB (**↓89.6%**) |
| 启动时间 | ~8s | ~0.3s (**↓96%**) |
| Docker 镜像 | ~180 MB (JRE) | ~5 MB (**↓97.2%**) |
| 总内存占用 | ~1,587 MiB | ~1,336 MiB (**↓15.8%**) |
| AI Agent | — | tRPC-Agent-Go v1.11.2 (可选) |
| 适用场景 | 功能优先、团队熟悉 Java | 资源受限、追求极致性能 |

> 💡 两个后端面向同一套前端与数据库设计，接口命名以 Java 版为蓝本；当前线上生产实际运行的是 `aurora-go`，本文与 API 示例均以 `aurora-go` 的真实路由（`internal/handler/router.go`）为准。

---

## 🛠️ 技术栈

### ⚙️ 后端

#### ☕ Spring Boot（主力版本）

| 📦 分类 | 🛠️ 技术 | 📌 版本 | 📝 说明 |
|:--------|:--------|:--------|:--------|
| 🏗️ 基础框架 | **Spring Boot** | 4.1.0-M4 | 最新里程碑版 |
| ☕ 运行环境 | **JDK** | 25 | 最新版 |
| 🗄️ 持久化框架 | MyBatis-Plus | 3.5.16 | — |
| 🐬 数据库 | MySQL | 9.x | Connector 9.6.0 |
| 🔴 缓存中间件 | Redis | 8.2.9 | redis-stack 弃用，换官方固定 tag（双栈共享） |
| 🐇 消息中间件 | RabbitMQ | 4.3.6 | 4.x 支持线（双栈共享） |
| 🔍 搜索引擎 | Elasticsearch | 8.19.14 Client | 原生 Java Client（服务端已升 9.5.3） |
| ⏰ 任务调度 | Quartz | 6.x | — |
| 🔒 权限框架 | Spring Security | 6.x | — |
| 📚 API 文档 | SpringDoc OpenAPI | 2.8.0 | OpenAPI 3.x |
| ☁️ 对象存储 | MinIO / Aliyun OSS | 8.6.0 / 3.18.5 | 双存储支持 |
| 🔐 JWT 认证 | JJWT | 0.12.7 | — |
| 📄 JSON 处理 | FastJSON2 | 2.0.61 | — |
| 🔧 工具库 | Hutool | 5.8.44 | — |

#### 🐹 Go（轻量版本）

| 📦 分类 | 🛠️ 技术 | 📌 版本 | 📝 说明 |
|:--------|:--------|:--------|:--------|
| 🏗️ Web 框架 | Gin | 1.10 | — |
| ☕ 运行环境 | Go | 1.27.5 | 含中间证书信任漏洞安全修复 |
| 🗄️ ORM | GORM | 1.30 | — |
| 🐬 数据库 | MySQL | 8.4 LTS | GORM Driver |
| 🔴 缓存 | go-redis | 9.22 | — |
| 🐇 消息队列 | amqp091-go | 1.15 | RabbitMQ 4.x 客户端 |
| 🔍 搜索引擎 | go-elasticsearch/v8 | 8.19 | 原生客户端（兼容 ES 9.x 服务端） |
| ☁️ 对象存储 | minio-go/v7 | 7.3 | S3 兼容客户端（RustFS/MinIO 通用） |
| 🔐 JWT | golang-jwt | 5.2 | — |
| 📅 定时任务 | robfig/cron | 3.0 | — |
| ⚙️ 配置管理 | Viper | 1.19 | — |
| 📝 日志 | Zap | 1.27 | 结构化日志 |
| 🤖 AI Agent | tRPC-Agent-Go | 1.11 | 腾讯开源，可选插件 |

### 🎭 前端

#### 🏠 前台 · aurora-blog

| 📦 分类 | 🛠️ 技术 | 📌 版本（package.json 钉点） |
|:--------|:--------|:--------|
| 🖼️ 基础框架 | **Vue 3** | ^3.5.34 |
| ⚡ 构建工具 | **Vite**（Rolldown） | ^8.0.12 |
| 🧩 UI 组件库 | Element Plus | ^2.14.0 |
| 📊 状态管理 | Pinia | ^3.0.4 |
| 🧭 路由组件 | Vue Router | ^5.0.6 |
| 🌐 网络请求 | Axios | ^1.15.1 |
| 🎨 样式框架 | Tailwind CSS + SCSS | Tailwind ^3.4.19 / Sass ^1.70 |
| 🌍 国际化 | Vue I18n | ^11.4.2 |
| 📝 Markdown 解析 | markdown-it | ^14.1.1 |
| 🔤 代码高亮 | PrismJS（`prism-aurora-future.css` 统一主题） | ^1.30.0 |
| 🖼️ SVG 图标 | vite-plugin-svg-icons | ^2.0.1 |
| 🧪 运行时要求 | Node.js / npm | `>=26.14.0` / `>=11.21.3` |

#### ⚙️ 后台 · aurora-admin-v3

| 📦 分类 | 🛠️ 技术 | 📌 版本（package.json 钉点） |
|:--------|:--------|:--------|
| 🖼️ 基础框架 | **Vue 3** | ^3.5.34 |
| ⚡ 构建工具 | **Vite**（Rolldown，含 gzip 预压缩） | ^8.0.12 |
| 🧩 UI 组件库 | Element Plus | ^2.14.0 |
| 📊 状态管理 | Pinia（含持久化插件） | ^3.0.4 |
| 🧭 路由组件 | Vue Router | ^5.0.7 |
| 🌐 网络请求 | Axios（`baseURL: '/api'`） | ^1.16.0 |
| ✍️ Markdown 编辑器 | MdEditor V3 | ^6.4.0 |
| 📈 图表库 | ECharts / vue-echarts | ^6.0.0 / ^8.0.1 |
| 🧪 测试框架 | Vitest（当前 6 个测试文件、51 项测试） | ^4.1.6 |
| 🎨 主题系统 | 浅色 / 深色 + ThemeSettings 强调色联动（`src/utils/themeColor.ts`） | — |
| 🖥️ 移动端适配 | `useIsMobile` 列裁剪 + 全局 32px 表格按钮规范 | 断点 `<=768px` |
| 🧪 运行时要求 | Node.js / npm | `>=26.14.0` / `>=11.21.3` |

> 🎨 样式来源：[hexo aurora 主题](https://github.com/auroral-ui/hexo-theme-aurora)

### 🏗️ 中间件架构

```
┌──────────┐    ┌──────────────────┐    ┌──────────────┐    ┌─────────┐
│  Nginx   │──▶│ Spring Boot / Go │──▶│ Elasticsearch │    │ RustFS  │
│ (反向代理) │    │    (后端服务)      │    │   (全文检索)   │    │ (对象存储)│
└──────────┘    └────┬─────────────┘    └──────────────┘    └─────────┘
                     │
              ┌──────┼──────┐
              ▼      ▼      ▼
        ┌──────┐ ┌──────┐ ┌──────┐
        │ MySQL │ │Redis │ │  MQ  │
        │(持久化)│ │(缓存) │ │(消息) │
        └──────┘ └──────┘ └──────┘
```

---

## 🎨 前端架构

Aurora 采用 **前后端分离** 架构，前端包含两个独立项目：

### 项目结构

| 项目 | 用途 | 技术栈 | 端口 |
|:-----|:-----|:-------|:-----|
| `aurora-blog` | 用户端博客 | Vue 3 + Vite 8 + Element Plus + Tailwind CSS | 5173 |
| `aurora-admin-v3` | 管理端后台 | Vue 3 + Vite 8 + Element Plus + ECharts | 8080 |

### 前端通信机制

```
┌─────────────┐      ┌─────────────┐      ┌─────────────┐
│  aurora-blog │────▶│  Nginx      │────▶│  Spring Boot │
│  (用户端)    │      │  (反向代理)  │      │  / Go       │
└─────────────┘      └─────────────┘      └─────────────┘
                         │
┌─────────────┐      ┌─────────────┐      │
│ aurora-admin │────▶│  Nginx      │─────┘
│  (管理端)    │      │  (反向代理)  │
└─────────────┘      └─────────────┘
```

### 状态管理 (Pinia)

两个前端项目都使用 **Pinia** 进行状态管理：

| Store | 用途 | 持久化 |
|:------|:-----|:---------|
| `useAppStore` | 应用全局状态（主题、侧边栏、语言） | ✅ |
| `useUserStore` | 用户状态（登录信息、权限） | ✅ |
| `useCommentStore` | 评论状态（类型、分页） | ❌ |

**持久化配置** (`pinia-plugin-persistedstate`):
```typescript
// stores/app.ts
export const useAppStore = defineStore('app', {
  state: () => ({
    sidebarOpen: true,
    theme: 'light',
    locale: 'zh-CN'
  }),
  persist: {
    storage: sessionStorage,  // 或 localStorage
  }
})
```

### 路由系统 (Vue Router)

**路由守卫** (`src/router/guard/`):
- `authGuard.ts` - 登录状态检查
- `permissionGuard.ts` - 权限检查（管理端）
- `progressGuard.ts` - 页面加载进度条

**动态路由** (仅管理端):
```typescript
// src/router/modules/dynamicRoutes.ts
// 根据用户权限动态生成路由
export const generateDynamicRoutes = (permissions: string[]) => {
  // 根据权限过滤路由
}
```

### API 集成模式

两个前端均使用 **相对路径 `/api`** 访问后端，**不读取** `VITE_AURORA_PATH` 等自定义环境变量：

- **博客前台 `aurora-blog`**：`src/api/api.ts` 直接通过 `axios.get('/api/...')` / `axios.post('/api/...')` 调用。
- **后台 `aurora-admin-v3`**：`src/utils/request.ts` 创建 `axios.create({ baseURL: '/api', timeout: 10000 })`，请求拦截器从 `sessionStorage.getItem('token')` 读取 token 并写入 `Authorization: Bearer <token>`；响应拦截器在 `data.code !== 20000 && data.code !== 200` 时弹出 `ElMessage.error(data.message)`（业务失败时后端返回 `code: 0, flag: false`，因此能正常触发提示）。
- **开发环境转发**：两端 `vite.config.ts` 的 `server.proxy` 把 `/api` 代理到后端（仓库默认 `https://www.aqi125.cn`；本地联调 `aurora-go` 时改成 `http://127.0.0.1:8080` 后重启 `npm run dev`）。
- **生产环境转发**：由服务器 Nginx 将 `/api/` 反代到 `aurora-go:8080`（使用 Docker 动态 DNS `resolver 127.0.0.11 valid=10s` + 变量 `proxy_pass`，防止后端容器重建后 502）。

### 组件通信

**事件总线** (`mitt`):
```typescript
// src/utils/emitter.ts
import mitt from 'mitt'

export const emitter = mitt()
```

**使用示例**:
```vue
<!-- 组件 A: 触发事件 -->
<script setup>
import { emitter } from '@/utils/emitter'

const handleClick = () => {
  emitter.emit('article-password-verified')
}
</script>

<!-- 组件 B: 监听事件 -->
<script setup>
import { emitter } from '@/utils/emitter'
import { onMounted, onUnmounted } from 'vue'

const handleVerified = () => {
  // 重新获取文章
}

onMounted(() => {
  emitter.on('article-password-verified', handleVerified)
})

onUnmounted(() => {
  emitter.off('article-password-verified', handleVerified)
})
</script>
```

### 构建与部署

**开发模式**:
```bash
# aurora-blog
cd aurora-vue/aurora-blog
npm run dev  # http://localhost:5173

# aurora-admin-v3
cd aurora-vue/aurora-admin-v3
npm run dev  # http://localhost:8080
```

**生产构建**:
```bash
# 构建
npm run build

# 产物在 dist/ 目录
# 使用 Nginx 部署
```

**Docker 部署**:
```dockerfile
# Dockerfile 示例
FROM nginx:alpine

COPY dist/ /usr/share/nginx/html

COPY nginx.conf /etc/nginx/nginx.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
```

### 前端详细文档

- **aurora-blog 详细文档**: [aurora-vue/aurora-blog/README.md](../aurora-vue/aurora-blog/README.md)
- **aurora-admin-v3 详细文档**: [aurora-vue/aurora-admin-v3/README.md](../aurora-vue/aurora-admin-v3/README.md)

---

### 🎨 前端统一设计规范（2026-12 审美统一后）

两个前端均已收敛为单一主题 Token 体系，**改样式优先改 Token / 全局规范层，不要在业务组件里硬编码异色值**：

- **博客前台 `aurora-blog`（Aurora Neon Tech）**：
  - Token 定义在 `src/styles/theme-variables.scss` 的 `.theme-light` / `.theme-dark`（挂在 `body` 上，因此 teleport 到 `body` 的弹窗、抽屉与页面内卡片同源同色）；`:root` 仅放字体、圆角、`--main-gradient` 等无关明暗的常量。
  - 品牌主渐变 `--main-gradient: linear-gradient(130deg, #24c6dc, #5433ff 41.07%, #ff0099 76.05%)` 用于横幅/Logo/胶囊激活态；文字与交互强调统一用 `--text-accent`（浅 `#0e9bb8` / 深 `#24c6dc`），实心按钮文字用 `--accent-contrast`。
  - 关键尺度：`--radius-card: 16px`、`--radius-control: 10px`、`--card-border`、`--card-shadow` / `--card-shadow-hover`、`--glass-bg` / `--glass-blur`。
  - `App.vue` 不再向 `#App-Container` 内联覆盖 `--text-accent`；`src/main.ts` 按 `normalize.css` → `element-plus/dist/index.css` → `@/styles/index.scss` 顺序加载，代码高亮只使用 `prism-aurora-future.css`（变量已加 `--prism-` 前缀避免污染全局）。
- **后台 `aurora-admin-v3`（Aurora Console Tech）**：
  - 样式只引入一次：`src/main.ts` 引入 `variables.css`、`components.css`，`App.vue` 按序引入 `geek-animations.css`、`geek-admin.css`（`geek-admin.css` 放最后作为桌面统一规范层，移动端媒体查询放在文件末尾）。
  - 主色 `--primary: #3B82F6` 与 Element Plus `--el-color-primary`（及 `color-mix` 生成的 `light-3/5/7/8/9`、`dark-2` 色阶）同源；强调色设置统一通过 `src/utils/themeColor.ts` 的 `applyAccentColor` / `resetAccentColor` 写入 `--primary`、`--el-color-primary`、`--primary-light`、`--primary-glow` 等，业务代码不要直接写 `--el-color-primary` 或硬编码 `#409EFF`。
  - 表面层级：浅色画布 `--bg-deep`（`#F4F6FA`）→ 卡片 `--bg-base`（`#FFFFFF`）→ 表头/次表面 `--bg-surface`（`#F8FAFC`）；深色画布 `#0F172A` → 卡片 `#1B2336` → 浮层 `#272F42`。
  - 圆角/高度：主卡片 `14px`、弹窗 `16px`、控件 `8px`；桌面按钮 `38px`、输入框 `40px`、侧栏菜单 `44px`、顶栏标签 `32px`（激活与非激活同高）。

**必须遵守的 Vue 3 / Element Plus 2.14 避坑约束：**
1. **深度选择器写 `:deep(...)`，严禁写 `::deep(...)`**：双冒号 `::deep` 在 Vue 3 中不会被编译而原样输出到 CSS，浏览器会将其当作非法伪元素选择器整段丢弃（此前曾导致后台 23 条菜单/面包屑样式完全失效）。
2. **scoped 样式中不要裸写 `:global(...)` 或全局 `html` 选择器**：如需要按主题覆盖，写 `.theme-light .portfolio-card`（编译为 `.theme-light .portfolio-card[data-v-xxx]`），不要写成会编译出裸 `html:not(.dark)` 的形式污染画布背景。
3. **Element Plus 2.14 已移除 `custom-class` 与 `el-switch` 的 `active-color` 属性**：自定义弹窗/抽屉类名直接写 `class="elegant-dialog"`（透传到根节点），开关颜色通过 CSS 变量（`--el-switch-on-color`）或全局 `.el-switch` 规则控制。
4. **Grid/Flex 子项防撑宽**：含长 URL 或连续英文文本的列表/卡片列，父网格用 `minmax(0, 1fr)`（Tailwind `grid-cols-1` 已带）或给子项加 `min-width: 0`；正文长词断行用 `overflow-wrap: anywhere/break-word` + `word-break: normal`，不要用 `word-break: break-all` 切碎英文单词。

### 🔐 前端鉴权与加密文章访问约定

- **管理后台登录态**：`POST /api/users/login`（JSON 或表单 `username`、`password`）返回 `data.token` 与用户信息。`src/stores/user.ts` 把 `token` 存入 `sessionStorage`（请求头 `Authorization: Bearer <token>`），用户信息与菜单通过 Pinia 持久化到 `sessionStorage`。用户角色在登录时由后端从数据库 `t_user_role` 实时查询并写入 Redis Session（`login_user` Hash），不再硬编码 `admin`。
- **博客前台加密文章（`status = 2`）**：输入密码调用 `POST /api/articles/access`（body `{"articleId": "214", "articlePassword": "..."}`，兼容字符串 ID），成功返回 `{ verified: true, accessToken: "<HMAC凭证>" }`。前端将该凭证存入 `userStore.articleTokens`（按文章 ID 索引），后续请求 `GET /api/articles/:id` 时通过请求头 **`X-Article-Access-Token`** 携带；后端校验凭证（绑定文章 ID + 客户端 IP + 2 小时有效期，HMAC-SHA256 签名密钥复用 `jwt.secret`）通过后才返回完整正文，否则正文脱敏。公开文章列表只返回 `status = 1` 的公开文章。

---

## 📋 功能模块

### 🏠 前台功能

| 模块 | 功能 |
|:-----|:-----|
| 📄 文章 | Markdown 渲染、代码高亮、目录导航、Mermaid 图表、LaTeX 公式 |
| 🏷️ 标签 | 标签云、标签筛选 |
| 📂 分类 | 文章分类浏览 |
| 🗂️ 归档 | 按时间线归档 |
| 💬 留言板 | 话题留言、表情回复 |
| 📸 相册 | 照片墙、灯箱预览 |
| 🔗 友链 | 友情链接展示、申请 |
| 📢 说说 | 简短动态发布 |
| 🔍 搜索 | Elasticsearch 全文检索 |
| 🌙 主题 | 深色/浅色切换 |
| 🌍 国际化 | 中/英双语 |
| 📱 移动端 | 响应式布局、手势交互优化 |

### ⚙️ 后台功能

| 模块 | 功能 |
|:-----|:-----|
| 📝 文章管理 | 发布/编辑/删除、Markdown 编辑器、标签/分类 |
| 🏷️ 标签管理 | 增删改查、批量操作 |
| 📂 分类管理 | 增删改查、层级管理 |
| 💬 评论管理 | 审核/删除/搜索 |
| 🔗 友链管理 | 增删改查、上下架 |
| 📸 相册管理 | 创建相册、上传照片、回收站 |
| 📢 说说管理 | 发布/编辑/删除 |
| 👤 用户管理 | 用户列表、角色分配 |
| 🛡️ 角色权限 | RBAC 权限控制、菜单/按钮级权限 |
| 📋 菜单管理 | 动态路由、菜单配置 |
| 📊 资源管理 | 文件上传/管理 |
| ⏰ 定时任务 | Cron 可视化配置、执行日志 |
| 🌐 网站配置 | 基本信息、社交链接、功能开关 |
| 🎨 主题设置 | 深色/浅色/自定义主题、个性化配置 |
| 🔍 全局搜索 | Ctrl+K 全局搜索 |
| 📈 数据面板 | 访问统计、文章数据 |

---

## 🚀 快速开始

### 环境要求

| 组件 | 版本要求 | 必需 |
|:-----|:---------|:----:|
| JDK | 25+ | ✅ (Java 后端) |
| Go | 1.27.5+ | ✅ (Go 后端) |
| Node.js | 26.14.0+ (npm 11.21.3+) | ✅ (前端) |
| MySQL | 8.4+ | ✅ |
| Redis | 8.0+ | ✅ |
| RabbitMQ | 4.0+ | ✅ |
| Elasticsearch | 9.x | ⚠️ (可选,搜索功能) |
| RustFS | 1.0+ | ⚠️ (可选,对象存储,S3 兼容,MinIO 亦可) |

> 💡 **快速体验**: 使用 Docker Compose 可一键启动所有中间件,无需手动安装!

---

### 方式 1: Docker Compose 一键部署 (推荐)

#### Java 后端 + 前端

```bash
# 1. 克隆项目
git clone https://github.com/your-repo/aurora-master.git
cd aurora-master

# 2. 启动所有服务 (MySQL + Redis + RabbitMQ + ES + RustFS + Nginx)
cd aurora-springboot
docker compose up -d

# 3. 导入数据库
docker exec -i aurora-mysql mysql -uroot -p123456 aurora < ../aurora.sql

# 4. 访问
# 前台: http://localhost
# 后台: http://localhost:8081
```

#### Go 后端 + 前端（当前生产架构）

`aurora-go/docker-compose-go.yml` 采用 **V2 编排格式（已无 `version:` 字段）**。其中 `aurora-go` 服务以 `alpine:3.25.1` 为基础运行镜像，通过 bind mount 挂载宿主机预编译的静态二进制 `/opt/aurora/app/aurora-server` 与配置 `/opt/aurora/app/configs`。

```bash
# 1. 本地或 CI 交叉编译静态二进制（Go 1.27.5）
cd aurora-go
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o aurora-server ./cmd/server

# 2. 将二进制放到编排宿主机目录（默认 /opt/aurora/app/aurora-server）
#    并准备 .env（参考 aurora-go/.env.example）与 /opt/aurora/app/configs/config.yaml

# 3. 全新环境启动完整 Go 栈（首次部署）
docker compose -p aurora -f aurora-go/docker-compose-go.yml up -d

# ⚠️ 生产环境日常只更新 Go 后端时，务必加 --no-deps，避免触发 redis/nginx 同名容器冲突：
docker compose -p aurora -f /opt/aurora/docker-compose-go.yml up -d --no-deps --force-recreate aurora-go
# 若只是替换了 /opt/aurora/app/aurora-server 二进制（未改环境变量），直接 docker restart aurora-go 即可

# 4. 访问
# 前台: http://localhost（或对应域名）
# 后台: 独立子域名或端口映射（当前生产为 https://admin.aqi125.cn）
```

> 📘 当前生产服务器的容器管理边界（哪些容器在 compose 项目 `aurora` 中、哪些独立运行）、原地静态替换步骤和回滚命令，详见 [`项目部署文档.md`](项目部署文档.md) 第 10 章与 [`aurora-go/README.md`](aurora-go/README.md)。

### 方式 2: 手动部署 (开发模式)

#### 步骤 1: 准备数据库

```bash
# 登录 MySQL
mysql -u root -p

# 创建数据库
CREATE DATABASE aurora CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;

# 导入表结构和初始数据
exit
mysql -u root -p aurora < aurora.sql
```

#### 步骤 2: 配置中间件

**MySQL**:
```bash
# 确保 MySQL 运行在 3306 端口
# 用户名: root, 密码: 123456 (可修改)
```

**Redis**:
```bash
# 确保 Redis 运行在 6379 端口
# 无密码 (可在配置中修改)
```

**RabbitMQ**:
```bash
# 启动 RabbitMQ
docker run -d --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  rabbitmq:4.3.6-management

# 默认用户: guest, 密码: guest
```

**Elasticsearch** (可选):
```bash
# 启动 Elasticsearch
docker run -d --name elasticsearch \
  -p 9200:9200 \
  -e "discovery.type=single-node" \
  -e "xpack.security.enabled=false" \
  -e "ES_JAVA_OPTS=-Xms128m -Xmx192m" \
  --memory 1g \
  elasticsearch:9.5.3

# 验证
curl http://localhost:9200
```

**RustFS** (可选, S3 兼容对象存储):
```bash
# 启动 RustFS (凭据环境变量为 RUSTFS_ACCESS_KEY / RUSTFS_SECRET_KEY)
docker run -d --name rustfs \
  -p 9000:9000 \
  -p 9001:9001 \
  -e "RUSTFS_ACCESS_KEY=minioadmin" \
  -e "RUSTFS_SECRET_KEY=minioadmin" \
  -v /opt/rustfs/data:/data \
  rustfs/rustfs:1.0.0

# 数据卷属主: 容器以非 root UID 10001 运行, 需 chown -R 10001:10001
```

#### 步骤 3: 启动后端

**选项 A: Spring Boot 后端**

```bash
cd aurora-springboot

# 1. 修改配置
# 编辑 src/main/resources/application-prod.yml
# 填入数据库密码、Redis 密码等敏感信息

# 2. 编译打包
mvn clean package -DskipTests

# 3. 运行
java -jar target/aurora-springboot-0.0.1.jar --spring.profiles.active=prod

# 或使用 Maven 插件运行 (开发模式)
mvn spring-boot:run -Dspring-boot.run.profiles=dev
```

**选项 B: Go 后端**

```bash
cd aurora-go

# 1. 安装依赖
go mod download

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env 填入数据库密码等

# 3. 运行
go run cmd/server/main.go --config configs/config.yaml

# 或使用 Makefile
make run

# 交叉编译 (Windows → Linux)
make build-linux
```

#### 步骤 4: 启动前端

两端 `package.json` 的 `engines` 均要求 **Node.js `>=26.14.0`、npm `>=11.21.3`**（脚本只有 `dev` / `build` / `preview`，没有旧 Vue CLI 的 `serve`）。

```bash
# 1. 博客前台 aurora-blog（默认 http://localhost:5173）
cd aurora-vue/aurora-blog
npm ci        # 或 npm install
npm run dev

# 生产构建
npm run build # 输出 dist/

# 2. 管理后台 aurora-admin-v3（vite.config.ts 中配置端口 8080，即 http://localhost:8080）
cd ../aurora-admin-v3
npm ci
npm run dev
npm run test:run # 运行单元测试（当前 6 个文件 51 项全部通过）
npm run build   # 输出 dist/（同时生成 .gz 预压缩文件）
```

> 前端通过相对路径 `/api` 请求后端：本地连本地后端时，修改各自 `vite.config.ts` 中 `server.proxy['/api'].target` 为 `http://127.0.0.1:8080`。
> ⚠️ 不要对生产服务器运行博客的 `npm run deploy`：`deploy.js` 是历史遗留脚本，硬编码 `rm -rf /usr/local/vue/blog` 并使用 `VUE_APP_*` 环境变量，与当前 `/opt/aurora/vue/blog` 的 Docker bind mount 部署结构不兼容。

### 方式 3: 生产环境部署

#### Nginx 反向代理配置

生产环境前台与后台使用**两个独立域名/子域名**分别映射静态目录（容器内路径 `/usr/share/nginx/blog` 与 `/usr/share/nginx/admin`）：

```nginx
# http 块需配置：resolver 127.0.0.11 valid=10s ipv6=off;（Docker 动态 DNS，防上游容器重建后 502）
server {
    listen 443 ssl;
    server_name www.aqi125.cn;

    # ssl_certificate / ssl_certificate_key 略

    location /api/ {
        set $up_ago aurora-go:8080;
        proxy_pass http://$up_ago;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 30s;
    }

    # 若主域名与短链服务共存：已知单段 SPA 路由必须写在短链正则之前（Nginx 正则按书写顺序优先匹配）
    location ~ ^/(about|archives|tags|talks|friends|message|login|404)$ {
        root /usr/share/nginx/blog;
        try_files $uri /index.html;
    }

    location / {
        root /usr/share/nginx/blog;
        index index.html;
        try_files $uri $uri/ /index.html;
    }
}

server {
    listen 443 ssl;
    server_name admin.aqi125.cn;

    location /api/ {
        set $up_ago2 aurora-go:8080;
        proxy_pass http://$up_ago2;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        root /usr/share/nginx/admin;
        index index.html;
        try_files $uri $uri/ /index.html;
    }
}
```

> 完整线上参考配置（含 `ws.aqi125.cn` 对象存储反代、短链规则顺序、`conf.d/*.conf` 说明）见 [`aurora-go/docs/ops/nginx.conf.server`](aurora-go/docs/ops/nginx.conf.server)。后台不要部署在 `/admin` 子路径下（Vite 产物资源默认从根 `/assets/` 引用）。

#### 使用 systemd 管理 Go 后端（非 Docker 裸机部署备选；当前线上使用 Docker Compose 运行 `aurora-go`）

```bash
# 1. 创建服务文件
sudo tee /etc/systemd/system/aurora-go.service <<EOF
[Unit]
Description=Aurora Go Backend
After=network.target mysql.service redis.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/aurora/go
ExecStart=/opt/aurora/go/aurora-server --config configs/config.yaml
Restart=always
RestartSec=10s
Environment="TZ=Asia/Shanghai"

[Install]
WantedBy=multi-user.target
EOF

# 2. 启动服务
sudo systemctl daemon-reload
sudo systemctl enable aurora-go
sudo systemctl start aurora-go

# 3. 查看日志
sudo journalctl -u aurora-go -f
```

---

### 验证部署

```bash
# 1. 后端健康检查（返回 HTTP 200）
curl -f http://localhost:8080/health

# 2. 测试登录（路径为 /api/users/login，支持 JSON 或表单编码）
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"username":"你的账号","password":"你的密码"}'
# 成功响应：{"code":200,"flag":true,"data":{"token":"eyJ...","id":...,"username":"...","nickname":"..."}}

# 3. 访问前台（开发模式默认 5173）
open http://localhost:5173

# 4. 访问后台（开发模式 vite.config.ts 配置端口 8080）
open http://localhost:8080
```

---

## 📖 使用示例

### cURL 示例

#### 1. 用户登录

```bash
# 登录获取 JWT Token（支持 application/json 或 application/x-www-form-urlencoded）
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "your_account",
    "password": "your_password"
  }'

# 成功响应示例（注意字段为 data.token，角色 roles 写入 Redis Session 而非嵌套 user 对象）:
# {
#   "code": 200,
#   "flag": true,
#   "data": {
#     "id": 1,
#     "userInfoId": 1,
#     "email": "user@example.com",
#     "loginType": 1,
#     "username": "your_account",
#     "nickname": "管理员",
#     "avatar": "https://...",
#     "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
#   }
# }
# 失败响应示例（HTTP 状态码仍为 200）：{"code":0,"flag":false,"message":"用户名或密码错误"}
```

#### 2. 获取文章列表 (公开)

```bash
# 无需认证即可访问
curl -X GET "http://localhost:8080/api/articles?current=1&size=10" \
  -H "Content-Type: application/json"

# 带关键词搜索
curl -X GET "http://localhost:8080/api/articles?keyword=Go语言&current=1&size=10" \
  -H "Content-Type: application/json"
```

#### 3. 发布文章 (需要认证)

```bash
# 使用获取的 Token
TOKEN="your_jwt_token_here"

curl -X POST http://localhost:8080/api/admin/articles \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "articleTitle": "Go语言入门指南",
    "articleContent": "# Go语言简介\n\nGo是一门开源编程语言...",
    "articleCover": "https://example.com/cover.jpg",
    "categoryId": 1,
    "tagName": ["Go", "后端"],
    "status": 1,
    "isTop": false,
    "isFeatured": false,
    "type": 1
  }'
```

#### 4. 上传图片 (需要认证，需后台权限)

```bash
# 上传文章封面或正文图片（multipart 字段名 file）
curl -X POST http://localhost:8080/api/admin/articles/images \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/image.jpg"

# 通用文件上传也可用 POST /api/admin/upload（字段同为 file）
# 响应示例（FileUploadDTO）：文件大小上限 10MB
# {
#   "code": 200,
#   "flag": true,
#   "data": {
#     "url": "https://ws.aqi125.cn/aurora/uploads/xxx.jpg",
#     "filename": "image.jpg",
#     "size": 102400
#   }
# }
```

#### 5. 搜索文章

```bash
# MySQL 搜索模式
curl -X GET "http://localhost:8080/api/articles/search?keyword=Gin&mode=mysql" \
  -H "Content-Type: application/json"

# Elasticsearch 搜索模式 (推荐)
curl -X GET "http://localhost:8080/api/articles/search?keyword=Go语言&mode=es" \
  -H "Content-Type: application/json"
```

---

### JavaScript/TypeScript 示例

```typescript
// api-client.ts
class AuroraAPI {
  private baseURL: string;
  private token: string | null = null;

  constructor(baseURL: string = 'http://localhost:8080') {
    this.baseURL = baseURL;
  }

  // 登录
  async login(username: string, password: string): Promise<string> {
    const response = await fetch(`${this.baseURL}/api/users/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });

    const data = await response.json();
    if (!data.flag) {
      throw new Error(data.message || '登录失败');
    }

    this.token = data.data.token;
    return this.token;
  }

  // 获取文章列表
  async getArticles(params: {
    current?: number;
    size?: number;
    keyword?: string;
    categoryId?: number;
  } = {}) {
    const query = new URLSearchParams();
    if (params.current) query.set('current', params.current.toString());
    if (params.size) query.set('size', params.size.toString());
    if (params.keyword) query.set('keyword', params.keyword);
    if (params.categoryId) query.set('categoryId', params.categoryId.toString());

    const response = await fetch(
      `${this.baseURL}/api/articles?${query.toString()}`
    );
    return response.json();
  }

  // 发布文章 (需要认证)
  async createArticle(article: {
    articleTitle: string;
    articleContent: string;
    categoryId: number;
    tagName?: string[];
    status?: number;
  }) {
    if (!this.token) throw new Error('请先登录');

    const response = await fetch(`${this.baseURL}/api/admin/articles`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${this.token}`,
      },
      body: JSON.stringify(article),
    });

    return response.json();
  }
}

// 使用示例
async function main() {
  const api = new AuroraAPI();

  // 登录
  await api.login('admin', '123456');

  // 获取文章列表
  const articles = await api.getArticles({ current: 1, size: 10 });
  console.log('文章列表:', articles);

  // 发布文章
  const result = await api.createArticle({
    articleTitle: 'TypeScript 入门指南',
    articleContent: '# TypeScript 简介\n\nTypeScript 是 JavaScript 的超集...',
    categoryId: 1,
    tagName: ['TypeScript', '前端'],
    status: 1,
  });
  console.log('发布结果:', result);
}

main();
```

---

### Vue 3 前端集成示例

```vue
<!-- ArticleList.vue -->
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getArticleList } from '@/api/article'
import type { Article } from '@/types/article'

const articles = ref<Article[]>([])
const loading = ref(false)

const fetchArticles = async () => {
  loading.value = true
  try {
    const res = await getArticleList({ current: 1, size: 10 })
    if (res.code === 200 && res.flag) {
      articles.value = res.data.records
    }
  } catch (error) {
    console.error('获取文章列表失败:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchArticles()
})
</script>

<template>
  <div class="article-list">
    <div v-if="loading" class="loading">加载中...</div>
    <div v-else class="articles">
      <div v-for="article in articles" :key="article.id" class="article-card">
        <img :src="article.articleCover" :alt="article.articleTitle" />
        <h2>{{ article.articleTitle }}</h2>
        <p>{{ article.articleContent.substring(0, 100) }}...</p>
        <div class="meta">
          <span>浏览: {{ article.viewCount }}</span>
          <span>点赞: {{ article.likeCount }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
```

```typescript
// api/article.ts
import request from '@/utils/request'
import type { ArticleListResponse } from '@/types/article'

export const getArticleList = (params: {
  current: number
  size: number
  keyword?: string
}) => {
  return request.get<ArticleListResponse>('/api/articles', { params })
}

export const createArticle = (data: FormData) => {
  return request.post('/api/admin/articles', data, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}
```

---

## 🤝 贡献指南

感谢你对 Aurora 项目的关注!我们欢迎任何形式的贡献。

### 📋 目录

1. [行为准则](#行为准则)
2. [如何贡献](#如何贡献)
3. [报告 Bug](#报告-bug)
4. [提出功能建议](#提出功能建议)
5. [提交代码](#提交代码)
6. [代码规范](#代码规范)
7. [提交信息格式](#提交信息格式)

---

### 行为准则

参与本项目的所有贡献者均须遵守以下准则:

- **尊重他人**: 使用友好、包容的语言
- **接受建设性批评**: 以专业态度对待反馈
- **关注问题本身**: 对事不对人
- **维护社区和谐**: 禁止骚扰、歧视、攻击性言论

---

### 如何贡献

#### 1. Fork 项目仓库

```bash
# 在 GitHub 上 Fork 项目后,克隆你的 Fork
git clone https://github.com/your-username/aurora-master.git
cd aurora-master

# 添加上游仓库
git remote add upstream https://github.com/original-owner/aurora-master.git
```

#### 2. 创建功能分支

```bash
# 从 main 分支创建新分支
git checkout main
git pull upstream main
git checkout -b feat/add-comment-notification
```

#### 3. 进行开发

**后端 (Java)**:
```bash
cd aurora-springboot
mvn clean compile
# 编写代码并添加测试
mvn test
```

**后端 (Go)**:
```bash
cd aurora-go
go mod download
# 编写代码并添加测试
make test
make lint
```

**前台 (Vue 3)**:
```bash
cd aurora-vue/aurora-blog
npm install
# 编写代码
npm run dev
npm run lint
```

**后台 (Vue 3)**:
```bash
cd aurora-vue/aurora-admin-v3
npm install
# 编写代码
npm run dev
npm run lint
```

#### 4. 提交代码

```bash
# 提交前运行格式化
# Java: 使用 IDE 的格式化功能
# Go: make fmt
# Vue: npm run lint -- --fix

# 提交 (使用 Conventional Commits 格式)
git add .
git commit -m "feat: add comment reply notification feature"

# 推送到你的 Fork
git push origin feat/add-comment-notification
```

#### 5. 创建 Pull Request

- 在 GitHub 上创建 PR
- 填写 PR 模板
- 等待代码审查

---

### 报告 Bug

#### 在提交 Issue 前,请确认:

- [ ] 已搜索现有 Issues,确认没有重复
- [ ] 使用的是最新版本
- [ ] 提供了完整的复现步骤

#### Issue 模板

```markdown
**Bug 描述**
简明描述遇到的问题

**复现步骤**
1. 执行 '...'
2. 配置 '...'
3. 看到错误

**预期行为**
描述你期望发生什么

**实际行为**
描述实际发生了什么

**环境信息**
- OS: [e.g., Windows 11, Ubuntu 22.04]
- 后端: [e.g., Spring Boot 4.1.0, Go 1.27]
- 前端: [e.g., Vue 3.4]
- 数据库: [e.g., MySQL 8.0]

**日志输出**
粘贴相关错误日志 (如有)

**截图**
如果适用,添加截图
```

---

### 提出功能建议

我们欢迎新功能建议!请在使用 Issues 提交时包含:

- **功能描述**: 清晰描述你希望添加的功能
- **使用场景**: 解释为什么需要这个功能
- **替代方案**: 描述你考虑过的其他方案
- **示例**: 如果可能,提供伪代码或示例

---

### 提交代码

#### 分支命名规范

| 类型 | 前缀 | 示例 |
|------|------|------|
| 新功能 | `feat/` | `feat/add-github-oauth` |
| Bug 修复 | `fix/` | `fix/login-token-expiry` |
| 文档 | `docs/` | `docs/update-api-reference` |
| 性能优化 | `perf/` | `perf/optimize-article-query` |
| 重构 | `refactor/` | `refactor/simplify-handler` |
| 测试 | `test/` | `test/add-user-service-tests` |

#### Pull Request 规范

**PR 标题格式** (遵循 Conventional Commits):

```
feat: add GitHub OAuth login support
fix: resolve article pagination issue
docs: update API documentation for /upload endpoint
perf: optimize Elasticsearch query performance
```

**PR 描述模板**:

```markdown
## 变更类型
- [ ] Bug 修复
- [ ] 新功能
- [ ] 性能优化
- [ ] 重构
- [ ] 文档更新
- [ ] 测试更新

## 变更描述
详细描述本次变更的内容

## 关联 Issue
Closes #123
Relates to #456

## 测试计划
描述如何测试这些变更

## 检查清单
- [ ] 代码符合项目规范
- [ ] 已添加必要的测试
- [ ] 所有测试通过
- [ ] 已更新相关文档
- [ ] 没有产生新的警告
```

---

### 代码规范

#### Java 代码规范 (Spring Boot)

1. **遵循阿里巴巴 Java 开发手册**
   - 使用 IDEA 的 Alibaba Java Coding Guidelines 插件
   - 命名规范: 类名 `UpperCamelCase`, 方法名 `lowerCamelCase`

2. **注释规范**
   ```java
   /**
    * 根据用户ID获取用户信息
    *
    * @param userId 用户ID
    * @return 用户信息
    * @throws UserNotFoundException 用户不存在时抛出
    */
   public User getUserByID(Long userId) throws UserNotFoundException {
       // 实现
   }
   ```

3. **错误处理**
   ```java
   // ✅ 正确: 使用自定义异常
   try {
       return userRepository.findById(userId)
           .orElseThrow(() -> new UserNotFoundException("用户不存在: " + userId));
   } catch (Exception e) {
       log.error("获取用户失败", e);
       throw e;
   }
   
   // ❌ 错误: 忽略异常
   try {
       return userRepository.findById(userId).get();
   } catch (Exception e) {
       // 空catch块
   }
   ```

#### Go 代码规范

1. **遵循 Go 官方规范**
   - 使用 `gofmt` 或 `goimports` 格式化代码
   - 运行 `make fmt` before提交

2. **命名规范**
   ```go
   // ✅ 正确示例
   type UserService interface {}
   func GetUserByID(id int64) (*User, error) {}
   var userCount int
   
   // ❌ 错误示例
   type userService interface {}
   func getuserbyid(id int64) (*User, error) {}
   var user_count int
   ```

3. **错误处理**
   ```go
   // ✅ 正确: 显式处理错误
   user, err := userService.GetUserByID(ctx, userID)
   if err != nil {
       return nil, fmt.Errorf("failed to get user: %w", err)
   }
   
   // ❌ 错误: 忽略错误
   user, _ := userService.GetUserByID(ctx, userID)
   ```

#### Vue 3 代码规范

1. **使用 Composition API**
   ```vue
   <script setup lang="ts">
   import { ref, computed } from 'vue'
   
   // ✅ 使用 ref/reactive 管理状态
   const count = ref(0)
   const doubled = computed(() => count.value * 2)
   
   // ✅ 使用 async/await
   const fetchData = async () => {
     loading.value = true
     try {
       const data = await api.getData()
       // 处理数据
     } finally {
       loading.value = false
     }
   }
   </script>
   ```

2. **TypeScript 类型定义**
   ```typescript
   // ✅ 定义清晰的接口
   interface Article {
     id: number
     title: string
     content: string
     createTime: string
   }
   
   // ✅ 使用类型提示
   const articles = ref<Article[]>([])
   ```

---

### 提交信息格式

遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范:

#### 提交类型

| 类型 | 说明 | 示例 |
|------|------|------|
| `feat` | 新功能 | `feat: add user registration API` |
| `fix` | Bug 修复 | `fix: resolve token expiry issue` |
| `docs` | 文档更新 | `docs: update API.md with new endpoints` |
| `style` | 代码格式 (不影响功能) | `style: format code with gofmt` |
| `refactor` | 重构 | `refactor: simplify error handling in service` |
| `perf` | 性能优化 | `perf: optimize article list query` |
| `test` | 测试相关 | `test: add unit tests for UserService` |
| `chore` | 构建/工具相关 | `chore: upgrade spring boot to 4.1.0` |

#### 提交格式

```
<type>(<scope>): <subject>

<body>

<footer>
```

**示例**:

```commit
feat(auth): add GitHub OAuth login support

- Add GitHub OAuth strategy
- Update User model to store GitHub ID
- Add migration for github_id column

Closes #123
```

```commit
fix(article): resolve pagination issue when page size is 0

When size=0 was passed, the API returned all records instead of
returning a validation error. Now returns 400 with error message.

Fixes #456
```

---

### 社区

- **讨论区**: [GitHub Discussions](https://github.com/your-repo/aurora-master/discussions)
- **QQ 群**: 338371628
- **邮箱**: admin@aqi125.cn

---

### 致谢

感谢所有贡献者的付出! ❤️

---

## 📦 部署

> **2026-12-23 当前生产基线**：后端运行 `aurora-go`（Go 1.27.5 编译，容器内运行镜像 `alpine:3.25.1`，纳入 Compose 项目 `aurora` 的 `docker-compose-go.yml` 管理）；前端 Node 26.14.0 / Vite 8.0.12 / Element Plus 2.14.0，静态产物位于宿主机 `/opt/aurora/vue/blog` 与 `/opt/aurora/vue/admin`（bind mount 至 `aurora-nginx` 容器）。详见 [`项目部署文档.md`](项目部署文档.md) 第 10 章。


> 📖 详见项目中的 **部署文档**

---

## 📋 后续计划

- [x] 🔄 Go 版本重构
- [ ] 🤖 接入 Agent — tRPC-Agent-Go 完善
- [ ] 📦 前后端一体化 Docker Compose 编排
- [ ] 🧪 Go 后端测试覆盖率提升
- [ ] 📱 PWA 支持

---

## 💬 交流群

| 📱 社群 | 🔢 号码 |
|:--------|:--------|
| 💬 QQ 群 | **338371628** |

---

## 🙏 鸣谢

感谢 [linhaojun857](https://github.com/linhaojun857) 提供的 Aurora 原版代码。

---

<div align="center">


</div>
