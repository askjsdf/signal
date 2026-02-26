# 香水情报分析系统 - 产品规划文档

> 基于 RSSHub + Fusion + n8n + AI 构建的香水行业垂直情报平台

---

## 一、项目背景

### 1.1 项目起源

本项目基于两个开源项目进行改造：

| 项目 | 作用 | 技术栈 |
|------|------|--------|
| **RSSHub** | RSS 生成器，将各类网站内容转为 RSS | Node.js + TypeScript |
| **Fusion** | RSS 阅读器，订阅管理和内容展示 | Go + Svelte |

### 1.2 核心洞察

**RSSHub 的本质**：
- 不是 RSS 阅读器，而是「RSS 生成器」
- 本质是「爬虫 + 格式转换」
- 支持 1533+ 网站路由，由社区贡献

**Fusion 的本质**：
- 轻量级 RSS 聚合阅读器
- 定时拉取 RSS → 解析 → 存储 → 展示
- 数据存储在本地 SQLite

**工作流程**：
```
各类网站 → RSSHub(生成RSS) → Fusion(拉取存储) → 用户阅读
```

### 1.3 改造方向

将通用 RSS 阅读器改造为：
```
香水行业垂直情报分析系统
```

---

## 二、目标用户

| 用户类型 | 核心需求 |
|----------|----------|
| 香水品牌市场部 | 竞品监控、市场趋势、口碑分析 |
| 香水产品经理 | 新品情报、香调趋势、用户反馈 |
| 香水电商运营 | 价格监控、促销情报、爆款追踪 |
| 调香师/香评人 | 行业动态、新品评测、技术创新 |
| 香水收藏/投资者 | 限量版信息、价格走势、市场热度 |

---

## 三、系统架构

### 3.1 整体架构

```
┌─────────────────────────────────────────────────────────────────┐
│                        香水情报分析系统                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│   ┌─────────────┐                                              │
│   │  信息源层    │  Fragrantica / 品牌官网 / 小红书 / 电商...   │
│   └──────┬──────┘                                              │
│          │                                                      │
│          ▼                                                      │
│   ┌─────────────┐                                              │
│   │  采集层     │  RSSHub - 生成标准 RSS                       │
│   │  (RSSHub)   │  支持 Cookie/登录态配置                      │
│   └──────┬──────┘                                              │
│          │                                                      │
│          ▼                                                      │
│   ┌─────────────┐                                              │
│   │  存储层     │  Fusion - 拉取、存储、基础展示               │
│   │  (Fusion)   │  SQLite 数据库                               │
│   └──────┬──────┘                                              │
│          │                                                      │
│          ▼                                                      │
│   ┌─────────────┐                                              │
│   │  处理层     │  n8n - AI 分析流水线                         │
│   │  (n8n)      │  去重/分类/摘要/实体提取/情感分析            │
│   └──────┬──────┘                                              │
│          │                                                      │
│          ▼                                                      │
│   ┌─────────────┐                                              │
│   │  展示层     │  情报仪表盘 - 今日必看/趋势/预警             │
│   │  (Fusion)   │  香水档案库 - 结构化香水数据                 │
│   └─────────────┘                                              │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 3.2 为什么选择 n8n 处理 AI

| 维度 | Fusion 内置 AI | n8n 独立处理 |
|------|----------------|--------------|
| 开发复杂度 | 高，改 Go 代码 | 低，可视化拖拽 |
| 灵活性 | 低，改逻辑要改代码 | 高，随时调整流程 |
| 调试 | 难，看日志 | 易，可视化调试 |
| Prompt 迭代 | 改代码重新部署 | 直接改节点 |
| A/B 测试 | 困难 | 复制流程即可 |

**结论**：AI 流程变化快，n8n 更适合快速迭代。

### 3.3 各组件职责

```
┌──────────────┬────────────────────────────────────┐
│    组件      │              职责                  │
├──────────────┼────────────────────────────────────┤
│   RSSHub     │ • 采集各类香水信息源               │
│              │ • 转换为标准 RSS 格式              │
│              │ • 处理登录态/Cookie                │
├──────────────┼────────────────────────────────────┤
│   Fusion     │ • 定时拉取 RSS                     │
│              │ • 原始数据存储                     │
│              │ • 提供 API 接口                    │
│              │ • 情报展示界面                     │
├──────────────┼────────────────────────────────────┤
│    n8n       │ • 定时处理新文章                   │
│              │ • 调用 AI 分析                     │
│              │ • 去重/分类/聚合                   │
│              │ • 生成每日摘要                     │
│              │ • 触发预警通知                     │
├──────────────┼────────────────────────────────────┤
│  AI (GPT/    │ • 内容摘要生成                     │
│   Claude)    │ • 实体提取（品牌/香水/香调）       │
│              │ • 情感分析                         │
│              │ • 重要性评分                       │
└──────────────┴────────────────────────────────────┘
```

---

## 四、信息源规划

### 4.1 香水行业 RSS 源

| 类别 | 来源 | RSS 链接 | 内容 |
|------|------|----------|------|
| **专业媒体** | Now Smell This | `https://nstperfume.com/feed/` | 新品、评测 |
| | CaFleureBon | `https://www.cafleurebon.com/feed/` | 评测、访谈 |
| | Fragrantica | `https://www.fragrantica.com/rss.php` | 新品、评分 |
| | Kafkaesque | `https://www.kafkaesqueblog.com/feed/` | 深度评测 |
| | Persolaise | `https://persolaise.com/feed/` | 行业分析 |
| **社交媒体** | 小红书 | 通过 RSSHub | KOL 测评 |
| | 微博 | 通过 RSSHub | 品牌动态 |
| | Twitter/X | 通过 RSSHub | 国际动态 |
| **电商平台** | 淘宝 | 通过 RSSHub | 价格、销量 |
| | 京东 | 通过 RSSHub | 价格、评价 |
| **品牌官网** | Dior | 待开发 | 新品发布 |
| | Chanel | 待开发 | 新品发布 |

