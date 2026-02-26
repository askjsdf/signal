# N8N 香水行业情报系统 - 完整工作流设计 V2

## 概述

基于 demo 版本升级，构建完整的 AI 情报处理流水线，实现从原始 RSS 到高质量情报简报的自动化生产。

## 整体架构

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           N8N 香水情报工作流 V2                                       │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                      │
│  ┌──────────┐   ┌──────────┐   ┌─────────────────────────────────┐   ┌──────────┐  │
│  │ Schedule │──▶│ 信息清洗  │──▶│       Deep Research Loop        │──▶│ 图片补充 │  │
│  │ (每日)   │   │  Agent   │   │                                 │   │  Agent   │  │
│  └──────────┘   └──────────┘   │  ┌─────┐  ┌─────┐  ┌─────┐     │   └──────────┘  │
│                      │         │  │Plan │─▶│Search│─▶│Scrape│     │        │       │
│                      ▼         │  └─────┘  └─────┘  └─────┘     │        ▼       │
│               ┌──────────┐     │      │        │        │        │   ┌──────────┐  │
│               │情报列表   │     │      ▼        ▼        ▼        │   │ 终稿撰写 │  │
│               │(标题/链接)│     │  ┌──────────────────────────┐  │   │  Agent   │  │
│               └──────────┘     │  │    Sub-Summary (压缩)    │  │   └──────────┘  │
│                                │  └──────────────────────────┘  │        │       │
│                                └─────────────────────────────────┘        ▼       │
│                                                                      ┌──────────┐  │
│                                                                      │  Fusion  │  │
│                                                                      │ 今日简报  │  │
│                                                                      └──────────┘  │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

## 核心设计理念

参考 Deep Research 工作流架构，核心逻辑链路：

```
RSS情报列表 → AI拆解研究维度 → (循环) → 搜索引擎检索 → 筛选优质链接
           → 网页内容抓取 → 单篇总结压缩 → (循环结束) → 整合所有总结 → 生成深度报告
```

**关键技巧**：
1. **Token 控制**：单篇总结限制 500 字，避免溢出
2. **错误容错**：抓取失败时 Continue，不阻断流程
3. **异步通知**：流程完成后推送到飞书/钉钉

---

## 阶段 1: 信息清洗 Agent

### 目标
过滤掉与香水行业无关的新闻，输出精炼的今日情报列表。

### 工作流节点

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   Schedule   │────▶│ HTTP Request │────▶│  AI Filter   │────▶│    Code      │
│  (每日9:00)  │     │ (获取items)  │     │  (清洗过滤)  │     │  (解析结果)  │
└──────────────┘     └──────────────┘     └──────────────┘     └──────────────┘
```

### 1.1 Schedule Trigger
- **触发时间**: 每日 09:00 (可配置)
- **时区**: Asia/Shanghai

### 1.2 HTTP Request - 获取原始列表
```
GET http://host.docker.internal:8085/api/v1/items?page=1&pageSize=200&unread=true
Authorization: Bearer {{$env.FUSION_API_TOKEN}}
```

### 1.3 AI Filter Agent - 信息清洗

**模型**: Claude 3.5 Haiku (成本低，速度快)

**Prompt**:
```
你是香水行业情报分析专家。请分析以下RSS订阅条目，严格筛选出与香水行业相关的有价值信息。

## 筛选标准 (必须符合)

### 保留:
- 香水/香氛新品发布、限定版、复刻版
- 香水品牌动态 (收购、合作、人事变动)
- 调香师访谈、品牌创始人动态
- 香水原料、供应链新闻 (如天然香料、合成香料)
- 香水行业报告、市场趋势分析
- 香水奖项、评选结果
- 香水展会、行业活动

### 排除:
- 普通产品使用评测/开箱
- 个人博客分享、生活方式文章
- 赠品活动、促销信息
- 与香水完全无关的美妆、护肤内容
- 重复/雷同的新闻

## 输入数据
{{ JSON.stringify($json.items.map(item => ({
  id: item.id,
  title: item.title,
  feed: item.feed.name,
  pub_date: item.pub_date
}))) }}

