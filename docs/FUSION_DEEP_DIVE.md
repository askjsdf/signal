# Fusion 深入调研报告

> 本报告为香水行业情报系统改造项目提供技术参考
> 更新日期: 2026-01-01

---

## 一、项目概述

### 1.1 基本信息

| 项目 | 说明 |
|------|------|
| **名称** | Fusion |
| **定位** | 轻量级 RSS 订阅聚合和阅读器 |
| **仓库** | https://github.com/0x2E/fusion |
| **许可证** | MIT |
| **技术栈** | Go + Echo + GORM + SQLite + Svelte |

### 1.2 代码规模

| 部分 | 文件数 | 代码行数 |
|------|--------|----------|
| Go 后端（不含测试） | 31 | ~2,348 |
| 前端 (Svelte + TS) | 69 | ~4,496 |
| **总计** | 100 | **~6,844** |

### 1.3 核心特性

- RSS/Atom/JSON Feed 订阅
- 分组管理
- 书签收藏
- 全文搜索
- 自动 Feed 发现
- OPML 导入导出
- PWA 支持
- 深色模式
- 多语言 (i18n)
- 单用户密码保护

---

## 二、目录结构

```
fusion/
├── cmd/                          # 命令行入口
│   └── server/
│       └── server.go             # 主入口 (54行)
│
├── api/                          # API 层 (Echo 框架)
│   ├── api.go                    # 路由定义 (200行)
│   ├── feed.go                   # Feed API (116行)
│   ├── item.go                   # Item API (87行)
│   ├── group.go                  # Group API (50行)
│   └── session.go                # 认证 API (68行)
│
├── server/                       # 业务逻辑层
│   ├── feed.go                   # Feed 服务 (202行)
│   ├── feed_form.go              # Feed DTO (80行)
│   ├── item.go                   # Item 服务 (106行)
│   ├── item_form.go              # Item DTO (56行)
│   ├── group.go                  # Group 服务 (60行)
│   ├── group_form.go             # Group DTO (25行)
│   ├── form.go                   # 通用表单 (20行)
│   └── error.go                  # 业务错误 (25行)
│
├── repo/                         # 数据访问层
│   ├── repo.go                   # DB 初始化 (128行)
│   ├── feed.go                   # Feed DAO (102行)
│   ├── item.go                   # Item DAO (93行)
│   ├── group.go                  # Group DAO (60行)
│   └── error.go                  # 错误定义 (12行)
│
├── model/                        # 数据模型
│   ├── feed.go                   # Feed 模型 (44行)
│   ├── item.go                   # Item 模型 (26行)
│   └── group.go                  # Group 模型 (17行)
│
├── service/                      # 后台服务
│   └── pull/                     # RSS 拉取服务
│       ├── pull.go               # 拉取调度 (98行)
│       ├── singlefeed.go         # 单 Feed 拉取 (108行)
│       ├── handle.go             # 失败处理 (45行)
│       ├── backoff.go            # 退避算法 (25行)
│       └── client/
│           ├── client.go         # HTTP 客户端 (80行)
│           └── parse.go          # Feed 解析 (95行)
│
├── auth/                         # 认证模块
│   └── password.go               # 密码哈希 (45行)
│
├── conf/                         # 配置管理
│   └── conf.go                   # 环境变量 (79行)
│
├── pkg/                          # 工具包
│   ├── httpx/                    # HTTP 工具
│   └── ptr/                      # 指针工具
│
├── frontend/                     # 前端代码
│   ├── src/
│   │   ├── routes/               # 页面路由
│   │   ├── lib/                  # 共享库
│   │   │   ├── api/              # API 调用
│   │   │   ├── components/       # UI 组件
│   │   │   ├── i18n/             # 国际化
│   │   │   └── ...
│   │   └── app.html
│   ├── package.json
│   ├── vite.config.ts
│   └── svelte.config.js
│
├── .env                          # 环境配置
├── go.mod                        # Go 依赖
├── Dockerfile                    # Docker 构建
└── scripts.sh                    # 构建脚本
```

---

## 三、后端架构详解