### 4.2 RSSHub 配置要点

需要配置认证的源：
```bash
# /RSSHub/.env

# Twitter (获取国际香水博主动态)
TWITTER_AUTH_TOKEN=xxx

# B站 (国内香水 UP 主)
BILIBILI_COOKIE_xxx=xxx

# 小红书 (如有路由)
XIAOHONGSHU_COOKIE=xxx

# 微博
WEIBO_COOKIES=xxx
```

---

## 五、数据模型设计

### 5.1 现有 Fusion 模型

```sql
-- 分组
groups (id, name, created_at, updated_at, deleted_at)

-- 订阅源
feeds (id, name, link, group_id, failure, suspended, ...)

-- 文章
items (id, title, guid, link, content, pub_date, unread, bookmark, feed_id, ...)
```

### 5.2 扩展字段

```sql
-- items 表扩展 (AI 分析结果)
ALTER TABLE items ADD COLUMN ai_summary TEXT;           -- AI 摘要
ALTER TABLE items ADD COLUMN ai_category TEXT;          -- 分类: new_release/review/news/promotion
ALTER TABLE items ADD COLUMN ai_sentiment TEXT;         -- 情感: positive/negative/neutral
ALTER TABLE items ADD COLUMN ai_importance INT;         -- 重要性评分: 1-100
ALTER TABLE items ADD COLUMN ai_entities TEXT;          -- 提取的实体 (JSON)
ALTER TABLE items ADD COLUMN ai_processed_at DATETIME;  -- AI 处理时间

-- ai_entities JSON 结构示例:
-- {
--   "brands": ["Dior", "Chanel"],
--   "perfumes": ["Sauvage", "No.5"],
--   "notes": ["茉莉", "檀香", "麝香"],
--   "perfumers": ["François Demachy"],
--   "price": 1200,
--   "launch_date": "2026-03"
-- }
```

### 5.3 新增表