## 输出格式 (JSON)
{
  "date": "2026-01-04",
  "total_input": 200,
  "total_output": 15,
  "intel_list": [
    {
      "id": 123,
      "title": "原标题",
      "brand_keywords": ["Chanel", "Dior"],  // 提取的品牌关键词
      "category": "new_release|brand_news|industry_report|interview|raw_material|event",
      "importance": "high|medium|low",
      "summary": "一句话概述"
    }
  ],
  "filter_reason": "筛选逻辑说明"
}
```

### 1.4 Code - 解析并存储列表

```javascript
const text = $input.first().json.text;

// 提取 JSON
let jsonStr = text;
if (text.includes('```json')) {
  jsonStr = text.match(/```json\s*([\s\S]*?)\s*```/)?.[1] || text;
} else if (text.includes('```')) {
  jsonStr = text.match(/```\s*([\s\S]*?)\s*```/)?.[1] || text;
}

const result = JSON.parse(jsonStr.trim());

// 按重要性排序
const sorted = result.intel_list.sort((a, b) => {
  const order = { high: 0, medium: 1, low: 2 };
  return order[a.importance] - order[b.importance];
});

return [{
  json: {
    date: result.date,
    total_input: result.total_input,
    total_output: result.total_output,
    intel_list: sorted,
    ids: sorted.map(i => i.id).join(',')
  }
}];
```

---

## 阶段 1.5: AI 优先级排序 (成本控制)

### 目标
在进入深度研究前，对筛选后的新闻进行重要性排序，只让 Top 10 进入深度调研，控制 API 调用成本。

### 工作流节点

```
┌──────────────────┐     ┌──────────────────┐     ┌──────────────────┐
│   汇总筛选结果    │────▶│   AI优先级排序    │────▶│    提取Top10     │
│  (18条候选新闻)   │     │  (重要性打分)     │     │   (进入深研)     │
└──────────────────┘     └──────────────────┘     └──────────────────┘
```

### 1.5.1 AI优先级排序 - Basic LLM Chain

**Node 类型**: Basic LLM Chain
**模型**: Claude 3.5 Haiku (via OpenRouter)

**Prompt**:
```
你是香水行业情报分析专家。请对以下筛选后的新闻进行重要性排序，选出最具价值的 10 条进行深度调研。

## 排序标准 (按优先级)

1. **重磅头条** (10分): 大品牌收购、重大人事变动、行业政策变化
2. **新品首发** (9分): 全球首发新品、限定版、联名款
3. **调香师动态** (8分): 知名调香师新作、访谈、职业变动
4. **市场数据** (7分): 行业报告、销售数据、市场分析
5. **品牌战略** (6分): 品牌扩张、渠道变化、市场布局
6. **原料供应链** (5分): 天然香料、可持续发展、原料创新
7. **展会活动** (4分): 行业展会、颁奖典礼
8. **常规新闻** (3分): 普通产品线更新、促销活动

## 输入新闻列表
{{ JSON.stringify($json.selected, null, 2) }}

## 输出格式 (JSON)
请严格按以下格式输出，只输出 JSON，不要其他内容：
{
  "ranked": [
    {
      "id": 123,
      "title": "新闻标题",
      "score": 10,
      "reason": "一句话说明为什么重要"
    }
  ],
  "top10_ids": [123, 456, 789, ...]
}

注意：
- ranked 数组按 score 从高到低排序
- top10_ids 只包含前 10 条的 ID
- 如果不足 10 条，则全部包含
```

### 1.5.2 提取Top10 - Code 节点

**Node 类型**: Code

```javascript
const text = $input.first().json.text;

// 提取 JSON
let jsonStr = text;
if (text.includes('```json')) {
  jsonStr = text.match(/```json\s*([\s\S]*?)\s*```/)?.[1] || text;
} else if (text.includes('```')) {
  jsonStr = text.match(/```\s*([\s\S]*?)\s*```/)?.[1] || text;
}

const result = JSON.parse(jsonStr.trim());

// 获取 Top 10 ID
const top10Ids = result.top10_ids || result.ranked.slice(0, 10).map(item => item.id);

