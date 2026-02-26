# Fusion 项目 - 详细技术报告

## 1. 项目结构概览

**项目简介**
- **项目名称**: Fusion
- **描述**: 轻量级 RSS 订阅聚合和阅读器
- **代码规模**: 约 3,837 行 Go 代码 + 69 个前端文件
- **主要特性**: 分组、书签、搜索、自动 Feed 嗅探、OPML 导入导出、PWA、深色模式、国际化

**核心目录结构**
```
/Users/marvin/fusion/
├── cmd/                  # 命令行入口
│   └── server/          # 服务器启动文件
├── api/                 # HTTP API 层（Echo 框架）
├── server/              # 业务逻辑层
├── repo/                # 数据访问层（Repository 模式）
├── model/               # 数据模型（Feed, Item, Group）
├── service/             # 服务层
│   └── pull/           # RSS Feed 拉取服务
├── auth/                # 认证模块
├── conf/                # 配置管理
├── pkg/                 # 公共工具包
├── frontend/            # 前端代码（Svelte Kit）
│   ├── src/
│   │   ├── routes/     # 页面路由
│   │   ├── lib/        # 共享库和组件
│   │   │   ├── api/    # API 调用
│   │   │   ├── components/  # UI 组件
│   │   │   └── consts.ts    # 常量
│   │   ├── app.d.ts
│   └── package.json
├── go.mod               # Go 依赖
├── .env.example         # 环境变量示例
├── Dockerfile           # Docker 镜像定义
└── scripts.sh           # 构建脚本
```

---

## 2. 技术栈分析

### 后端技术栈

**Web 框架与 ORM**
- **Web 框架**: Echo v4.13.3 - 轻量级 Go Web 框架
- **ORM**: GORM v1.25.12 - Go 对象关系映射框架
- **数据库**: SQLite - 轻量级文件数据库（使用 glebarez/sqlite）

**核心依赖包**
```
- github.com/labstack/echo/v4 v4.13.3          # HTTP 框架
- gorm.io/gorm v1.25.12                         # ORM
- glebarez/sqlite v1.11.0                       # SQLite 驱动
- github.com/mmcdole/gofeed v1.3.0              # RSS/Atom/JSON 解析
- github.com/0x2E/feedfinder v0.0.3             # Feed 自动发现
- github.com/gorilla/sessions v1.4.0            # 会话管理
- github.com/caarlos0/env/v11 v11.3.1           # 环境变量解析
- golang.org/x/crypto v0.37.0                   # 加密（PBKDF2）
- github.com/go-playground/validator/v10        # 数据验证
```

### 前端技术栈

**框架与工具**
- **框架**: Svelte 5.37.3 + SvelteKit 2.27.1 - 响应式 Web 框架
- **UI 库**: daisyUI 5.0.50 - Tailwind CSS 组件库
- **样式**: Tailwind CSS 4.1.11 + @tailwindcss/typography
- **构建工具**: Vite 7.0.6
- **HTTP 客户端**: ky 1.8.2 - 轻量级 HTTP 请求库
- **清理 HTML**: dompurify 3.2.6 - 防止 XSS
- **图标**: lucide-svelte 0.536.0 - 图标库
- **快捷键**: @github/hotkey 3.1.1
- **通知**: svelte-sonner 1.0.5 - Toast 提示

**开发工具**
- TypeScript 5.9.2
- ESLint + Prettier - 代码格式化和检查
- Node.js 24+, pnpm 包管理器

**适配器**: @sveltejs/adapter-static - 静态网站生成（SPA）

---

## 3. 后端架构

### 3.1 入口文件流程

**主入口** (`cmd/server/server.go`)
```
1. 初始化日志系统（slog - JSON 或文本格式）
2. 加载配置（HOST, PORT, PASSWORD_HASH, DB, TLS 设置）
3. 初始化数据库连接（SQLite）
4. 启动后台 Feed 拉取服务（Puller）
5. 启动 Echo API 服务器
6. 可选：启动 pprof 性能分析（开发模式）
```

### 3.2 路由设计

**路由分层** (api/api.go)