```sql
-- 香水档案库
CREATE TABLE perfumes (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,                    -- 香水名称
    brand TEXT NOT NULL,                   -- 品牌
    perfumer TEXT,                         -- 调香师
    launch_year INTEGER,                   -- 上市年份
    fragrance_family TEXT,                 -- 香调家族
    top_notes TEXT,                        -- 前调 (JSON 数组)
    middle_notes TEXT,                     -- 中调 (JSON 数组)
    base_notes TEXT,                       -- 后调 (JSON 数组)

    -- 外部数据
    fragrantica_id TEXT,                   -- Fragrantica ID
    fragrantica_rating FLOAT,              -- Fragrantica 评分
    fragrantica_reviews INT,               -- Fragrantica 评论数

    -- 统计数据
    mention_count INT DEFAULT 0,           -- 情报提及次数
    sentiment_score FLOAT,                 -- 平均情感得分

    created_at DATETIME,
    updated_at DATETIME
);

-- 价格追踪
CREATE TABLE price_tracks (
    id INTEGER PRIMARY KEY,
    perfume_id INTEGER,                    -- 关联香水
    platform TEXT,                         -- 平台: taobao/jd/amazon
    price FLOAT,                           -- 价格
    original_price FLOAT,                  -- 原价
    url TEXT,                              -- 商品链接
    recorded_at DATETIME,

    FOREIGN KEY (perfume_id) REFERENCES perfumes(id)
);

-- 预警规则
CREATE TABLE alert_rules (
    id INTEGER PRIMARY KEY,
    name TEXT,                             -- 规则名称
    rule_type TEXT,                        -- 类型: brand/keyword/price/sentiment
    condition TEXT,                        -- 条件 (JSON)
    enabled BOOLEAN DEFAULT true,
    created_at DATETIME
);

-- 预警记录
CREATE TABLE alerts (
    id INTEGER PRIMARY KEY,
    rule_id INTEGER,
    item_id INTEGER,
    message TEXT,
    read BOOLEAN DEFAULT false,
    created_at DATETIME,

    FOREIGN KEY (rule_id) REFERENCES alert_rules(id),
    FOREIGN KEY (item_id) REFERENCES items(id)
);
```

---

## 六、AI 分析设计

### 6.1 分析流水线

```
原始文章
    │
    ▼
┌─────────────────────────────────────────────────────┐
│                  n8n AI 处理流水线                   │
├─────────────────────────────────────────────────────┤
│                                                     │
│  ┌─────────┐    ┌─────────┐    ┌─────────┐        │
│  │ 1.去重  │───►│ 2.分类  │───►│ 3.提取  │        │
│  │相似度   │    │新品/评测│    │实体信息 │        │
│  │检测     │    │/新闻... │    │         │        │
│  └─────────┘    └─────────┘    └─────────┘        │
│                                      │             │
│                                      ▼             │
│  ┌─────────┐    ┌─────────┐    ┌─────────┐        │
│  │ 6.聚合  │◄───│ 5.评分  │◄───│ 4.摘要  │        │
│  │相关文章 │    │重要性   │    │+情感    │        │
│  │         │    │1-100    │    │         │        │
│  └─────────┘    └─────────┘    └─────────┘        │
│                                                     │
└─────────────────────────────────────────────────────┘
    │
    ▼
结构化情报数据
```

### 6.2 AI Prompt 设计

**分类 Prompt**：
```
你是香水行业分析师。请对以下文章进行分类。

分类选项：
- new_release: 新品发布、上市信息
- review: 香水评测、测评
- news: 行业新闻、品牌动态
- promotion: 促销、折扣信息
- tutorial: 教程、知识科普
- collection: 收藏、限量版信息

文章标题: {title}
文章内容: {content}

请只返回分类名称，不要其他内容。
```

**实体提取 Prompt**：
```
你是香水行业专家。请从以下文章中提取结构化信息。

文章标题: {title}
文章内容: {content}

请提取以下信息（如果存在），以 JSON 格式返回：
{
  "brands": [],        // 提及的品牌
  "perfumes": [],      // 提及的香水名称
  "notes": [],         // 提及的香调/香料
  "perfumers": [],     // 提及的调香师
  "price": null,       // 价格（数字）
  "launch_date": null, // 上市日期
  "sentiment": ""      // 整体情感: positive/negative/neutral
}

只返回 JSON，不要其他内容。
```

**摘要 Prompt**：
```
你是香水行业分析师。请用 2-3 句话总结以下文章的核心信息。

要求：
1. 突出最重要的信息点
2. 如果是新品，说明品牌、香水名、上市时间
3. 如果是评测，说明结论
4. 使用专业但易懂的语言

文章标题: {title}
文章内容: {content}

摘要：
```