return [{
  json: {
    date: new Date().toISOString().split('T')[0],
    total_candidates: result.ranked.length,
    top10_count: top10Ids.length,
    ranked: result.ranked,
    top10: result.ranked.filter(item => top10Ids.includes(item.id)),
    top10_ids: top10Ids.join(',')
  }
}];
```

### 成本影响

| 阶段 | 未排序 | 排序后 | 节省 |
|------|--------|--------|------|
| Deep Research 调用 | 18条 | 10条 | 44% |
| Tavily Search | 18次 | 10次 | 44% |
| Jina Reader | 18次 | 10次 | 44% |
| AI 总结 | 18次 | 10次 | 44% |

**新增成本**: 1次 Haiku 调用 (~$0.005)
**预计节省**: ~$0.15/天 (约 45%)

---

## 阶段 2: Deep Research Agent (简化版)

### 设计变更说明

根据成本和复杂度考量，我们采用简化版 Deep Research 流程：
- **移除**: 3维度拆解、多轮搜索
- **保留**: Jina 抓取原文、Tavily 背景搜索、AI 总结
- **优化**: 每条新闻只进行 1 次搜索 + 1 次抓取

### 简化版流程图

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                        Deep Research Loop (简化版)                                    │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                      │
│  输入: Top 10 新闻 (来自 AI优先级排序)                                                │
│                                                                                      │
│  ┌────────────┐                                                                     │
│  │ HTTP Req   │  GET /api/v1/items/batch?ids=1,2,3...                              │
│  │ 批量获取详情│  获取完整的 title, content, link, feed 信息                         │
│  └─────┬──────┘                                                                     │
│        │                                                                             │
│        ▼                                                                             │
│  ┌────────────┐                                                                     │
│  │ 提取items  │  将 items 数组拆分为独立对象                                         │
│  │ (Code)     │  return items.map(item => ({ json: item }));                        │
│  └─────┬──────┘                                                                     │
│        │                                                                             │
│        ▼                                                                             │
│  ┌────────────────────────────────────────────────────────────────────────────┐    │
│  │                     Loop Over Items (每条新闻)                               │    │
│  ├────────────────────────────────────────────────────────────────────────────┤    │
│  │                                                                              │    │
│  │  ┌──────────────────────────────────────────────────────────────────────┐  │    │
│  │  │ 步骤 1: Jina Reader 抓取原文全文                                      │  │    │
│  │  │                                                                        │  │    │
│  │  │  HTTP Request:                                                         │  │    │
│  │  │  GET https://r.jina.ai/{{ $json.link }}                               │  │    │
│  │  │                                                                        │  │    │
│  │  │  返回: 原始网页的 Markdown 格式全文                                    │  │    │
│  │  │  (通常 2000-10000 字)                                                  │  │    │
│  │  └──────────────────────────────────────────────────────────────────────┘  │    │
│  │                              │                                              │    │
│  │                              ▼                                              │    │
│  │  ┌──────────────────────────────────────────────────────────────────────┐  │    │
│  │  │ 步骤 2: Tavily Search 背景搜索                                        │  │    │
│  │  │                                                                        │  │    │
│  │  │  POST https://api.tavily.com/search                                   │  │    │
│  │  │  {                                                                     │  │    │
│  │  │    "api_key": "{{$env.TAVILY_API_KEY}}",                              │  │    │
│  │  │    "query": "{{ $json.title }} 香水 品牌 背景",                        │  │    │
│  │  │    "search_depth": "basic",                                           │  │    │
│  │  │    "max_results": 3                                                   │  │    │
│  │  │  }                                                                     │  │    │
│  │  │                                                                        │  │    │
│  │  │  返回: 3 条相关搜索结果 (标题 + 摘要 + URL)                            │  │    │
│  │  └──────────────────────────────────────────────────────────────────────┘  │    │
│  │                              │                                              │    │
│  │                              ▼                                              │    │
│  │  ┌──────────────────────────────────────────────────────────────────────┐  │    │
│  │  │ 步骤 3: AI 深度分析与总结                                             │  │    │
│  │  │                                                                        │  │    │
│  │  │  模型: Claude Haiku (成本低，速度快)                                   │  │    │
│  │  │                                                                        │  │    │
│  │  │  输入:                                                                 │  │    │
│  │  │  - 原始标题和元信息                                                   │  │    │
│  │  │  - Jina 抓取的全文 (截取前 6000 字)                                   │  │    │
│  │  │  - Tavily 搜索结果 (背景补充)                                         │  │    │
│  │  │                                                                        │  │    │
│  │  │  输出:                                                                 │  │    │
│  │  │  - 核心摘要 (200字)                                                   │  │    │
│  │  │  - 关键信息点 (3-5条)                                                 │  │    │
│  │  │  - 行业影响分析 (100字)                                               │  │    │
│  │  │  - 相关背景 (来自搜索补充)                                            │  │    │
│  │  └──────────────────────────────────────────────────────────────────────┘  │    │
│  │                              │                                              │    │
│  │                              ▼                                              │    │
│  │                       [输出单条研究结果]                                    │    │
│  │                                                                              │    │
│  └──────────────────────────────────────────────────────────────────────────────┘    │
│                              │                                                       │
│                              │ (循环结束后)                                          │
│                              ▼                                                       │
│  ┌────────────┐                                                                     │
│  │ 汇总研究   │  收集 10 条新闻的深度分析结果                                       │
│  │ 结果       │  准备传递给 Final Writer                                            │
│  └────────────┘                                                                     │
│                                                                                      │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 阶段 2 (原版): Deep Research Agent (核心)

### 目标
对筛选后的情报进行深度研究，通过联网搜索补充背景信息，生成高质量情报内容。

### 工作流节点详图

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                         Deep Research Loop (每条情报)                            │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ┌────────────┐    ┌────────────┐    ┌────────────┐                            │
│  │ 从阶段1    │───▶│  HTTP Req  │───▶│ Loop Over  │                            │
│  │ intel_list │    │ 批量获取详情│    │   Items    │                            │
│  └────────────┘    └────────────┘    └────────────┘                            │
│                                             │                                    │
│                    ┌────────────────────────┼────────────────────────┐          │
│                    │              每条情报的处理流程                  │          │
│                    │                        ▼                        │          │
│                    │                 ┌────────────┐                  │          │
│                    │                 │  Planner   │                  │          │
│                    │                 │ 拆解研究维度│                  │          │
│                    │                 └────────────┘                  │          │
│                    │                        │                        │          │
│                    │         ┌──────────────┼──────────────┐        │          │
│                    │         ▼              ▼              ▼        │          │
│                    │   ┌──────────┐  ┌──────────┐  ┌──────────┐    │          │
│                    │   │ 维度1    │  │ 维度2    │  │ 维度3    │    │          │
│                    │   │ Search   │  │ Search   │  │ Search   │    │          │
│                    │   └──────────┘  └──────────┘  └──────────┘    │          │
│                    │         │              │              │        │          │
│                    │         ▼              ▼              ▼        │          │
│                    │   ┌──────────┐  ┌──────────┐  ┌──────────┐    │          │
│                    │   │ Scrape   │  │ Scrape   │  │ Scrape   │    │          │
│                    │   │ + 总结   │  │ + 总结   │  │ + 总结   │    │          │
│                    │   └──────────┘  └──────────┘  └──────────┘    │          │
│                    │         │              │              │        │          │
│                    │         └──────────────┼──────────────┘        │          │
│                    │                        ▼                        │          │
│                    │                 ┌────────────┐                  │          │
│                    │                 │  Merge &   │                  │          │
│                    │                 │ 单条总结   │                  │          │
│                    │                 └────────────┘                  │          │
│                    └─────────────────────────────────────────────────┘          │
│                                             │                                    │
│                                             ▼                                    │
│                                      ┌────────────┐                             │
│                                      │ Aggregate  │                             │
│                                      │  汇总所有   │                             │
│                                      └────────────┘                             │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### 2.1 HTTP Request - 批量获取详情
```
GET http://host.docker.internal:8085/api/v1/items/batch?ids={{ $json.ids }}
Authorization: Bearer {{$env.FUSION_API_TOKEN}}
```

### 2.2 Loop Over Items - 外层循环
- 遍历每条筛选后的情报
- 每条情报进入深度研究流程

### 2.3 AI Planner - 任务拆解

**Node 类型**: AI Agent (GPT-4o / Claude Haiku)

**Prompt**:
```
你是香水行业研究专家。请将以下情报拆解为 3 个不同的搜索维度，以帮助进行深度研究。