```
HTTP 服务器
├── 前端静态文件路由
│   ├── /_app/* (缓存 30 天)
│   ├── /index.html (HTML5 单页应用)
│   └── /favicon.ico
├── 认证路由
│   ├── POST /api/sessions      (登录)
│   └── DELETE /api/sessions    (登出)
└── API 路由 (需要认证)
    ├── Feeds 管理
    │   ├── GET /api/feeds              (列表，支持筛选)
    │   ├── GET /api/feeds/:id          (详情)
    │   ├── POST /api/feeds             (创建)
    │   ├── POST /api/feeds/validation  (验证 Feed URL)
    │   ├── PATCH /api/feeds/:id        (更新)
    │   ├── DELETE /api/feeds/:id       (删除)
    │   └── POST /api/feeds/refresh     (刷新单个或全部)
    ├── Groups 管理
    │   ├── GET /api/groups             (获取所有分组)
    │   ├── POST /api/groups            (创建)
    │   ├── PATCH /api/groups/:id       (更新)
    │   └── DELETE /api/groups/:id      (删除)
    └── Items 管理
        ├── GET /api/items              (列表，支持分页筛选)
        ├── GET /api/items/:id          (详情)
        ├── PATCH /api/items/:id/bookmark    (更新书签)
        ├── PATCH /api/items/-/unread        (批量更新已读)
        └── DELETE /api/items/:id            (删除)
```

**中间件栈** (按执行顺序)
1. `Recover()` - 异常恢复
2. `RequestLogger()` - 请求日志
3. `TimeoutWithConfig()` - 30 秒超时
4. Session 中间件 (基于 Cookie 的会话)
5. `RemoveTrailingSlash()` - 移除末尾斜杠
6. Cache-Control 中间件 - 静态资源缓存
7. Static 中间件 - 前端文件服务
8. 认证中间件 - 检查会话有效性

### 3.3 数据模型

**Feed 模型** (model/feed.go)
```go
type Feed struct {
    ID                  uint              // 主键
    CreatedAt           time.Time         // 创建时间
    UpdatedAt           time.Time         // 更新时间
    DeletedAt           soft_delete.DeletedAt  // 软删除标记

    Name                *string           // Feed 名称
    Link                *string           // Feed URL (唯一约束+软删除)
    LastBuild           *time.Time        // 最后一次内容变更时间
    Failure             *string           // 最后一次错误信息
    ConsecutiveFailures uint              // 连续失败次数
    Suspended           *bool             // 是否暂停更新

    // Feed 请求选项
    FeedRequestOptions

    GroupID             uint              // 所属分组 ID
    Group               Group             // 分组关系
    UnreadCount         int               // 未读数 (计算字段)
}

type FeedRequestOptions struct {
    ReqProxy *string    // HTTP 代理地址
}
```

**Group 模型** (model/group.go)
```go
type Group struct {
    ID        uint
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt soft_delete.DeletedAt    // 唯一约束：(name, deleted_at)

    Name      *string    // 分组名称 (唯一)
}
```

**Item 模型** (model/item.go)
```go
type Item struct {
    ID        uint
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt soft_delete.DeletedAt    // 唯一约束：(guid, feed_id, deleted_at)

    Title     *string
    GUID      *string          // 文章全局唯一 ID
    Link      *string          // 文章链接
    Content   *string          // 文章内容 (HTML)
    PubDate   *time.Time       // 发布日期
    Unread    *bool            // 是否未读 (有索引)
    Bookmark  *bool            // 是否收藏 (有索引)

    FeedID    uint             // 所属 Feed ID
    Feed      Feed             // Feed 关系
}
```

### 3.4 业务逻辑层

**Server 层职责** (server/)
- 请求/响应数据转换
- 业务逻辑实现
- 数据验证
- 错误处理

**关键服务**

1. **Feed Service** (server/feed.go)
   - `List()` - 列表查询（支持过滤未读/书签）
   - `Get()` - 获取详情
   - `Create()` - 批量创建（异步拉取新 Feed）
   - `CheckValidity()` - 验证 Feed URL（带自动发现）
   - `Update()` - 更新 Feed 信息
   - `Delete()` - 删除 Feed 及其所有 Item
   - `Refresh()` - 刷新单个或全部 Feed