**重要性评分 Prompt**：
```
你是香水行业分析师。请对以下文章的重要性进行评分（1-100）。

评分标准：
- 90-100: 重大新品发布、行业重大事件
- 70-89: 知名品牌动态、重要评测
- 50-69: 一般新闻、普通评测
- 30-49: 促销信息、小众内容
- 1-29: 低价值信息、软文广告

文章标题: {title}
文章内容: {content}
文章分类: {category}

请只返回数字评分，不要其他内容。
```

### 6.3 AI 调用成本估算

| 模型 | 用途 | 单价 | 每篇成本 | 500篇/天 |
|------|------|------|----------|----------|
| GPT-4o-mini | 分类+提取+摘要 | $0.15/1M tokens | ~$0.001 | ~$0.5/天 |
| Claude Haiku | 分类+提取+摘要 | $0.25/1M tokens | ~$0.002 | ~$1/天 |

**结论**：每月 AI 成本约 $15-30，可接受。

---

## 七、信息处理策略

### 7.1 核心问题

```
每天 500 条原始信息
        ↓
用户只有时间看 10-30 条
        ↓
如何让用户在最短时间内获取最大价值？
```

### 7.2 漏斗模型

```
500 条原始信息
        ↓
    【第一层：去噪】
    - 去重（相同新闻多源报道）
    - 过滤广告/软文
    - 过滤低质量内容
        ↓
    200 条有效信息
        ↓
    【第二层：分类】
    - 新品发布（重要）
    - 行业新闻（中等）
    - 测评内容（按需）
    - 促销信息（低优先）
        ↓
    【第三层：优先级排序】
    - AI 重要性评分
    - 关注品牌优先
    - 时效性权重
        ↓
    Top 30 必看 + 其余折叠
```

### 7.3 聚合摘要

```
┌──────────────────────────────────────┐
│  今日香水情报 (2025-12-30)           │
├──────────────────────────────────────┤
│                                      │
│  🔥 重要新品 (3条)                   │
│  • Chanel 发布 2026 春季新香...      │
│  • Dior 限量版圣诞礼盒上市...        │
│  • 小众品牌 Byredo 新品曝光...       │
│                                      │
│  📊 市场动态 (5条)                   │
│  • 木质香调持续走热，同比↑15%        │
│  • 某品牌被曝原料问题                 │
│                                      │
│  💬 口碑热议                         │
│  • Dior Sauvage: 正面82%             │
│  • Chanel No.5: 正面91%              │
│                                      │
│  💰 价格异动 (2条)                   │
│  • YSL 黑鸦片 跌破500                │
│  • Tom Ford 限量版 ↑20%              │
│                                      │
└──────────────────────────────────────┘
```

---

## 八、功能模块规划

### 8.1 情报仪表盘（首页）

```
┌─────────────────────────────────────────────────────┐
│  香水情报中心                          12月30日     │
├─────────────────────────────────────────────────────┤
│                                                     │
│  📊 今日概览                                        │
│  ┌─────────┬─────────┬─────────┬─────────┐         │
│  │ 新信息  │ 新品    │ 价格变动 │ 口碑预警│         │
│  │  523    │   3     │   12    │    2    │         │
│  └─────────┴─────────┴─────────┴─────────┘         │
│                                                     │
│  🔥 今日必看 (AI 精选)                    [展开]    │
│  ├── Dior 发布 2026 春季新香...              9:30  │
│  ├── 木质香调趋势报告：Q4 增长15%...         8:15  │
│  └── 竞品速报：Chanel 调整亚太定价...        7:45  │
│                                                     │
│  📦 新品追踪                              [更多]    │
│  ├── [Dior] Jasmine Dream - 2026春                 │
│  └── [Byredo] 未命名新品 - 曝光中                  │
│                                                     │
│  👀 我的关注                              [管理]    │
│  ├── Dior (12条新消息)                             │
│  ├── Le Labo (3条新消息)                           │
│  └── 木质香调 (8条新消息)                          │
│                                                     │
│  💬 口碑异动                              [更多]    │
│  ├── ⚠️ XX品牌 负面评价突增 (+45%)                 │
│  └── ✅ Sauvage 本周好评率 92%                     │
│                                                     │
└─────────────────────────────────────────────────────┘
```