原始情报：
- 标题: {{ $json.title }}
- 来源: {{ $json.feed.name }}
- 内容摘要: {{ $json.content.substring(0, 500) }}
- 品牌关键词: {{ $json.brand_keywords }}

请返回 JSON 数组格式，例如：
["品牌历史背景", "产品线对比分析", "市场影响预测"]

只返回数组，不要其他内容。
```

### 2.4 Loop Over Dimensions - 内层循环
- 遍历 3 个研究维度
- 每个维度独立搜索和抓取

### 2.5 Tavily Search - AI 搜索

**Node 类型**: HTTP Request (调用 Tavily API)

```
POST https://api.tavily.com/search
Content-Type: application/json

{
  "api_key": "{{$env.TAVILY_API_KEY}}",
  "query": "{{ $json.dimension }} {{ $json.brand_keywords[0] }} 香水",
  "search_depth": "advanced",
  "include_raw_content": false,
  "max_results": 5
}
```

**输出**: 返回 5 个搜索结果的标题、摘要、URL

### 2.6 AI Link Filter - 链接筛选

**Prompt**:
```
根据以下搜索结果，选出与香水行业研究最相关的 3 个 URL。
优先选择：官方新闻、行业媒体、专业数据库 (Fragrantica, Basenotes)
排除：电商页面、个人博客、论坛帖子