### 3.1 分层架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         HTTP 请求                                │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                      API 层 (api/*.go)                           │
│  职责: 路由定义、中间件、请求绑定验证、响应格式化                    │
│  框架: Echo v4                                                   │
│  文件: api.go, feed.go, item.go, group.go, session.go           │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Server 层 (server/*.go)                       │
│  职责: 业务逻辑处理、数据转换、错误处理                             │
│  模式: 依赖注入 (接口驱动)                                        │
│  文件: feed.go, item.go, group.go, *_form.go                    │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Repo 层 (repo/*.go)                          │
│  职责: 数据库 CRUD 操作                                          │
│  框架: GORM                                                      │
│  文件: repo.go, feed.go, item.go, group.go                      │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Model 层 (model/*.go)                         │
│  职责: 数据模型定义                                               │
│  文件: feed.go, item.go, group.go                               │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                        SQLite 数据库                             │
└─────────────────────────────────────────────────────────────────┘
```

### 3.2 核心依赖

```go
// go.mod 关键依赖
github.com/labstack/echo/v4 v4.13.3     // Web 框架
gorm.io/gorm v1.25.12                    // ORM
glebarez/sqlite v1.11.0                  // SQLite 驱动
github.com/mmcdole/gofeed v1.3.0         // RSS/Atom 解析
github.com/0x2E/feedfinder v0.0.3        // Feed 自动发现
github.com/gorilla/sessions v1.4.0       // 会话管理
github.com/go-playground/validator/v10   // 数据验证
golang.org/x/crypto v0.37.0              // 密码加密
```

### 3.3 启动流程

```go
// cmd/server/server.go
func main() {
    // 1. 初始化日志 (slog)
    slog.SetDefault(...)

    // 2. 加载配置
    config, err := conf.Load()

    // 3. 初始化数据库
    repo.Init(config.DB)

    // 4. 启动 RSS 拉取后台服务 (goroutine)
    go pull.NewPuller(...).Run()

    // 5. 启动 HTTP 服务器
    api.Run(api.Params{
        Host: config.Host,
        Port: config.Port,  // 默认 8085
        ...
    })
}
```

### 3.4 中间件栈

```go
// api/api.go 中间件执行顺序
1. Recover()              // 异常恢复
2. RequestLogger()        // 请求日志 (仅 /api 路径)
3. Timeout(30s)           // 请求超时
4. Session()              // Cookie 会话
5. RemoveTrailingSlash()  // 移除末尾斜杠
6. Cache-Control          // 静态资源缓存 (/_app/* 30天)
7. Static()               // 前端静态文件服务
8. Auth Middleware        // 认证检查 (仅 /api 路径)
```

---

## 四、数据模型详解

### 4.1 ER 图

```
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│     groups      │       │      feeds      │       │      items      │
├─────────────────┤       ├─────────────────┤       ├─────────────────┤
│ id (PK)         │──┐    │ id (PK)         │──┐    │ id (PK)         │
│ name            │  │    │ name            │  │    │ title           │
│ created_at      │  │    │ link (UNIQUE)   │  │    │ guid (UNIQUE*)  │
│ updated_at      │  │    │ last_build      │  │    │ link            │
│ deleted_at      │  │    │ failure         │  │    │ content         │
└─────────────────┘  │    │ consecutive_    │  │    │ pub_date        │
                     │    │   failures      │  │    │ unread          │
                     │    │ suspended       │  │    │ bookmark        │
                     │    │ req_proxy       │  │    │ feed_id (FK)────┤
                     └───►│ group_id (FK)   │  │    │ created_at      │
                          │ created_at      │  │    │ updated_at      │
                          │ updated_at      │  │    │ deleted_at      │
                          │ deleted_at      │  └───►└─────────────────┘
                          └─────────────────┘

关系:
- groups 1:N feeds (一个分组有多个订阅源)
- feeds 1:N items (一个订阅源有多篇文章)
- UNIQUE 约束: (guid, feed_id, deleted_at)
```

### 4.2 Feed 模型

```go
// model/feed.go
type Feed struct {
    ID        uint                      `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt soft_delete.DeletedAt     `gorm:"uniqueIndex:idx_link"`

    Name                *string         `gorm:"name;not null"`
    Link                *string         `gorm:"link;not null;uniqueIndex:idx_link"`
    LastBuild           *time.Time      `gorm:"last_build"`
    Failure             *string         `gorm:"failure;default:''"`
    ConsecutiveFailures uint            `gorm:"consecutive_failures;default:0"`
    Suspended           *bool           `gorm:"suspended;default:false"`

    FeedRequestOptions                  // 嵌入: ReqProxy

    GroupID     uint
    Group       Group
    UnreadCount int                     `gorm:"-:all"` // 计算字段，不存储
}

type FeedRequestOptions struct {
    ReqProxy *string `gorm:"req_proxy"` // HTTP 代理
}
```

### 4.3 Item 模型

```go
// model/item.go
type Item struct {
    ID        uint                      `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt soft_delete.DeletedAt     `gorm:"uniqueIndex:idx_guid"`

    Title    *string                    `gorm:"title"`
    GUID     *string                    `gorm:"guid;uniqueIndex:idx_guid"`
    Link     *string                    `gorm:"link"`
    Content  *string                    `gorm:"content"`
    PubDate  *time.Time                 `gorm:"pub_date"`
    Unread   *bool                      `gorm:"unread;default:true;index"`
    Bookmark *bool                      `gorm:"bookmark;default:false;index"`

    FeedID uint                         `gorm:"feed_id;uniqueIndex:idx_guid"`
    Feed   Feed
}
```

### 4.4 Group 模型

```go
// model/group.go
type Group struct {
    ID        uint                      `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt soft_delete.DeletedAt     `gorm:"uniqueIndex:idx_name"`

    Name *string                        `gorm:"name;not null;uniqueIndex:idx_name"`
}
```

---

## 五、API 接口详解

### 5.1 路由总览

```
POST   /api/sessions              # 登录
DELETE /api/sessions              # 登出

GET    /api/feeds                 # Feed 列表
GET    /api/feeds/:id             # Feed 详情
POST   /api/feeds                 # 创建 Feed
POST   /api/feeds/validation      # 验证 Feed URL
PATCH  /api/feeds/:id             # 更新 Feed
DELETE /api/feeds/:id             # 删除 Feed
POST   /api/feeds/refresh         # 刷新 Feed

GET    /api/groups                # Group 列表
POST   /api/groups                # 创建 Group
PATCH  /api/groups/:id            # 更新 Group
DELETE /api/groups/:id            # 删除 Group

GET    /api/items                 # Item 列表 (分页)
GET    /api/items/:id             # Item 详情
PATCH  /api/items/:id/bookmark    # 更新书签
PATCH  /api/items/-/unread        # 批量更新已读
DELETE /api/items/:id             # 删除 Item
```

### 5.2 关键接口详解

#### 获取 Item 列表
```
GET /api/items?page=1&page_size=12&keyword=&feed_id=&group_id=&unread=&bookmark=

响应:
{
  "total": 156,
  "items": [
    {
      "id": 1,
      "title": "文章标题",
      "link": "https://example.com/article",
      "content": "<p>文章内容...</p>",
      "unread": true,
      "bookmark": false,
      "pub_date": "2026-01-01T12:00:00Z",
      "updated_at": "2026-01-01T12:00:00Z",
      "feed": {
        "id": 1,
        "name": "Feed Name",
        "link": "https://example.com/feed"
      }
    }
  ]
}
```

#### 创建 Feed
```
POST /api/feeds
{
  "group_id": 1,
  "feeds": [
    {
      "name": "Feed Name",
      "link": "https://example.com/feed",
      "request_options": {
        "proxy": ""
      }
    }
  ]
}

响应:
{
  "ids": [1]
}
```

---

## 六、RSS 拉取服务详解

### 6.1 拉取流程

```
┌─────────────────────────────────────────────────────────────────┐
│                      Puller 后台服务                             │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   启动后立即执行一次 PullAll()                                    │
│          ↓                                                       │
│   每 30 分钟执行一次 PullAll()                                   │
│          ↓                                                       │
│   ┌─────────────────────────────────────────────────────────┐   │
│   │ PullAll()                                                │   │
│   │   1. 获取所有 Feed (非暂停)                              │   │
│   │   2. 并发拉取 (最多 10 个 goroutine)                     │   │
│   │   3. 等待所有拉取完成                                    │   │
│   └─────────────────────────────────────────────────────────┘   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                     SingleFeedPuller                             │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   Pull(feed)                                                     │
│      ↓                                                           │
│   HTTP GET 请求 (User-Agent: fusion/1.0)                        │
│      ↓                                                           │
│   gofeed 解析 (RSS/Atom/JSON)                                   │
│      ↓                                                           │
│   提取字段: Title, Link, Content, PubDate, GUID                 │
│      ↓                                                           │
│   ┌─────────────────────────────────────┐                       │
│   │ 成功:                               │                       │
│   │   - 插入新 Item (冲突时忽略)        │                       │
│   │   - 更新 LastBuild                  │                       │
│   │   - 清空 Failure                    │                       │
│   │   - 重置 ConsecutiveFailures = 0   │                       │
│   └─────────────────────────────────────┘                       │
│   ┌─────────────────────────────────────┐                       │
│   │ 失败:                               │                       │
│   │   - 记录 Failure 错误信息           │                       │
│   │   - ConsecutiveFailures++           │                       │
│   │   - 指数退避: interval * 1.8^n      │                       │
│   │   - 最大退避: 7 天                  │                       │
│   └─────────────────────────────────────┘                       │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### 6.2 关键代码

```go
// service/pull/pull.go
var interval = 30 * time.Minute

func (p *Puller) Run() {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    for {
        p.PullAll(context.Background(), false)
        <-ticker.C
    }
}

func (p *Puller) PullAll(ctx context.Context, force bool) error {
    feeds, _ := p.feedRepo.List(nil)

    routinePool := make(chan struct{}, 10) // 最多 10 并发
    wg := sync.WaitGroup{}

    for _, f := range feeds {
        routinePool <- struct{}{}
        wg.Add(1)
        go func(f *model.Feed) {
            defer func() {
                wg.Done()
                <-routinePool
            }()
            p.do(ctx, f, force)
        }(f)
    }
    wg.Wait()
    return nil
}
```

---

## 七、前端架构详解

### 7.1 技术栈

| 技术 | 版本 | 用途 |
|------|------|------|
| Svelte | 5.37.3 | 前端框架 |
| SvelteKit | 2.27.1 | 全栈框架 |
| Tailwind CSS | 4.1.11 | CSS 工具库 |
| daisyUI | 5.0.50 | UI 组件库 |
| Vite | 7.0.6 | 构建工具 |
| ky | 1.8.2 | HTTP 客户端 |
| DOMPurify | 3.2.6 | XSS 防护 |
| lucide-svelte | 0.536.0 | 图标库 |
| TypeScript | 5.9.2 | 类型系统 |

### 7.2 路由结构

```
src/routes/
├── +layout.svelte                    # 根布局
├── +layout.ts                        # 根布局加载器
├── login/
│   └── +page.svelte                  # 登录页
└── (authed)/                         # 认证保护路由组
    ├── +layout.svelte                # 主布局 (侧边栏)
    ├── +layout.ts
    ├── +page.svelte                  # 首页 (Feed 列表)
    ├── +page.ts
    ├── all/
    │   ├── +page.svelte              # 全部文章
    │   └── +page.ts
    ├── feeds/
    │   └── [id]/
    │       ├── +page.svelte          # Feed 详情
    │       ├── +page.ts
    │       └── ActionMenu.svelte     # Feed 操作菜单
    ├── groups/
    │   └── [id]/
    │       ├── +page.svelte          # 分组详情
    │       └── +page.ts
    ├── items/
    │   └── [id]/
    │       ├── +page.svelte          # 文章详情
    │       ├── +page.ts
    │       └── ItemSwitcher.svelte   # 文章切换器
    ├── bookmarks/
    │   ├── +page.svelte              # 书签页
    │   └── +page.ts
    ├── search/
    │   ├── +page.svelte              # 搜索页
    │   └── +page.ts
    └── settings/
        ├── +page.svelte              # 设置页
        ├── Section.svelte
        ├── AppearanceSection.svelte
        ├── GlobalActionSection.svelte
        └── GroupSection.svelte
```

### 7.3 组件库

```
src/lib/components/
├── ActionSearch.svelte               # 搜索框
├── FeedActionImport.svelte           # 导入 Feed
├── FeedActionRefresh.svelte          # 刷新 Feed
├── FeedEditModal.svelte              # 编辑 Feed 弹窗
├── GroupEditModal.svelte             # 编辑分组弹窗
├── ItemActionBookmark.svelte         # 书签操作
├── ItemActionMarkAllasRead.svelte    # 全部已读
├── ItemActionUnread.svelte           # 未读操作
├── ItemList.svelte                   # 文章列表
├── PageNavHeader.svelte              # 页面头部导航
├── Pagination.svelte                 # 分页组件
├── ShortcutHelpModal.svelte          # 快捷键帮助
├── Sidebar.svelte                    # 侧边栏
├── ThemeController.svelte            # 主题切换
└── ...
```

### 7.4 API 调用层

```typescript
// src/lib/api/api.ts
export const api = ky.create({
    prefixUrl: '/api',
    retry: 0,
    throwHttpErrors: true,
    credentials: 'same-origin',
    hooks: {
        beforeError: [
            async (error) => {
                if (response.status === 401) {
                    await goto('/login');
                }
                return error;
            }
        ]
    }
});

// src/lib/api/item.ts
export async function listItems(options?: ListFilter) {
    return await api.get('items', { searchParams: options })
        .json<{ total: number; items: Item[] }>();
}

export async function getItem(id: number) {
    return api.get('items/' + id).json<Item>();
}

export async function updateBookmark(id: number, bookmark: boolean) {
    return api.patch('items/' + id + '/bookmark', {
        json: { bookmark }
    });
}
```

### 7.5 全局状态

```typescript
// src/lib/state.svelte.ts
export const globalState = $state({
    groups: [] as Group[],
    feeds: [] as Feed[]
});

export function setGlobalFeeds(feeds: Feed[]) {
    globalState.feeds = feeds;
}

export function setGlobalGroups(groups: Group[]) {
    globalState.groups = groups;
}

export function updateUnreadCount(feedId: number, change: number) {
    const feed = globalState.feeds.find((f) => f.id === feedId);
    if (feed) {
        feed.unread_count = Math.max(0, (feed.unread_count || 0) + change);
    }
}
```

### 7.6 TypeScript 类型

```typescript
// src/lib/api/model.ts
export type Group = {
    id: number;
    name: string;
};

export type Feed = {
    id: number;
    name: string;
    link: string;
    failure: string;
    updated_at: Date;
    suspended: boolean;
    req_proxy: string;
    unread_count: number;
    group: Group;
};

export type Item = {
    id: number;
    title: string;
    link: string;
    content: string;
    unread: boolean;
    bookmark: boolean;
    pub_date: Date;
    updated_at: Date;
    feed: Pick<Feed, 'id' | 'name' | 'link'>;
};
```

---

## 八、配置系统

### 8.1 环境变量

```bash
# .env
HOST="0.0.0.0"           # 监听地址
PORT=8085                # 监听端口
PASSWORD="fusion"        # 登录密码 (空=禁用认证)
DB="fusion.db"           # SQLite 数据库路径
SECURE_COOKIE=false      # 安全 Cookie
TLS_CERT=""              # TLS 证书
TLS_KEY=""               # TLS 密钥
```

### 8.2 Vite 配置

```typescript
// frontend/vite.config.ts
export default defineConfig({
    plugins: [tailwindcss(), sveltekit()],
    server: {
        port: 5175,      // 开发服务器端口
        proxy: {
            '/api': {
                target: 'http://localhost:8085',
                changeOrigin: true
            }
        }
    }
});
```

---

## 九、改造扩展点分析

### 9.1 数据模型扩展

#### Item 表新增字段 (AI 分析)

```go
// model/item.go 扩展
type Item struct {
    // ... 现有字段 ...

    // AI 分析结果
    AISummary     *string    `gorm:"ai_summary"`      // AI 摘要
    AICategory    *string    `gorm:"ai_category"`     // 分类
    AISentiment   *string    `gorm:"ai_sentiment"`    // 情感
    AIImportance  *int       `gorm:"ai_importance"`   // 重要性 1-100
    AIEntities    *string    `gorm:"ai_entities"`     // JSON 实体
    AIProcessedAt *time.Time `gorm:"ai_processed_at"` // 处理时间
}
```

#### 新增表

```go
// model/perfume.go - 香水档案
type Perfume struct {
    ID              uint
    Name            string
    Brand           string
    Perfumer        string
    LaunchYear      int
    FragranceFamily string
    TopNotes        string  // JSON
    MiddleNotes     string  // JSON
    BaseNotes       string  // JSON
    FragranticaID   string
    MentionCount    int
    SentimentScore  float64
}

// model/alert.go - 预警
type Alert struct {
    ID        uint
    RuleID    uint
    ItemID    uint
    Message   string
    Read      bool
    CreatedAt time.Time
}

type AlertRule struct {
    ID        uint
    Name      string
    RuleType  string  // brand/keyword/price/sentiment
    Condition string  // JSON
    Enabled   bool
}
```

### 9.2 API 扩展

```go
// 新增路由 (api/api.go)

// AI 处理 (供 n8n 调用)
GET    /api/items?ai_processed=false   // 获取未处理文章
PATCH  /api/items/:id/ai               // 单条 AI 结果回写
PATCH  /api/items/batch/ai             // 批量 AI 结果回写

// 香水档案
GET    /api/perfumes                   // 香水列表
GET    /api/perfumes/:id               // 香水详情
POST   /api/perfumes                   // 创建香水
PATCH  /api/perfumes/:id               // 更新香水
GET    /api/perfumes/:id/items         // 相关情报

// 仪表盘
GET    /api/dashboard/summary          // 今日概览
GET    /api/dashboard/top-items        // 今日必看
GET    /api/dashboard/trends           // 趋势数据

// 预警
GET    /api/alerts                     // 预警列表
PATCH  /api/alerts/:id/read            // 标记已读
GET    /api/alert-rules                // 规则列表
POST   /api/alert-rules                // 创建规则
DELETE /api/alert-rules/:id            // 删除规则
```

### 9.3 前端扩展

```
新增路由:
├── (authed)/
│   ├── dashboard/                # 情报仪表盘 (首页)
│   │   └── +page.svelte
│   ├── perfumes/                 # 香水档案
│   │   ├── +page.svelte          # 列表
│   │   └── [id]/
│   │       └── +page.svelte      # 详情
│   ├── trends/                   # 趋势分析
│   │   └── +page.svelte
│   └── alerts/                   # 预警中心
│       └── +page.svelte

新增组件:
├── lib/components/
│   ├── charts/                   # 图表组件
│   │   ├── TrendChart.svelte
│   │   └── PieChart.svelte
│   ├── DashboardCard.svelte      # 仪表盘卡片
│   ├── PerfumeCard.svelte        # 香水卡片
│   └── AlertItem.svelte          # 预警条目

新增 API:
├── lib/api/
│   ├── dashboard.ts              # 仪表盘 API
│   ├── perfume.ts                # 香水 API
│   └── alert.ts                  # 预警 API

新增类型:
├── lib/api/model.ts
│   ├── Perfume                   # 香水类型
│   ├── Alert                     # 预警类型
│   └── DashboardData             # 仪表盘数据类型
```

---

## 十、改造优先级建议

### Phase 1: 基础扩展 (1-2天)
1. Item 模型添加 AI 字段
2. 添加 AI 处理 API
3. 测试 n8n 集成

### Phase 2: 仪表盘 (3-5天)
1. 后端: dashboard API
2. 前端: 仪表盘页面
3. 替换首页

### Phase 3: 香水档案 (1周)
1. Perfume 模型和 API
2. 前端香水列表/详情页
3. AI 实体关联

### Phase 4: 预警系统 (1周)
1. Alert 模型和 API
2. 前端预警中心
3. n8n 预警触发

---

## 十一、注意事项

### 11.1 代码风格
- Go: 标准 Go 风格，使用 gofmt
- TypeScript: ESLint + Prettier
- Svelte: Svelte 5 runes 语法 ($state, $derived)

### 11.2 数据库迁移
- GORM AutoMigrate 自动处理
- 添加新字段无需手动迁移
- 建议测试前备份 fusion.db

### 11.3 前端开发
- 开发模式: http://localhost:5175
- API 代理到 http://localhost:8085
- 热重载自动生效

### 11.4 后端开发
- 修改后需重启: go run cmd/server/server.go
- 或使用 air 热重载

---

## 十二、参考资源

- Fusion 仓库: https://github.com/0x2E/fusion
- Echo 文档: https://echo.labstack.com/
- GORM 文档: https://gorm.io/docs/
- SvelteKit 文档: https://svelte.dev/docs/kit
- daisyUI 文档: https://daisyui.com/
- Tailwind CSS: https://tailwindcss.com/

---

*报告完成于 2026-01-01*
