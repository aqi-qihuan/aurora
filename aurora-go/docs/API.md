# Aurora Go - API 接口文档

> **版本**：2.0（2026-12-23 对照 `internal/handler/router.go` 及当前 VO/DTO 代码核对重写）  
> **本地基础路径**：`http://localhost:8080/api`  
> **线上基础路径**：`https://www.aqi125.cn/api`（管理后台亦可通过 `https://admin.aqi125.cn/api` 访问同一后端）  
> **健康检查**：`GET /health`（根路径，不带 `/api` 前缀，无需认证，正常返回 HTTP 200）

---

## 目录

1. [全局说明](#1-全局说明)
2. [公开 API（无需认证）](#2-公开-api无需认证)
3. [登录用户 API（`/api`，需 JWT）](#3-登录用户-apiapi需-jwt)
4. [后台管理 API（`/api/admin`，需 JWT + RBAC）](#4-后台管理-apiapiadmin需-jwt--rbac)
5. [重点接口参数与响应详情](#5-重点接口参数与响应详情)
6. [上传接口与文件约束](#6-上传接口与文件约束)
7. [AI Agent 模块（可选）](#7-ai-agent-模块可选)
8. [错误响应与内部语义码](#8-错误响应与内部语义码)

---

## 1. 全局说明

### 1.1 认证与会话机制

需要认证的接口在请求头携带：

```text
Authorization: Bearer <JWT_TOKEN>
```

- **JWT 与 Redis Session 双重校验**：后端使用 `HS256` 签名 JWT（有效期由 `jwt.expire_time` / `AURORA_JWT_EXPIRE_TIME` 控制，默认 `168` 小时），同时将完整用户详情 `UserDetailsDTO` 写入 Redis Hash **`login_user`**（field 为用户认证 ID `UserAuth.id`）。请求到达时除了校验 JWT 签名，还会从 Redis Session 取出用户详情——**登出或 Session 过期后，即使 JWT 字符串本身未到期也无法通过认证**。
- **角色来源与 RBAC**：用户角色在登录或 QQ OAuth 登录时通过数据库 `t_user_role` 实时查询（`GetUserRoleNames`），写入 Session 的 `roles` 字段（数组，如 `["user", "admin"]`）。`/api/admin/**` 路由组依次经过 `JWTAuthEnhanced` → `RBAC` → `AccessLog` 中间件：
  - 角色支持逗号拼接的多角色字符串，只要包含 `admin`（超级管理员）即自动放行；
  - 非超管按接口资源权限（`t_resource` / `t_role_resource` 关联）与菜单权限校验。
- **路由分组**（`router.go`）：
  - `/api`（公开组）：无需 Token；
  - `/api`（受保护组，挂 `JWTAuth()`）：必须登录；
  - `/api/admin`（挂 `JWTAuthEnhanced` + `RBAC` + `AccessLog`）：需后台管理权限；
  - `/api/agent`（可选模块，仅在 `agent.enabled=true` 时启用）：需 JWT，且受 Agent 开关控制。

### 1.2 统一响应格式 `ResultVO`（重要）

后端所有业务响应的 **HTTP 状态码均为 `200`**（业务错误也返回 HTTP 200，配合 `flag` 字段区分）：

- **成功响应**：

```json
{
  "code": 200,
  "flag": true,
  "data": { }
}
```

  - `data` 标签为 `omitempty`，当数据为 `nil` 时响应 JSON 中**可能没有 `data` 键**；带消息的接口（如 `SuccessWithMessage`）还会带 `"message": "..."`。

- **失败响应**：

```json
{
  "code": 0,
  "flag": false,
  "message": "具体错误原因"
}
```

> ⚠️ **客户端注意**：`internal/util/response_util.go` 的 `Fail` 函数在构造 `ResultVO` 时只填了 `Flag: false` 和 `Message`（没有回填传入的 `code`），因此失败响应里 JSON 字段 **`code` 恒为 `0`**。
> - 调用方**应以 `flag === false`（或 `code !== 200`）判断失败**，用 `message` 展示提示，不要依赖 HTTP 状态码或 `code` 数值区分业务错误。
> - 后台前端 `src/utils/request.ts` 的响应拦截器判断 `data.code !== 20000 && data.code !== 200` 时会弹出 `data.message`；博客前台代码多用 `data.flag` 判断。

### 1.3 分页与 `statusCounts`

- 分页查询参数（`util.PageQuery` 统一读取）：

| 参数 | 类型 | 默认值 | 规则 |
|:-----|:-----|:-------|:-----|
| `current` | int | 1 | 严格十进制整数解析；非数字或负数回退默认 1，最小为 1 |
| `size` | int | 10 | 严格十进制整数解析；非数字或负数回退默认 10，自动收敛到 `1..100` |

- 通用筛选参数（后台列表 `dto.ConditionVO`，通过 query 绑定）：

| 参数 | 类型 | 说明 |
|:-----|:-----|:-----|
| `keywords` | string | 关键词筛选（注意复数键名 `keywords`；搜索接口同时兼容 `keyword`） |
| `status` | int | 状态筛选 |
| `isReview` | int | 评论审核状态筛选（`0`/`1`） |
| `type` | int | 类型筛选 |
| `categoryId` | uint | 分类 ID 筛选 |
| `tagId` | uint | 标签 ID 筛选 |
| `albumId` | uint | 相册 ID 筛选（照片列表） |
| `isDelete` | int | 软删除标记（`1` 查看回收站，`0` 正常数据） |
| `dateStart` / `dateEnd` | string | 日期范围起止 |
| `sort` / `order` | string | 排序字段与方向（`asc`/`desc`） |
| `loginType` | int | 登录类型筛选（用户列表） |

- **标准分页响应 `PageResultDTO`**（后台文章、分类、标签、评论列表等）：

```json
{
  "code": 200,
  "flag": true,
  "data": {
    "records": [ ],
    "count": 100,
    "pageNum": 1,
    "pageSize": 10,
    "statusCounts": {
      "public": 12,
      "private": 1,
      "draft": 0
    }
  }
}
```

  - 数组字段名是 **`records`**（不是 `recordList`）。少数走 `PageResultVO` 的老接口会同时返回 `records` 和兼容字段 `list`。
  - **`statusCounts`（可选，`omitempty`）**：全量数据统计，**不受当前分页和当前状态筛选影响**：
    - 文章列表 `GET /api/admin/articles`：`public`（`status=1` 公开）、`private`（`status=2` 密码保护/加密）、`draft`（`status=3` 草稿）；统计范围为 `is_delete = 0`（回收站不计入）。后台前端统计卡应直接用它而不是当前页数据计算。
    - 评论列表 `GET /api/admin/comments`：`{"approved": N, "pending": N}`（审核通过 / 待审核全量数）。

### 1.4 参数绑定错误与 CORS

- **参数绑定/校验失败**（`bindParamError`）：返回 `{"code":0,"flag":false,"message":"请求参数格式错误，请检查输入"}`（部分业务特定校验返回更具体的 `WithMsg` 文案）。原始 Go 结构体字段名、SQL 或解析错误只记录服务端日志，不返回给客户端。
- **CORS**（`internal/middleware/cors.go`）：
  - 允许来源白名单：`https://www.aqi125.cn`、`https://aqi125.cn`、`https://admin.aqi125.cn`、`https://ws.aqi125.cn`、`https://dai.aqi125.cn`、`http://localhost:5173`、`http://localhost:8080`（禁止 `*` 与凭证并存）。
  - 允许方法：`GET, POST, PUT, DELETE, PATCH, OPTIONS`；允许请求头含 `Origin`、`Content-Type`、`Authorization`、`X-Requested-With`、**`X-Article-Access-Token`**；允许凭证 `Allow-Credentials: true`；预检缓存 12 小时。
  - 本地前端开发默认通过 Vite `server.proxy` 同源转发 `/api`，不受跨域限制；若新增独立前端域名跨域直连，需在后端 CORS 白名单中追加。

---

## 2. 公开 API（无需认证）

> 以下路径均已挂在 `/api` 前缀下，与 `registerPublicRoutes` 完全一致。

| 模块 | 方法 | 完整路径 | 说明 |
|:-----|:-----|:---------|:-----|
| 健康检查 | GET | `/health`（根路径） | 服务健康检查，返回 HTTP 200 |
| 文章 | GET | `/api/articles/topAndFeatured` | 置顶与推荐文章 |
| 文章 | GET | `/api/articles/all` | 前台公开文章分页列表（只返回 `status=1` 且 `is_delete=0`） |
| 文章 | GET | `/api/articles/categoryId` | 按分类 ID 分页查询（query `categoryId`、`current`、`size`） |
| 文章 | GET | `/api/articles/tagId` | 按标签 ID 分页查询（query `tagId`、`current`、`size`） |
| 文章 | GET | `/api/articles/:id` | 文章详情（含浏览量处理；加密文章正文需有效访问凭证才完整返回） |
| 文章 | POST | `/api/articles/access` | 验证密码保护文章的访问密码，签发 HMAC 访问凭证 |
| 文章 | GET | `/api/articles/search` | 搜索文章（query 优先 `keywords` 兼容 `keyword`；优先 ES，失败/无结果降级 MySQL LIKE；最多返回 10 条数组，非标准分页对象） |
| 归档 | GET | `/api/archives/all` | 文章归档（按年月分组） |
| 用户认证 | POST | `/api/users/login` | 账号密码登录（JSON 或表单均可） |
| 用户认证 | POST | `/api/users/register` | 邮箱注册（带邮箱验证码） |
| 用户认证 | GET | `/api/users/code` | 发送邮箱验证码（query 传邮箱参数） |
| 用户认证 | PUT | `/api/users/password` | 修改/重置密码（通过参数区分模式，详见 VO `PasswordVO`） |
| 用户认证 | POST | `/api/users/password/reset` | 重置密码 |
| 用户认证 | POST | `/api/users/oauth/qq` | QQ OAuth 登录（body 传 QQ 授权信息） |
| 评论 | GET | `/api/comments` | 评论列表（query 绑定 `CommentVO`：`type`、`topicId` 等、`current`、`size`） |
| 评论 | GET | `/api/comments/topSix` | 最新 6 条评论（侧栏“最近评论”） |
| 评论 | GET | `/api/comments/:id/replies` | 指定评论的回复列表 |
| 分类标签 | GET | `/api/categories/all` | 全部分类（含 `articleCount` 统计） |
| 分类标签 | GET | `/api/tags/all` | 全部标签 |
| 分类标签 | GET | `/api/tags/topTen` | Top 10 热门标签 |
| 友链 | GET | `/api/links` | 友链列表 |
| 说说 | GET | `/api/talks` | 说说分页列表 |
| 说说 | GET | `/api/talks/:id` | 单条说说详情 |
| 相册照片 | GET | `/api/photos/albums` | 相册列表 |
| 相册照片 | GET | `/api/albums/:albumId/photos` | 指定相册的照片列表 |
| 关于 | GET | `/api/about` | 关于页内容 |
| 首页/配置 | GET | `/api/`（即 `/api` 根） | 首页聚合信息（注意内部有并发聚合逻辑） |
| 网站配置 | GET | `/api/website/config` | 网站公开配置（前台 `appStore.websiteConfig` 数据源） |
| 作品集 | GET | `/api/portfolios/featured` | 精选作品集（首页展示） |
| 作品集 | GET | `/api/portfolios` | 作品集公开列表 |
| 访客上报 | POST | `/api/report` | 访客/UV 上报 |

---

## 3. 登录用户 API（`/api`，需 JWT）

> 以下接口挂在 `/api` 下并经过 `middleware.JWTAuth()`，需带 `Authorization: Bearer <token>`。

| 模块 | 方法 | 完整路径 | 说明 |
|:-----|:-----|:---------|:-----|
| 评论 | POST | `/api/comments/save` | 发表评论（body `CommentVO`） |
| 评论 | POST | `/api/comments/:id/reply` | 回复指定评论 |
| 评论 | POST | `/api/comments/:id/like` | 点赞评论（Redis Set 按用户去重，见 5.6） |
| 用户 | PUT | `/api/users/info` | 更新个人资料（body `UpdateUserVO`：`nickname`、`intro`、`webSite`、`avatar`） |
| 用户 | POST | `/api/users/avatar` | 上传/更新头像（multipart `file`） |
| 用户 | PUT | `/api/users/email` | 绑定/修改邮箱（配合邮箱验证码） |
| 用户 | PUT | `/api/users/subscribe` | 更新邮件订阅状态（`isSubscribe`） |
| 用户 | POST | `/api/users/logout` | 登出（删除 Redis `login_user` 中对应 Session） |
| 用户 | GET | `/api/users/info/:id` | 获取指定用户信息（后台/个人中心按 ID 查询） |

---

## 4. 后台管理 API（`/api/admin`，需 JWT + RBAC）

> 以下路径均带 `/api/admin` 前缀，与 `registerAdminRoutes` 一一对应。分类、标签、评论、友链、说说、角色、任务等的**批量删除接口 body 直接传 JSON ID 数组 `[1, 2]`**（非对象包装，特别注意与软删除区分）。

### 4.1 系统信息 / 网站配置 / 关于

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/api/admin/` | 后台首页统计信息（仪表盘数据源） |
| GET | `/api/admin/website/config` | 获取平铺网站配置 |
| PUT | `/api/admin/website/config` | 更新网站配置 |
| PUT | `/api/admin/about` | 保存/更新关于页内容 |
| POST | `/api/admin/config/images` | 上传网站配置图片（`file` + `type`，详见第 6 节） |

### 4.2 用户与在线用户

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/api/admin/users` | 后台用户分页列表（支持 `ConditionVO` 筛选） |
| GET | `/api/admin/users/area` | 用户地域分布统计 |
| POST | `/api/admin/users/area/trigger` | 手动触发地域统计任务 |
| PUT | `/api/admin/users/password` | 管理员重置用户密码 |
| PUT | `/api/admin/users/role` | 更新用户角色 |
| PUT | `/api/admin/users/disable` | 启用/禁用用户 |
| GET | `/api/admin/users/online` | 在线用户列表 |
| DELETE | `/api/admin/users/:id/online` | 强制下线指定用户 |
| GET | `/api/admin/users/role` | 获取角色选项列表（编辑用户选择角色用） |

### 4.3 文章管理

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/api/admin/articles` | 后台文章分页列表（含 `statusCounts` 全量统计；`isDelete` 筛选回收站） |
| POST | `/api/admin/articles` | 保存文章（统一入口，`id>0` 更新、`id=0` 新增） |
| POST | `/api/admin/articles/save` | 新增/保存文章（前端兼容入口，同样按 `id` 判断） |
| POST | `/api/admin/articles/update` | 更新文章（同样走 `SaveArticle`） |
| PUT | `/api/admin/articles/topAndFeatured` | 更新置顶/推荐状态（`ArticleTopFeaturedVO`） |
| PUT | `/api/admin/articles` | 批量软删除 / 恢复（body `{"ids":[...],"isDelete":0或1}`） |
| DELETE | `/api/admin/articles/delete` | 物理删除文章（body JSON 数组 `[1,2]`） |
| POST | `/api/admin/articles/images` | 上传文章封面/正文图片（multipart `file`，返回完整 URL） |
| GET | `/api/admin/articles/:id` | 后台获取文章编辑详情（不脱敏正文） |
| POST | `/api/admin/articles/import` | 导入文章 |
| POST | `/api/admin/articles/export` | 导出文章 |

### 4.4 分类、标签、评论

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/api/admin/categories` | 后台分类分页列表（`records`、`count`） |
| GET | `/api/admin/categories/search` | 搜索分类 |
| POST | `/api/admin/categories` | **新增或更新分类**（由解析出的 `id` 决定，见 5.4） |
| DELETE | `/api/admin/categories` | 批量删除分类（body JSON 数组 `[1,2]`；有关联文章返回 `分类下存在文章，无法删除`） |
| GET | `/api/admin/tags` | 后台标签分页列表 |
| GET | `/api/admin/tags/search` | 搜索标签 |
| POST | `/api/admin/tags` | **新增或更新标签**（由解析出的 `id` 决定，见 5.4） |
| DELETE | `/api/admin/tags` | 批量删除标签（body JSON 数组 `[1,2]`，同时清理文章标签关联） |
| GET | `/api/admin/comments` | 后台评论分页列表（含 `statusCounts`：`approved` / `pending`） |
| PUT | `/api/admin/comments/review` | 批量审核评论（body `{"ids":[...],"isReview":0或1}`） |
| DELETE | `/api/admin/comments` | 批量删除评论（body 传 JSON ID 数组 `[1,2]`，级联删除子评论并更新计数） |

### 4.5 友链、说说、相册与照片

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/api/admin/links` | 后台友链列表 |
| POST | `/api/admin/links` | 新增或更新友链（`FriendLinkVO`） |
| PUT | `/api/admin/links` | 更新友链（兼容入口） |
| DELETE | `/api/admin/links` | 删除友链（body ID 数组） |
| GET | `/api/admin/talks` | 后台说说列表 |
| GET | `/api/admin/talks/:id` | 后台说说详情 |
| POST | `/api/admin/talks` | 新增或更新说说 |
| POST | `/api/admin/talks/images` | 上传说说图片（multipart `file`） |
| DELETE | `/api/admin/talks` | 删除说说 |
| GET | `/api/admin/photos/albums` | 后台相册列表 |
| GET | `/api/admin/photos/albums/info` | 相册信息列表 |
| GET | `/api/admin/photos/albums/:id/info` | 相册详情 |
| POST | `/api/admin/photos/albums` | 保存/更新相册 |
| POST | `/api/admin/photos/albums/upload` | 上传相册封面（策略模式 MD5 上传链路） |
| DELETE | `/api/admin/photos/albums/:id` | 删除相册（路径参数 `id`） |
| GET | `/api/admin/photos` | 后台照片列表 |
| POST | `/api/admin/photos/upload` | 上传照片（相册策略上传） |
| POST | `/api/admin/photos` | 保存照片记录 |
| PUT | `/api/admin/photos` | 更新照片信息 |
| PUT | `/api/admin/photos/album` | 移动照片到指定相册 |
| PUT | `/api/admin/photos/delete` | 照片软删除 / 恢复 |
| DELETE | `/api/admin/photos` | 删除照片 |

### 4.6 角色、资源、菜单权限

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/api/admin/roles` | 角色列表 |
| POST | `/api/admin/role` | 新增/更新角色 |
| DELETE | `/api/admin/roles` | 删除角色 |
| GET | `/api/admin/role/menus` | 获取角色菜单树选项 |
| GET | `/api/admin/role/resources` | 获取角色资源选项 |
| GET | `/api/admin/resources` | 资源列表 |
| POST | `/api/admin/resources` | 保存资源（`ResourceVO`） |
| DELETE | `/api/admin/resources/:id` | 删除资源（路径参数 `id`） |
| GET | `/api/admin/menus` | 菜单列表 |
| POST | `/api/admin/menus` | 保存/更新菜单 |
| PUT | `/api/admin/menus/isHidden` | 更新菜单隐藏状态 |
| DELETE | `/api/admin/menus/:id` | 删除菜单（路径参数 `id`） |
| GET | `/api/admin/user/menus` | 当前登录用户可见菜单（动态路由数据源） |

### 4.7 定时任务、日志、上传与作品集

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/api/admin/jobs` | 定时任务列表 |
| POST | `/api/admin/jobs` | 新建定时任务（直接绑定 `JobVO`） |
| PUT | `/api/admin/jobs` | 更新定时任务（**包装结构 `{"id":1,"jobVO":{...}}`**） |
| DELETE | `/api/admin/jobs` | 删除任务（body JSON 数组 `[1,2]`） |
| GET | `/api/admin/jobs/:id` | 按 ID 查询任务详情 |
| PUT | `/api/admin/jobs/status` | 启停任务（`{"id":1,"status":0}`） |
| PUT | `/api/admin/jobs/run` | 立即手动执行一次（`{"id":1,"jobGroup":"..."}`，返回执行日志） |
| GET | `/api/admin/jobs/jobGroups` | 任务分组列表 |
| GET | `/api/admin/jobLogs` | 任务调度日志分页列表 |
| DELETE | `/api/admin/jobLogs` | 批量删除调度日志 |
| DELETE | `/api/admin/jobLogs/clean` | 清空调度日志 |
| GET | `/api/admin/jobLogs/jobGroups` | 调度日志分组 |
| GET | `/api/admin/operation/logs` | 后台操作日志 |
| DELETE | `/api/admin/operation/logs` | 删除操作日志 |
| GET | `/api/admin/exception/logs` | 后台异常日志 |
| DELETE | `/api/admin/exception/logs` | 删除异常日志 |
| POST | `/api/admin/upload` | 通用单文件上传（`FileService.UploadSingle`） |
| POST | `/api/admin/upload/batch` | 批量上传文件 |
| POST | `/api/admin/upload/image` | 上传图片 |
| GET | `/api/admin/portfolios` | 作品集后台列表（含隐藏项） |
| PUT | `/api/admin/portfolios` | 更新作品集信息（封面/排序/推荐/可见性） |
| DELETE | `/api/admin/portfolios` | 删除作品集 |
| POST | `/api/admin/portfolios/sync` | 手动触发 GitHub 作品集同步 |

---

## 5. 重点接口参数与响应详情

### 5.1 登录与用户认证

#### `POST /api/users/login` — 用户登录

- **请求格式**：支持 `application/json` 和 `application/x-www-form-urlencoded`（`ShouldBind` 按 Content-Type 自动识别）。
- **请求字段**（`vo.LoginVO`）：`username`（必填，账号或邮箱）、`password`（必填）。

```json
{ "username": "your_account", "password": "your_password" }
```

- **成功响应 `data`（`dto.LoginVO`）**：

```json
{
  "code": 200,
  "flag": true,
  "data": {
    "id": 1024,
    "userInfoId": 1024,
    "email": "user@example.com",
    "loginType": 1,
    "username": "your_account",
    "nickname": "管理员",
    "avatar": "https://...",
    "intro": "...",
    "website": "...",
    "isSubscribe": 0,
    "ipAddress": "x.x.x.x",
    "ipSource": "...",
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

  - `token`：JWT 字符串（`data.token`，**不是** `data.accessToken`）。
  - `id` 是登录认证 ID（`UserAuth.id`），`userInfoId` 是用户信息表 ID（`UserInfo.id`），两者语义不同请勿混用。
  - 角色数组**不在登录响应体中嵌套返回**（`LoginVO` 无 `roles` 字段），而是写入 Redis Session 的 `UserDetailsDTO.roles` 供后端鉴权与用户信息接口使用；管理后台登录后菜单由 `GET /api/admin/user/menus` 提供。

#### 其他认证接口

- **`POST /api/users/register`**（`RegisterVO`）：
  - `username`：必填，邮箱格式（`binding:"required,email,max=50"`，前端把邮箱放在 `username` 传）；
  - `email`：可选（若为空后端用 `username` 作为邮箱）；
  - `password`：必填，长度 `6..100`；
  - `nickname`：可选（≤30 字符，为空时后端自动生成）；
  - `code`：必填，邮箱验证码（≤6 字符）。
- **`POST /api/users/oauth/qq`**（`dto.QQLoginVO`）：

```json
{ "accessToken": "QQ OAuth access_token", "openId": "QQ用户openId" }
```

  - 两字段均必填；QQ 登录成功后同样从数据库查询角色写入 Session 并签发 JWT。
- **`POST /api/users/password/reset`** / **`PUT /api/users/password`**：参数 VO 为 `vo.PasswordVO`（见 `internal/vo/extra_vo.go`），`PUT` 通过内部参数/状态码区分“验证码重置”与“旧密码修改”逻辑。

### 5.2 文章详情与加密文章访问凭证

#### `GET /api/articles/:id` — 获取文章详情

- Path 参数：`id`（正整数文章 ID，非数字返回参数错误）。
- 状态与权限规则：
  - 只返回 `is_delete = 0` 且 `status IN (1, 2)` 的文章（草稿 `status=3` 与已删除文章对公开接口返回文章不存在）。
  - 若文章为密码保护（`status = 2` / 配置了 `password`）：请求头携带有效 **`X-Article-Access-Token: <accessToken>`** 且通过 `VerifyArticleAccessToken`（校验签名、过期时间、`articleID` 与当前客户端 IP 一致）才返回完整 `articleContent`；否则正文脱敏返回。

#### `POST /api/articles/access` — 验证密码换取文章访问凭证

- 请求体 JSON（字段名为 `articleId` 字符串与 `articlePassword`）：

```json
{ "articleId": "214", "articlePassword": "文章访问密码" }
```

- 响应：

```json
{
  "code": 200,
  "flag": true,
  "data": {
    "verified": true,
    "accessToken": "MjE0fC4yLjAuMS...<base64url HMAC凭证>"
  }
}
```

  - 密码错误时返回 `data: { "verified": false }`（`code:200, flag:true`，业务字段 `verified` 表示密码是否匹配）；凭证生成异常时 `verified` 置为 `false`。
  - **凭证机制**：明文负载为 `<articleID>|<clientIP>|<expireUnix>`（过期时间 = 当前时间 + **2 小时**），HMAC-SHA256 密钥为 `jwt.secret`，签名结果与负载用 `|` 拼接后做 `base64.RawURLEncoding` 编码。
  - 前端将 `accessToken` 按文章 ID 存到 `userStore.articleTokens`，后续每次请求 `GET /api/articles/:id` 时通过 header `X-Article-Access-Token` 发送。

### 5.3 保存与维护文章（`ArticleVO`）

`POST /api/admin/articles` / `/articles/save` / `/articles/update` 三个入口共用 `SaveArticle`，**统一通过 body 中的 `id` 判断新增（`id=0` 或未传）还是更新（`id>0`）**。

`ArticleVO`（`internal/vo/article_vo.go`）字段：

| 字段 | 类型 | 校验 / 说明 |
|:-----|:-----|:------------|
| `id` | uint | 可选；新增为 0/不传，更新传文章 ID |
| `articleTitle` | string | **必填**，`max=200` |
| `articleContent` | string | **必填**（正文） |
| `articleAbstract` | string | 可选，摘要 |
| `articleCover` | string | 可选，封面 URL（更新时未传保留原封面） |
| `categoryName` | string | 可选，**分类名称字符串**（注意不是 `categoryId`） |
| `tagNames` | string[] | 可选，**标签名称数组**（注意键名是 `tagNames` 复数，不是 `tagName`） |
| `type` | int | 可选，允许 `1, 2, 3`（`oneof=1 2 3`） |
| `originalUrl` | string | 可选，原文链接，`max=500` |
| `isTop` | *int8 | 可选，**只能传整数 `0` 或 `1`**；指针类型区分“未传（保留原值）”与“置 0” |
| `isFeatured` | *int8 | 可选，**只能传整数 `0` 或 `1`**（同上） |
| `status` | *int8 | 可选，允许 `0, 1, 2, 3`（常用：`1` 公开、`2` 密码保护、`3` 草稿） |
| `password` | string | 可选，文章访问密码，`max=64`（加密文章使用） |

> ⚠️ `isTop` / `isFeatured` 底层是 `int8` 指针，传 JSON 布尔值 `true`/`false` 会触发 `cannot unmarshal bool into Go value of type int8`，被 `bindParamError` 拦截返回 `"请求参数格式错误，请检查输入"`。**请务必传整数 `1` 或 `0`**。

#### 置顶 / 推荐单独开关 `PUT /api/admin/articles/topAndFeatured`

- 请求体 `ArticleTopFeaturedVO`（指针字段且 `binding:"required"`，**必须传字段本身，值可为 0**）：

```json
{ "id": 214, "isTop": 1, "isFeatured": 0 }
```

#### 软删除 / 回收站 `PUT /api/admin/articles`

```json
{ "ids": [216, 217], "isDelete": 1 }
```

- `ids` 必填非空数组；`isDelete: 1` 移入回收站（`is_delete=1`），`isDelete: 0` 取消删除标记。

#### 物理删除 `DELETE /api/admin/articles/delete`

- Body 直接为 JSON 数组：`[216, 217]`（非空数组，否则返回 `"请选择要操作的文章"`）。后端需使用能发送 body 的 HTTP 客户端发送 DELETE。

### 5.4 分类 / 标签保存与唯一约束（已修复编辑绑定）

后台分类和标签共用一个 `POST` 接口处理新增与更新（前端 `Category.vue`、`Tag.vue` 编辑时同样发 `POST /api/admin/categories` / `/tags`，并在 JSON body 里带 `id`）：

- **请求体**：
  - 分类 `CategoryVO`：`{"id": 1, "categoryName": "技术"}`（`categoryName` 必填、`max=50`；`id` 可选）。
  - 标签 `TagVO`：`{"id": 1, "tagName": "Go"}`（`tagName` 必填、`max=50`；`id` 可选）。
- **更新目标 ID 解析规则**（`resolveUpdateID`）：**路径参数 `:id`（若有） > query `?id=` > body `id`**。路径或 query 提供了非正整数（如 `abc`、`0`）直接返回参数错误 `"无效的分类ID"` / `"无效的标签ID"`；body 中 `"id": null` 会解析为 `0`，正常走新增分支。
  - `id > 0`：调用 `UpdateCategory` / `UpdateTag` 原地更新（文章关联 ID 不变），成功后返回 `{"code":200,"flag":true}`（无 `data`）。
  - `id = 0` / 未传：调用 `CreateCategory` / `CreateTag` 新增，成功 `data` 为新建的 `Category` / `Tag` 对象。
- **重名保护**：
  - 更新时查重条件排除自身（`category_name = ? AND id <> ?`）。
  - 重名失败返回 `{"code":0,"flag":false,"message":"分类名已存在"}` 或 `"标签名已存在"`（内部 `AppError` 码分别为 `811` / `821`）。
  - 数据库层已建唯一索引 `uk_category_name` 和 `uk_tag_name` 双保险；即使未建唯一索引的库也有应用层显式查重与 `gorm.ErrDuplicatedKey` 兜底。

### 5.5 评论列表、发布、审核与删除

`CommentVO`（query 或 JSON body 字段名，见 `internal/vo/extra_vo.go`）：

| 字段 | 类型 | 说明 |
|:-----|:-----|:-----|
| `type` | int8 | **必填**，`oneof=1 2 3 4 5`（评论主题类型枚举） |
| `topicId` | string / query 字符串 | 主题 ID（前端传字符串 ID，后端解析兼容） |
| `articleId` | uint | 文章 ID（`type=1` 文章评论时使用） |
| `aboutId` | uint | 关于页 ID（`type=3` 关于页评论时使用） |
| `friendLinkId` | uint | 友链 ID（`type=4` 友链评论时使用） |
| `talkId` | uint | 说说 ID（`type=5` 说说评论时使用） |
| `commentContent` | string | 评论正文（**JSON 字段名是 `commentContent`**） |
| `parentId` | uint | 父评论 ID（`0` 表示顶级评论） |
| `replyUserId` | uint | 被回复用户 ID（可选） |
| `current` / `size` | int | 列表分页参数（query 参数） |

- 后台审核 `PUT /api/admin/comments/review`：

```json
{ "ids": [101, 102], "isReview": 1 }
```

- 后台删除 `DELETE /api/admin/comments`：body 传 JSON 数组 `[101, 102]`（Handler 直接读取 body 兼容数组 / 包装对象，推荐传数组）。删除主评论会级联删除其子回复并同步扣减目标实体的评论数统计。

### 5.6 评论点赞去重 `POST /api/comments/:id/like`

- 需登录（`JWTAuth`）；用户 ID 取当前 Session 用户的 `userInfoId`（为空时回退认证 `userID`）。
- 存储结构：Redis Set **`comment:likes:{commentId}`**（元素为点赞用户 ID，TTL 每次成功点赞刷新为 **30 天**），点赞数用 `SCard` 统计。
- 行为：
  - 首次点赞：`SAdd` 新增成功，返回 `{"code":200,"flag":true,"data":"点赞成功"}`；
  - 同一用户重复点赞：`SAdd` 返回 0，返回失败 `{"code":0,"flag":false,"message":"已经点赞过"}`（不会再累加点赞数）；
  - 评论不存在：返回 `ErrCommentNotFound`（`flag:false, message:"评论不存在"`）。

### 5.7 定时任务（`JobVO` 与操作结构）

- **`JobVO` 字段与校验**（`POST /api/admin/jobs` 直接绑定）：

| 字段 | 类型 | 校验 / 说明 |
|:-----|:-----|:------------|
| `jobName` | string | **必填**，`max=100` |
| `invokeTarget` | string | **必填**，`max=255`（调用目标函数名，如注册表中的定时任务键） |
| `cronExpression` | string | **必填**，`max=100`，**6 段带秒 cron 格式**（如 `0 0/10 * * * *`），通过 `robfig/cron` `NewParser`（Second\|Minute\|Hour\|Dom\|Month\|Dow\|Descriptor）校验，非法返回 `"Cron表达式格式无效"`（不支持 Quartz 的 `?` 占位符） |
| `jobGroup` | string | 可选（默认分组） |
| `misfirePolicy` / `concurrent` / `status` | *int | 可选；新建任务默认 `status=0` 暂停状态 |
| `remark` | string | 可选备注 |

- **更新任务 `PUT /api/admin/jobs` 请求体是包装对象**（不是裸 `JobVO`）：

```json
{
  "id": 84,
  "jobVO": {
    "jobName": "示例任务",
    "invokeTarget": "exampleJob",
    "cronExpression": "0 0/10 * * * *",
    "remark": "每10分钟执行"
  }
}
```

- 删除任务 `DELETE /api/admin/jobs`：body 为 JSON 数组 `[1, 2]`。
- 启停 `PUT /api/admin/jobs/status`：`{"id": 84, "status": 1}`（`id` + `status`）。
- 手动执行一次 `PUT /api/admin/jobs/run`：`{"id": 84, "jobGroup": "default"}`（注意 HTTP 方法是 `PUT`）。

---

## 6. 上传接口与文件约束

### 通用 / 文章上传（`FileService.UploadSingle`）

| 方法 | 完整路径 | 字段与说明 |
|:-----|:---------|:-----------|
| POST | `/api/admin/upload` | multipart 字段 **`file`**，通用单文件上传 |
| POST | `/api/admin/articles/images` | multipart 字段 **`file`**，上传文章封面/正文图片（前端编辑器与封面组件使用） |
| POST | `/api/admin/config/images` | multipart 字段 **`file`** + 表单字段 **`type`**（默认 `"avatar"`）；上传成功后将 URL 写入对应网站配置项 |

- **文件约束**：
  - 单文件大小上限 **10MB**（超过返回错误）。
  - 扩展名白名单（小写）：
    - 图片：`.jpg, .jpeg, .png, .gif, .webp, .svg`
    - 视频：`.mp4, .avi, .mov`
    - 音频：`.mp3, .wav, .ogg`
    - 文档：`.pdf, .doc, .docx`
    - 压缩包：`.zip, .rar`
    - 不支持的后缀返回 `"不支持的文件类型: .xxx"`（`flag:false`）。
- **存储与路径**：通过 minio-go 上传到 S3 兼容对象存储（线上为 RustFS，bucket 默认 `aurora`），对象键格式 `aurora/uploads/{unix秒}_{16位随机字符串}{ext}`，返回可公开访问的完整 URL。MinIO 客户端未初始化或上传失败时，回退写入本地 `aurora/uploads/...`（容器内已挂载 `/app/uploads` 到宿主机 `/opt/aurora/app/uploads`）。
- **成功响应**（`FileUploadDTO`）：

```json
{
  "code": 200,
  "flag": true,
  "data": {
    "url": "https://ws.aqi125.cn/aurora/uploads/1734..._a1b2c3....jpg",
    "filename": "photo.jpg",
    "size": 102400
  }
}
```

- **相册封面 / 照片上传**（`/api/admin/photos/albums/upload`、`/api/admin/photos/upload`）走独立的策略模式上传（带 MD5 去重与独立路径规范），详细说明见 `MinIO上传功能实现说明.md`（位于 `aurora-go/` 根目录）。

---

## 7. AI Agent 模块（可选）

- 仅在配置 `agent.enabled=true`（环境变量 `AURORA_AGENT_ENABLED=true`）时挂载 `/api/agent` 路由组，并要求登录 JWT 及至少配置一个可用的 LLM API Key（如 `OPENAI_API_KEY`、`DEEPSEEK_API_KEY`、`QWEN_API_KEY`、`CLAUDE_API_KEY` 等）。
- 提供对话流式输出、写作辅助、语义搜索、数据分析与会话管理等能力。
- 完整接口、SSE 事件流格式、5 级隔离机制与模型配置见 [`AGENT_GUIDE.md`](AGENT_GUIDE.md)（当前未启用 Agent 的生产环境不会挂载该组路由，访问会返回未注册路径的 HTTP 404）。Agent 内部错误语义码为 900–903（返回统一 `flag:false` 包装）。

---

## 8. 错误响应与内部语义码

再次强调线上真实格式：

```json
{ "code": 0, "flag": false, "message": "错误描述文字" }
```

- HTTP 状态码恒为 `200`；JSON 中 `code` 字段当前实现恒为 `0`（`Fail` 未写入 `AppError.Code`），`flag` 为 `false`，原因文字在 `message` 中。
- 业务代码里的 `AppError` 预定义语义码（定义在 `internal/errors/error_codes.go`，供服务端日志和代码语义使用）如下，供排查问题时对照 `message` 使用：

| 内部语义码 | 含义（对应 message） | 常见场景 |
|:-----------|:---------------------|:---------|
| 400 | 请求参数错误 | 参数缺失、JSON 类型不匹配（如 `isTop` 传布尔）、分页/ID 非法、Cron 格式错误等 |
| 401 / 403 | 未登录或Token已过期 / 无访问权限 | 缺少 Token、Session 失效（Redis `login_user` 不存在）、RBAC 权限不足 |
| 404 | Token已过期，请重新登录（内部 `ErrTokenExpired` 定义值） | Token 过期分支 |
| 500 / 501 / 502 / 503 / 507 | 用户不存在 / 用户已被禁用 / 用户已存在 / 密码错误 / 用户名或密码错误 | 登录、注册、账号校验 |
| 504 / 505 / 506 / 509 | 邮箱已被使用 / 用户名已存在 / 邮箱已存在 / 旧密码错误 | 注册、绑定邮箱、改密 |
| 600 / 601 | 文章不存在 / 文章密码错误 | 文章详情、密码校验 |
| 700 / 701 / 702 | 文件上传失败 / 不支持的文件类型 / 文件大小超出限制 | 上传接口 |
| 800 | 评论不存在 | 点赞、回复、删除评论 |
| 810 / 811 / 812 | 分类不存在 / 分类名已存在 / 分类下存在文章，无法删除 | 分类增删改 |
| 820 / 821 | 标签不存在 / 标签名已存在 | 标签增删改 |
| 840 / 850 | 定时任务不存在 / 菜单不存在 | 定时任务与菜单管理 |
| 860 / 861 / 862 | 相册不存在 / 照片不存在 / 相册名已存在 | 相册照片管理 |
| 880–883 | 角色不存在 / 角色名已存在 / 不能删除默认角色 / 角色下存在用户，无法删除 | 角色管理 |
| 890 / 910 / 911 | 说说不存在 / 作品不存在 / GitHub作品集同步失败 | 说说与作品集 |
| 900–903 | AI Agent功能未启用 / LLM调用失败 / 工具执行失败 / 上下文超出长度限制 | Agent 模块 |
| 1000 / 1001 | 配置无效 / 功能尚未实现 | 策略模式配置 |
| 501 | 系统繁忙，请稍后重试 | 通用系统繁忙提示（内部 `ErrSystemBusy` 与 `ErrUserDisabled` 同为 501，以 message 区分） |

---

*文档版本：2.0 ｜ 最后更新：2026-12-23（对照 `aurora-go` 路由、VO/DTO 与 `response_util.go` 逐项核对）*