搜索结果：
{{ JSON.stringify($json.results) }}

只返回 URL 列表，用 JSON 数组格式：["url1", "url2", "url3"]
```

### 2.7 Jina Reader - 网页抓取 (免费方案)

**Node 类型**: HTTP Request

```
GET https://r.jina.ai/{{ $json.url }}
```

**备选 Firecrawl**:
```
POST https://api.firecrawl.dev/v0/scrape
Authorization: Bearer {{$env.FIRECRAWL_API_KEY}}

{
  "url": "{{ $json.url }}",
  "formats": ["markdown"]
}
```

**错误处理**:
- Error Handling: `Continue (Using Error Output)`
- 抓取失败时跳过，不阻断流程

### 2.8 AI Sub-Summarizer - 单篇压缩

**关键**: 限制输出在 500 字以内，避免 Token 溢出

**Prompt**:
```
请提取以下网页内容中关于"{{ $json.dimension }}"的核心事实、数据和观点。

网页内容：
{{ $json.content.substring(0, 8000) }}

要求：
- 使用 Markdown 列表格式
- 只保留与香水行业相关的信息
- 输出控制在 500 字以内
- 标注信息来源 URL

输出格式：
### {{ $json.dimension }}
- 要点1
- 要点2
- 数据/引用
来源: {{ $json.url }}
```

### 2.9 Merge - 汇总单条情报的研究结果

```javascript
// 合并 3 个维度的研究总结
const summaries = $input.all().map(item => item.json.summary);

return [{
  json: {
    original_id: $node["Loop Over Items"].json.id,
    original_title: $node["Loop Over Items"].json.title,
    original_link: $node["Loop Over Items"].json.link,
    brand_keywords: $node["Loop Over Items"].json.brand_keywords,
    research_summaries: summaries.join('\n\n'),
    researched_at: new Date().toISOString()
  }
}];
```

### 2.10 Aggregate - 汇总所有情报

```javascript
const items = $input.all();

return [{
  json: {
    date: new Date().toISOString().split('T')[0],
    intel_count: items.length,
    all_research: items.map(item => item.json)
  }
}];
```

---

## 阶段 3: 图片补充 Agent

### 目标
为情报简报配图，提升可读性。

### 工作流节点

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│  从阶段2     │────▶│  AI Image    │────▶│ Image Search │────▶│  组装简报    │
│  (enriched)  │     │  Selector    │     │  or Generate │     │              │
└──────────────┘     └──────────────┘     └──────────────┘     └──────────────┘
```

### 3.1 Image Strategy Agent