### 8.2 香水档案库

```
┌────────────────────────────────────────────────────┐
│  🔍 搜索香水/品牌                         [筛选]   │
├────────────────────────────────────────────────────┤
│                                                    │
│  Dior Sauvage                                      │
│  ─────────────────────────────────────────────     │
│  品牌: Dior          调香师: François Demachy     │
│  上市: 2015          香调: 馥奇香调               │
│                                                    │
│  香调金字塔                                        │
│  ┌────────────────────────────────────────┐       │
│  │ 前调: 佛手柑、胡椒                      │       │
│  │ 中调: 薰衣草、天竺葵、四川花椒          │       │
│  │ 后调: 雪松、龙涎香、香根草              │       │
│  └────────────────────────────────────────┘       │
│                                                    │
│  📊 市场表现                                       │
│  ├─ Fragrantica: ⭐ 4.2/5 (12万评论)              │
│  ├─ 小红书提及: 8.5万篇                           │
│  ├─ 淘宝月销: 5000+                               │
│  └─ 价格趋势: ↑5% (近30天)                        │
│                                                    │
│  📈 价格走势                                       │
│  [价格曲线图 - 近90天]                            │
│                                                    │
│  📰 相关情报 (23条)                     [查看全部] │
│  • 2025圣诞限量版发售...               12-28      │
│  • KOL @香水时代 深度测评...           12-25      │
│                                                    │
└────────────────────────────────────────────────────┘
```

### 8.3 趋势分析

```
┌────────────────────────────────────────────────────┐
│  📈 趋势分析                                       │
├────────────────────────────────────────────────────┤
│                                                    │
│  🔥 热门香调趋势 (2025 Q4)                         │
│  ┌──────────────┬────────┬────────┐               │
│  │ 香调         │ 热度   │ 变化   │               │
│  ├──────────────┼────────┼────────┤               │
│  │ 木质香       │ ████░░ │ ↑ 15%  │               │
│  │ 茉莉花香     │ ███░░░ │ ↑ 8%   │               │
│  │ 皮革香       │ ███░░░ │ ↓ 3%   │               │
│  │ 海洋香       │ ██░░░░ │ ↓ 12%  │               │
│  └──────────────┴────────┴────────┘               │
│                                                    │
│  🏆 品牌声量排行                                   │
│  1. Dior        ████████████  2.3万               │
│  2. Chanel      ██████████    1.8万               │
│  3. YSL         ████████      1.2万               │
│  4. Tom Ford    ██████        0.9万               │
│  5. Le Labo     ████          0.6万               │
│                                                    │
│  📊 情感分析                                       │
│  [品牌口碑对比图]                                  │
│                                                    │
└────────────────────────────────────────────────────┘
```

### 8.4 竞品监控

```
┌────────────────────────────────────────────────────┐
│  🎯 竞品监控                            [设置]     │
├────────────────────────────────────────────────────┤
│                                                    │
│  监控组: 高端男香市场                              │
│  品牌: Dior / Chanel / YSL / Tom Ford             │
│                                                    │
│  📰 本周动态                                       │
│  ├── [Dior] 新品发布会定档1月15日        12-29    │
│  ├── [YSL] Y系列降价促销                 12-28    │
│  └── [Chanel] 蔚蓝限定版曝光             12-27    │
│                                                    │
│  💰 价格对比                                       │
│  ┌──────────┬────────┬────────┬────────┐          │
│  │ 产品     │ 淘宝   │ 京东   │ 变化   │          │
│  ├──────────┼────────┼────────┼────────┤          │
│  │ Sauvage  │ ¥680   │ ¥699   │ -     │          │
│  │ 蔚蓝     │ ¥720   │ ¥739   │ ↓5%   │          │
│  │ Y        │ ¥520   │ ¥549   │ ↓15%  │          │
│  └──────────┴────────┴────────┴────────┘          │
│                                                    │
│  💬 口碑对比 (本周)                                │
│  Dior:    ⭐⭐⭐⭐⭐ 92% 正面                       │
│  Chanel:  ⭐⭐⭐⭐   85% 正面                       │
│  YSL:     ⭐⭐⭐⭐   81% 正面                       │
│                                                    │
└────────────────────────────────────────────────────┘
```