2. **Item Service** (server/item.go)
   - `List()` - 分页列表（支持多维度筛选）
   - `Get()` - 获取详情
   - `Delete()` - 删除
   - `UpdateUnread()` - 批量更新已读状态
   - `UpdateBookmark()` - 更新书签

3. **Group Service** (server/group.go)
   - `All()` - 获取所有分组
   - `Create()` - 创建新分组
   - `Update()` - 更新分组名称
   - `Delete()` - 删除分组（迁移 Feed 到默认分组）

### 3.5 数据访问层 (Repository 模式)

**Repo 初始化** (repo/repo.go)
```go
// 全局数据库连接
var DB *gorm.DB

func Init(dbPath string) {
    // 打开 SQLite 数据库
    // 执行自动迁移（AutoMigrate）
    // 创建默认分组
    // 注册错误转换回调
}
```

**自动迁移逻辑**
1. 检查是否存在重复 Feed（基于 Link）
2. 删除重复的 Feed 及其关联 Item
3. 执行 GORM AutoMigrate（创建表、字段、索引）
4. 创建 ID=1 的默认分组

**Feed Repository** (repo/feed.go)
```
- List(filter) -> []*Feed     // JOIN GROUP，计算未读数
- Get(id) -> *Feed             // 包含关联分组
- Create(data) -> error        // 冲突时更新字段
- Update(id, feed) -> error
- Delete(id) -> error          // 级联删除所有 Item
```

**Item Repository** (repo/item.go)
```
- List(filter, page, pageSize) -> ([]*Item, total)
  // 支持关键词、Feed ID、分组、已读/未读、书签筛选
- Get(id) -> *Item
- Insert(items) -> error       // 批量插入（冲突时忽略）
- Update(id, item) -> error
- Delete(id) -> error
- UpdateUnread(ids, bool) -> error
- UpdateBookmark(id, bool) -> error
```

**Group Repository** (repo/group.go)
```
- All() -> []*Group
- Create(group) -> error       // 检查名称唯一性
- Update(id, group) -> error
- Delete(id) -> error          // 迁移其 Feed 到分组 1
```

### 3.6 认证模块

**密码哈希** (auth/password.go)
- 算法: PBKDF2 + SHA256
- 轮次: 100
- 静态盐: [36, 129, 1, 54]
- 密钥长度: 32 字节
- 比较: 恒定时间比较（防止时序攻击）

**会话管理** (api/session.go)
- 存储方式: Gorilla Session (基于 Cookie)
- Cookie 名称: `session-token`
- Secure 标志: 可配置（TLS 时自动启用）
- SameSite: 默认 (或 Lax)
- MaxAge: 默认浏览器 Session

---

## 4. 前端架构

### 4.1 框架与路由结构

**SvelteKit 路由** (基于文件系统)
```
src/routes/
├── login/
│   └── +page.svelte              # 登录页面
└── (authed)/                      # 认证保护的路由组
    ├── +layout.svelte             # 主布局（侧边栏、导航）
    ├── +page.svelte               # 首页/Feed 列表
    ├── all/
    │   └── +page.svelte           # 全部文章
    ├── feeds/
    │   └── [id]/
    │       └── +page.svelte       # Feed 详情页
    ├── groups/
    │   └── [id]/
    │       └── +page.svelte       # 分组详情页
    ├── items/
    │   └── [id]/
    │       └── +page.svelte       # 文章详情页
    ├── bookmarks/
    │   └── +page.svelte           # 书签页
    ├── search/
    │   └── +page.svelte           # 搜索页
    └── settings/
        └── +page.svelte           # 设置页
```

### 4.2 组件设计

**UI 组件库** (lib/components/)
- `ActionSearch.svelte` - 搜索操作
- `FeedActionImport.svelte` - 导入 Feed 母组件
- `FeedActionRefresh.svelte` - 刷新操作
- `ItemActionBookmark.svelte` - 书签操作
- `ItemActionMarkAllasRead.svelte` - 全部标记已读
- `ItemList.svelte` - 文章列表组件
- `Sidebar.svelte` - 侧边栏（分组、Feed 树）
- `PageNavHeader.svelte` - 页面导航头
- `Pagination.svelte` - 分页
- `ThemeController.svelte` - 深色模式切换