**Prompt**:
```
为以下香水情报选择合适的配图策略：

情报标题: {{ $json.headline }}
情报类型: {{ $json.category }}
品牌: {{ $json.key_entities.brands }}

请决定配图方案：
1. "search" - 搜索品牌/产品官方图片
2. "generate" - AI生成概念图
3. "stock" - 使用库存素材
4. "none" - 不需要配图

输出:
{
  "strategy": "search|generate|stock|none",
  "search_query": "搜索关键词 (如strategy=search)",
  "generate_prompt": "生成提示词 (如strategy=generate)",
  "stock_category": "分类 (如strategy=stock)"
}
```

### 3.2 Image Search/Generate

**方案 A: 图片搜索**
- Google Images API
- Unsplash API
- 品牌官网爬取

**方案 B: AI 生成**
- DALL-E 3
- Midjourney API
- Stable Diffusion

### 3.3 组装最终简报

```javascript
const intel = $input.first().json.enriched_intel;
const images = $input.item(1)?.json.images || [];

// 组装 Markdown 简报
let markdown = `# 香水行业每日情报\n\n`;
markdown += `**日期**: ${new Date().toLocaleDateString('zh-CN')}\n\n`;
markdown += `**情报数量**: ${intel.length} 条\n\n`;
markdown += `---\n\n`;

intel.forEach((item, index) => {
  markdown += `## ${index + 1}. ${item.enriched_content.headline}\n\n`;

  if (images[index]) {
    markdown += `![配图](${images[index]})\n\n`;
  }

  markdown += `**摘要**: ${item.enriched_content.summary}\n\n`;
  markdown += `**背景**: ${item.enriched_content.background}\n\n`;
  markdown += `**分析**: ${item.enriched_content.analysis}\n\n`;
  markdown += `**来源**: [原文链接](${item.source_url})\n\n`;
  markdown += `---\n\n`;
});

return [{
  json: {
    title: `香水行业每日情报 - ${new Date().toLocaleDateString('zh-CN')}`,
    content: markdown,
    item_count: intel.length,
    date: new Date().toISOString()
  }
}];
```

---

## 阶段 4: 存储到 Fusion

### 工作流节点

```
┌──────────────┐     ┌──────────────┐
│  最终简报    │────▶│ HTTP Request │
│              │     │ POST /reports│
└──────────────┘     └──────────────┘
```

### 4.1 HTTP Request - 创建简报

```
POST http://host.docker.internal:8085/api/v1/reports
Authorization: Bearer {{$env.FUSION_API_TOKEN}}
Content-Type: application/json

{
  "title": "{{ $json.title }}",
  "content": "{{ $json.content }}",
  "item_count": {{ $json.item_count }},
  "date": "{{ $json.date }}"
}
```

---

## Fusion 后端需要新增的功能

### 新增数据模型

```go
// model/report.go
type Report struct {
    ID        uint      `gorm:"primarykey"`
    CreatedAt time.Time
    UpdatedAt time.Time

    Title     string    `gorm:"title;not null"`
    Content   string    `gorm:"content;type:text"`   // Markdown
    Date      time.Time `gorm:"date;index"`
    ItemCount int       `gorm:"item_count"`

    // 元数据
    TotalInput  int    `gorm:"total_input"`   // 原始条目数
    TotalOutput int    `gorm:"total_output"`  // 筛选后条目数
    ProcessTime int    `gorm:"process_time"`  // 处理耗时(秒)
}
```

### 新增 API

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/v1/reports` | POST | 创建简报 (N8N 调用) |
| `/api/reports` | GET | 获取简报列表 |
| `/api/reports/latest` | GET | 获取最新简报 |
| `/api/reports/:id` | GET | 获取简报详情 |

---

## 完整工作流 JSON 导出

工作流创建完成后，将导出为 JSON 文件保存在：
`/Volumes/SD2/香水行业情报系统/n8n/workflows/perfume-intel-v2.json`

---

## 环境变量配置

### N8N 环境变量
```env
FUSION_API_TOKEN=utoo-n8n-secret-token-2026
OPENROUTER_API_KEY=your-openrouter-key
SERPAPI_KEY=your-serpapi-key  # 可选，用于联网搜索
TAVILY_API_KEY=your-tavily-key  # 可选，用于联网搜索
```

### Fusion .env
```env
API_TOKEN=utoo-n8n-secret-token-2026
```

---

## 阶段 3.5: Final Writer - 终稿撰写