### 8.5 智能预警

```
┌────────────────────────────────────────────────────┐
│  🔔 预警中心                            [规则设置] │
├────────────────────────────────────────────────────┤
│                                                    │
│  ⚠️ 未读预警 (3)                                   │
│                                                    │
│  ├── 🔴 口碑预警                         10分钟前  │
│  │   XX品牌 负面评价突增 45%                       │
│  │   可能原因: 疑似产品质量问题                    │
│  │   [查看详情] [标记已读]                         │
│  │                                                 │
│  ├── 🟡 价格预警                         2小时前   │
│  │   您关注的 Tom Ford 限量版 价格上涨 20%         │
│  │   当前价格: ¥2400                               │
│  │   [查看详情] [标记已读]                         │
│  │                                                 │
│  └── 🟢 新品预警                         5小时前   │
│      您关注的 Dior 发布新品信息                    │
│      [查看详情] [标记已读]                         │
│                                                    │
│  📋 预警规则                                       │
│  ├── ✅ 关注品牌新品发布                           │
│  ├── ✅ 价格变动超过 10%                           │
│  ├── ✅ 负面评价突增                               │
│  └── ✅ 行业重大新闻                               │
│                                                    │
└────────────────────────────────────────────────────┘
```

---

## 九、API 接口设计

### 9.1 Fusion 新增 API

```yaml
# 获取未处理文章 (供 n8n 调用)
GET /api/items?ai_processed=false&limit=50

# 更新 AI 分析结果 (供 n8n 回写)
PATCH /api/items/:id/ai
Body: {
  "summary": "AI生成的摘要",
  "category": "new_release",
  "sentiment": "positive",
  "importance": 85,
  "entities": {
    "brands": ["Dior"],
    "perfumes": ["Jasmine Dream"],
    "notes": ["茉莉", "檀香"]
  }
}

# 批量更新 AI 结果
PATCH /api/items/batch/ai
Body: {
  "items": [
    { "id": 1, "summary": "...", ... },
    { "id": 2, "summary": "...", ... }
  ]
}

# 香水档案
GET    /api/perfumes
GET    /api/perfumes/:id
POST   /api/perfumes
PATCH  /api/perfumes/:id

# 价格追踪
GET    /api/perfumes/:id/prices
POST   /api/perfumes/:id/prices

# 预警
GET    /api/alerts
PATCH  /api/alerts/:id/read
GET    /api/alert-rules
POST   /api/alert-rules
PATCH  /api/alert-rules/:id
DELETE /api/alert-rules/:id

# 仪表盘数据
GET /api/dashboard/summary     # 今日概览
GET /api/dashboard/top-items   # 今日必看
GET /api/dashboard/trends      # 趋势数据
```

---

## 十、技术实现路径

### Phase 1: 基础架构 (第1-2周)

- [ ] 部署 RSSHub 到云服务器
- [ ] 部署 Fusion 到云服务器
- [ ] 部署 n8n 到云服务器
- [ ] 配置香水行业 RSS 源
- [ ] 验证数据采集流程

### Phase 2: 数据模型扩展 (第3周)

- [ ] Fusion 数据库 Schema 扩展
- [ ] 新增 AI 相关字段
- [ ] 新增香水档案表
- [ ] 新增 API 接口

### Phase 3: AI 分析流水线 (第4-5周)

- [ ] n8n 工作流搭建
- [ ] AI Prompt 调优
- [ ] 去重逻辑实现
- [ ] 分类、摘要、实体提取
- [ ] 重要性评分

### Phase 4: 前端改造 (第6-8周)

- [ ] 情报仪表盘页面
- [ ] 香水档案库页面
- [ ] 趋势分析页面
- [ ] 竞品监控页面
- [ ] 预警中心页面

### Phase 5: 高级功能 (第9-12周)

- [ ] 每日情报摘要
- [ ] 智能预警系统
- [ ] 价格监控爬虫
- [ ] 报告自动生成
- [ ] 多用户支持