### 4.3 状态管理

**全局状态** (lib/state.svelte.ts)
```typescript
export const globalState = $state({
    groups: [] as Group[],      // 所有分组
    feeds: [] as Feed[]         // 所有 Feed
});

// 状态更新函数
- setGlobalFeeds(feeds)         // 更新 Feed 列表
- setGlobalGroups(groups)       // 更新分组列表
- updateUnreadCount(feedId, change)  // 增减未读数
```

### 4.4 API 调用方式

**HTTP 客户端** (lib/api/api.ts)
```typescript
export const api = ky.create({
    prefixUrl: '/api',
    retry: 0,
    throwHttpErrors: true,
    credentials: 'same-origin',  // 自动携带 Cookie
});
```

---

## 5. 核心功能实现

### 5.1 RSS 抓取和解析

**Feed 拉取流程** (service/pull/pull.go)
```
后台服务启动
└── 每 30 分钟执行一次
    └── PullAll()
        ├── 获取所有 Feed（非暂停）
        ├── 并发拉取（最多 10 个并发）
        └── 记录成功/失败
```

**单个 Feed 拉取** (service/pull/singlefeed.go)
```
1. HTTP GET 请求 (带 User-Agent: fusion/1.0)
2. 用 gofeed 解析 (RSS/Atom/JSON)
3. 提取标题、链接、内容、发布时间
4. 生成 GUID (若无则使用 Link)
5. 插入新文章，更新 LastBuild
```

**失败处理** (service/pull/handle.go)
- 连续失败时指数退避: interval * (1.8 ^ failures)
- 最大退避: 7 天

### 5.2 定时刷新机制

**Puller 后台服务**
- 每 30 分钟执行一次
- 最多 10 个并发拉取
- 支持手动触发刷新

### 5.3 用户认证

**认证流程**
1. 环境变量 `PASSWORD` -> 启用认证
2. 启动时哈希密码，存储在内存
3. 登录请求验证密码哈希
4. 成功后创建会话 Cookie

---

## 6. 数据库设计

### 6.1 表结构

**feeds 表**
```sql
CREATE TABLE feeds (
    id INTEGER PRIMARY KEY,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,  -- 软删除

    name TEXT NOT NULL,
    link TEXT NOT NULL,
    last_build DATETIME,
    failure TEXT DEFAULT '',
    consecutive_failures INTEGER DEFAULT 0,
    suspended BOOLEAN DEFAULT false,
    req_proxy TEXT,

    group_id INTEGER,
    FOREIGN KEY (group_id) REFERENCES groups(id),
    UNIQUE INDEX idx_link (link, deleted_at)
);
```

**groups 表**
```sql
CREATE TABLE groups (
    id INTEGER PRIMARY KEY,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,

    name TEXT NOT NULL,
    UNIQUE INDEX idx_name (name, deleted_at)
);
```

**items 表**
```sql
CREATE TABLE items (
    id INTEGER PRIMARY KEY,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,

    title TEXT,
    guid TEXT,
    link TEXT,
    content TEXT,
    pub_date DATETIME,
    unread BOOLEAN DEFAULT true INDEX,
    bookmark BOOLEAN DEFAULT false INDEX,

    feed_id INTEGER NOT NULL,
    FOREIGN KEY (feed_id) REFERENCES feeds(id),
    UNIQUE INDEX idx_guid (guid, feed_id, deleted_at)
);
```

### 6.2 关键关系
```
groups 1 -------- * feeds 1 -------- * items
```

---

## 7. API 接口列表

### 认证接口

| 方法 | 路径 | 请求体 | 响应 | 说明 |
|------|------|--------|------|------|
| POST | /api/sessions | `{password}` | 201 | 登录 |
| DELETE | /api/sessions | - | 204 | 登出 |

### Feed 接口