### 目标
整合所有研究素材，生成结构严谨的深度报告。

### Node 配置

**Node 类型**: AI Agent (推荐 Claude 3.5 Sonnet，文笔更好)

**System Prompt**:
```
你是一位资深香水行业分析师，擅长撰写专业的行业情报报告。
你的报告以数据驱动、洞察深刻、语言专业著称。
```

**Task Prompt**:
```
请根据以下多份研究素材，撰写一份结构严谨、深度专业的香水行业每日情报报告。

## 研究素材

{{ JSON.stringify($json.all_research, null, 2) }}

## 报告要求

1. **结构要求**:
   - 开篇摘要 (3-5 句话概括今日要点)
   - 重磅情报 (最重要的 1-2 条，详细分析)
   - 新品动态 (新品发布信息汇总)
   - 品牌动向 (收购、人事、战略)
   - 行业洞察 (趋势分析、市场观点)
   - 值得关注 (其他有价值信息)

2. **内容要求**:
   - 每条情报包含原文链接
   - 必须包含具体的数据点（如有）
   - 语言专业，避免口语化
   - 篇幅 1500-2000 字

3. **格式要求**:
   - 使用 Markdown 格式
   - 适当使用 emoji 增强可读性
   - 重要信息用 **粗体** 标注

## 输出

直接输出 Markdown 格式的报告，不要包含任何解释。
```

---

## 推荐 API 组合

| 服务 | 用途 | 免费额度 | 备注 |
|------|------|---------|------|
| **Tavily** | AI 搜索 | 1000次/月 | 比 Google Search API 更懂 AI |
| **Jina Reader** | 网页抓取 | 免费无限 | r.jina.ai/{url} 直接使用 |
| **Firecrawl** | 网页抓取(备选) | 500次/月 | 更稳定，支持 JS 渲染 |
| **DeepSeek-V3** | 推理引擎 | 便宜 | 国产模型，性价比高 |
| **Claude Haiku** | 快速任务 | 按量付费 | 筛选、分类等轻量任务 |
| **Claude Sonnet** | 深度分析 | 按量付费 | 研究、撰写等复杂任务 |

---

## 成本估算

| 阶段 | 模型 | 预估 Token/天 | 成本/天 |
|------|------|--------------|---------|
| 信息清洗 | Haiku | ~50K | ~$0.01 |
| Planner | Haiku | ~30K | ~$0.006 |
| Link Filter | Haiku | ~20K | ~$0.004 |
| Sub-Summary | Haiku | ~100K | ~$0.02 |
| Final Writer | Sonnet | ~50K | ~$0.15 |
| 图片选择 | Haiku | ~10K | ~$0.002 |
| **总计** | - | ~260K | **~$0.19** |

*基于每日处理 200 条原始 RSS，筛选后 15 条深度研究*
*使用 Haiku 替代 Sonnet 做中间步骤，大幅降低成本*

---

## 关键进阶技巧

### 1. Token 溢出解决方案
- 单篇总结严格限制 500 字
- 最终素材约 1500-2000 字，在 LLM 承载范围内
- 原文内容只取前 8000 字符

### 2. 抓取失败容错
```
节点设置:
- Error Handling: Continue (Using Error Output)
- 后接 If 节点判断是否成功
- 失败则跳过，不影响整体流程
```

### 3. 异步通知 (体验升级)
整个流程可能需要 3-5 分钟，建议在最后添加通知节点：
- 飞书机器人
- 钉钉机器人
- 企业微信
- Email

### 4. 并行优化
- 3 个研究维度可以并行执行 (Split in Batches)
- 多条情报的图片搜索可以并行

---

## 开发优先级

### MVP (最小可行版本)
1. 信息清洗 Agent - 完善筛选逻辑
2. 简化版 Deep Research - 不含联网搜索
3. Report 存储 API
4. 前端今日简报页面

### V1.0
1. 完整 Deep Research + 联网搜索
2. 图片补充 Agent
3. RAG 向量存储

### V2.0
1. 历史情报检索
2. 个性化推送
3. 预警系统集成

---

## 更新日志

- 2026-01-04: V2 设计文档初稿
- 2026-01-04: 新增「AI优先级排序」节点设计，简化Deep Research流程