---

## 十一、部署架构

### 11.1 服务器配置

**推荐配置**（10人小团队）：
| 项目 | 配置 |
|------|------|
| CPU | 2 核 |
| 内存 | 4 GB |
| 硬盘 | 40 GB SSD |
| 带宽 | 3-5 Mbps |
| 预算 | ~100元/月 |

### 11.2 Docker Compose

```yaml
version: '3'

services:
  rsshub:
    image: diygod/rsshub
    restart: always
    ports:
      - '1200:1200'
    environment:
      CACHE_TYPE: redis
      REDIS_URL: 'redis://redis:6379/'
      TWITTER_AUTH_TOKEN: '${TWITTER_AUTH_TOKEN}'
      BILIBILI_COOKIE_xxx: '${BILIBILI_COOKIE}'
    depends_on:
      - redis

  fusion:
    image: ghcr.io/0x2e/fusion
    restart: always
    ports:
      - '8080:8080'
    environment:
      PASSWORD: '${FUSION_PASSWORD}'
      DB: '/data/fusion.db'
    volumes:
      - ./fusion-data:/data

  n8n:
    image: n8nio/n8n
    restart: always
    ports:
      - '5678:5678'
    environment:
      N8N_BASIC_AUTH_ACTIVE: 'true'
      N8N_BASIC_AUTH_USER: '${N8N_USER}'
      N8N_BASIC_AUTH_PASSWORD: '${N8N_PASSWORD}'
    volumes:
      - ./n8n-data:/home/node/.n8n

  redis:
    image: redis:alpine
    restart: always
    volumes:
      - redis-data:/data

volumes:
  redis-data:
```

---

## 十二、商业模式

### 12.1 定价策略

| 版本 | 价格 | 功能 |
|------|------|------|
| **免费版** | ¥0 | 基础阅读、10个订阅源、无AI |
| **专业版** | ¥99/月 | 无限订阅、AI摘要、趋势分析、预警 |
| **企业版** | ¥999/月 | API接口、自定义报告、多账号、专属支持 |

### 12.2 成本估算

| 项目 | 月成本 |
|------|--------|
| 云服务器 | ~¥100 |
| AI API | ~¥100-200 |
| 域名/SSL | ~¥10 |
| **合计** | ~¥210-310/月 |

### 12.3 盈亏平衡

- 成本: ~¥300/月
- 专业版: ¥99/月
- **盈亏平衡点: 3-4 个付费用户**

---

## 十三、风险与挑战

| 风险 | 影响 | 应对策略 |
|------|------|----------|
| RSS 源不稳定 | 数据缺失 | 多源备份、监控告警 |
| 网站反爬 | 无法采集 | 代理IP、降低频率 |
| AI 成本增长 | 超出预算 | 本地模型、缓存结果 |
| Cookie 过期 | 部分源失效 | 定期检查、自动告警 |
| 数据准确性 | 情报质量 | 人工抽检、用户反馈 |

---

## 十四、后续扩展

### 14.1 功能扩展
- 移动端 App (PWA 已支持)
- 微信小程序
- 邮件订阅/推送
- API 开放平台

### 14.2 行业扩展
- 护肤品情报系统
- 化妆品情报系统
- 奢侈品情报系统
- 通用行业情报模板

### 14.3 技术扩展
- 本地 AI 模型 (Ollama)
- 知识图谱
- 自动化报告
- 预测模型

---

## 附录

### A. 参考资源

- RSSHub 文档: https://docs.rsshub.app
- Fusion 仓库: https://github.com/0x2E/fusion
- n8n 文档: https://docs.n8n.io

### B. 项目文件

- 架构分析报告: `/Users/marvin/fusion/ARCHITECTURE_REPORT.md`
- 产品规划文档: `/Users/marvin/fusion/PRODUCT_PLAN.md`

### C. 环境配置

RSSHub 配置示例:
```bash
# /RSSHub/.env
TWITTER_AUTH_TOKEN=xxx
BILIBILI_COOKIE_xxx=xxx
```

---

*文档版本: 1.0*
*创建日期: 2025-12-30*
*最后更新: 2025-12-30*