| 方法 | 路径 | 参数/请求体 | 说明 |
|------|------|--------|------|
| GET | /api/feeds | `?have_unread=true&have_bookmark=true` | 列表 |
| GET | /api/feeds/:id | - | 详情 |
| POST | /api/feeds | `{group_id, feeds: [{name, link}]}` | 创建 |
| POST | /api/feeds/validation | `{link}` | 验证 URL |
| PATCH | /api/feeds/:id | `{name?, link?, suspended?}` | 更新 |
| DELETE | /api/feeds/:id | - | 删除 |
| POST | /api/feeds/refresh | `{id?: number, all?: boolean}` | 刷新 |

### Group 接口

| 方法 | 路径 | 请求体 | 说明 |
|------|------|--------|------|
| GET | /api/groups | - | 全部 |
| POST | /api/groups | `{name}` | 创建 |
| PATCH | /api/groups/:id | `{name}` | 更新 |
| DELETE | /api/groups/:id | - | 删除 |

### Item 接口

| 方法 | 路径 | 参数/请求体 | 说明 |
|------|------|--------|------|
| GET | /api/items | `?page=1&page_size=12&keyword=&feed_id=&group_id=&unread=&bookmark=` | 列表 |
| GET | /api/items/:id | - | 详情 |
| PATCH | /api/items/:id/bookmark | `{bookmark}` | 书签 |
| PATCH | /api/items/-/unread | `{ids: [], unread}` | 批量标记 |
| DELETE | /api/items/:id | - | 删除 |

---

## 8. 配置系统

### 环境变量

```bash
# Web 服务器配置
HOST="0.0.0.0"          # 监听地址
PORT=8080               # 监听端口

# 安全配置
PASSWORD="fusion"           # 登录密码（空=禁用认证）
SECURE_COOKIE=false         # 启用 Secure Cookie
TLS_CERT=""                 # TLS 证书文件路径
TLS_KEY=""                  # TLS 密钥文件路径

# 数据库配置
DB="fusion.db"          # SQLite 数据库文件路径
```

---

## 9. 代码质量评估

### 优势
- 清晰的分层架构 (API -> Server -> Repo -> Model)
- 接口驱动设计 (易于测试和扩展)
- 包之间低耦合
- 命名规范和一致性好

### 潜在问题

| 问题 | 位置 | 严重性 | 建议 |
|------|------|--------|------|
| 同步计算未读数 | repo/feed.go | 中等 | 优化为单条 SQL |
| User-Agent 被拦截 | pkg/httpx/ | 中等 | 改为浏览器 UA |
| 无数据清理策略 | items 表 | 低 | 添加自动清理 |

### 安全审计

**已实施**
- 密码 PBKDF2 哈希
- 恒定时间比较
- SQL 参数化查询
- DOMPurify (前端 XSS 防护)

**建议加强**
- 添加速率限制
- 日志敏感信息脱敏

---

## 10. 改造建议

### 容易扩展的点

1. **多用户支持**
   - 添加 `users` 表
   - 修改认证为用户名+密码

2. **全文搜索**
   - 使用 SQLite FTS

3. **Feed 标签系统**
   - 添加 `tags` 和 `feed_tags` 表

4. **通知/提醒**
   - Web Push API

5. **主题定制**
   - 多主题切换

### 需要注意的地方

1. **Feed 更新并发控制**
   - 当前限制 10 个并发
   - 建议添加可配置并发数

2. **大规模数据**
   - Item 表可能快速增长
   - 需要清理策略

3. **缓存策略**
   - 当前无缓存
   - 建议添加内存缓存

---

## 总结

Fusion 是一个**设计精妙、架构清晰**的 RSS 阅读器项目：

**核心优势**
- 轻量级 Go 后端 + Svelte 前端
- 清晰的分层架构便于维护和扩展
- SQLite 自托管友好，零运维成本
- 功能完整：分组、书签、搜索、OPML、PWA、深色模式、多语言

**推荐改造方向**
- 多用户支持
- 全文搜索
- 高级标签系统
- 实时推送通知
- User-Agent 修改（解决 Reddit 等网站拦截问题）

项目代码质量整体良好，适合二次开发和部署。
