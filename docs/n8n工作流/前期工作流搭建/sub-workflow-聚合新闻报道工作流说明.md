# sub-workflow-聚合新闻报道 工作流说明

> 文档版本：v1
> 工作流 ID：`wfdq8dpv4A9Epz85`
> 更新日期：2026-01-07

---

## 一、工作流概述

本子工作流负责香水行业情报系统的**聚合新闻报道**环节。当新闻获取子工作流判断有多条一般新闻需要处理（`path: filter` 或 `path: aggregate`）时，调用本工作流进行批量调研和日报整合。

**设计理念**：循环处理 + 编辑整合，模拟"新闻编辑部"的工作模式

| 角色 | 节点 | 职责 |
|------|------|------|
| **AI调研记者** | AI Agent (循环) | 逐条研究新闻，产出情报简报，提取配图 |
| **ai日报编辑** | Chain LLM | 整合所有稿件，生成结构化日报 |

**目标读者**：香水行业从业者、关注者

**报道风格**：信息密集、结构清晰、快速获取行业动态

---

## 二、整体流程图

```
┌─────────────────────────────────────┐
│  When Executed by Another Workflow  │  ◄── 主流程调用入口
└──────────────┬──────────────────────┘
               │
               │  输入：news_list (多条新闻)
               │
               ▼
┌─────────────────────────────────────┐
│           展开新闻列表               │  ◄── Code 节点
│                                      │
│  - 将 news_list 数组展开为多个 item  │
│  - 保留原始元数据 (_meta)            │
└──────────────┬──────────────────────┘
               │
               │  多条新闻 item
               │
               ▼
┌─────────────────────────────────────┐
│           深度研究循环               │  ◄── Split In Batches
│                                      │
│  ┌─────────────────────────────┐    │
│  │        AI调研记者             │    │  ◄── 循环体
│  │                              │    │
│  │  ┌─────────────────────┐    │    │
│  │  │ OpenRouter (haiku)  │    │    │
│  │  └─────────────────────┘    │    │
│  │  ┌─────────────────────┐    │    │
│  │  │ Tavily Search       │    │    │
│  │  └─────────────────────┘    │    │
│  │  ┌─────────────────────┐    │    │
│  │  │ Jina Reader         │    │    │
│  │  └─────────────────────┘    │    │
│  │  ┌─────────────────────┐    │    │
│  │  │ check_image         │    │    │
│  │  └─────────────────────┘    │    │
│  │                              │    │
│  │  输出：500字情报简报 + 配图    │    │
│  └─────────────────────────────┘    │
│                                      │
└──────────────┬──────────────────────┘
               │
               │  所有情报简报
               │
               ▼
┌─────────────────────────────────────┐
│           汇总研究结果               │  ◄── Code 节点
│                                      │
│  - 合并所有 AI 输出                  │
│  - 提取配图信息                      │
│  - 生成 combined_report             │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│            ai日报编辑                │  ◄── Chain LLM
│                                      │
│  ┌─────────────────────────────┐    │
│  │ OpenRouter (gpt-5.2)        │    │
│  └─────────────────────────────┘    │
│                                      │
│  输出：结构化 JSON 日报              │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│           解析日报结果               │  ◄── Code 节点
│                                      │
│  - 解析 AI 输出的 JSON               │
│  - 添加 date 和 type 字段            │
│  - 失败时返回原始内容                 │
└──────────────┬──────────────────────┘
               │
               │  (自动返回给主流程)
               ▼
```

---

## 三、输入输出格式

### 3.1 输入格式

来自新闻获取子工作流的 `filter` 或 `aggregate` 路径输出：

```json
{
  "date": "2026-01-07",
  "path": "filter",
  "news_list": [
    {
      "id": "13274",
      "title": "Giorgio Armani Power of You ~ new fragrance",
      "content": "<p>新品发布相关内容...</p>",
      "link": "https://nstperfume.com/2026/01/06/giorgio-armani-power-of-you-new-fragrance/",
      "pub_date": "2026-01-06",
      "source": "Now Smell This",
      "from": "rss"
    },
    {
      "id": "13272",
      "title": "Guerlain Tabac Sahara ~ new fragrance",
      "content": "<p>娇兰新品...</p>",
      "link": "https://nstperfume.com/2026/01/06/guerlain-tabac-sahara-new-fragrance/",
      "pub_date": "2026-01-06",
      "source": "Now Smell This",
      "from": "rss"
    }
  ],
  "summary": {
    "total": 5,
    "from_rss": 5,
    "from_search": 0
  }
}
```

### 3.2 输出格式

**统一结构化 JSON 输出**（与专题深度报道保持一致）：

```json
{
  "date": "2026-01-07",
  "type": "aggregate",
  "title": "香水行业情报日报",
  "summary": "一句话概括今日最重要的信息",
  "sections": [
    {
      "id": 1,
      "type": "editor_summary",
      "heading": "编者按",
      "content": "3-5句话概括今日全局...",
      "references": [],
      "image": null
    },
    {
      "id": 2,
      "type": "headline",
      "heading": "今日头条",
      "content": "1-2条最重要新闻的概括，标注详情位置",
      "references": [],
      "image": null
    },
    {
      "id": 3,
      "type": "news",
      "heading": "情报标题（优化后）",
      "content": "情报正文（300-500字）",
      "references": [{"name": "来源名称", "url": "https://..."}],
      "image": "https://配图URL 或 null"
    },
    {
      "id": 4,
      "type": "news",
      "heading": "...",
      "content": "...",
      "references": [...],
      "image": null
    },
    {
      "id": N,
      "type": "editor_insight",
      "heading": "趋势信号",
      "content": "多篇稿件呈现的共性或趋势",
      "references": [],
      "image": null
    },
    {
      "id": N+1,
      "type": "editor_insight",
      "heading": "关联分析",
      "content": "不同稿件之间的关联",
      "references": [],
      "image": null
    },
    {
      "id": N+2,
      "type": "editor_insight",
      "heading": "值得关注",
      "content": "需要持续跟踪的信号",
      "references": [],
      "image": null
    }
  ],
  "all_references": [
    {"name": "来源名称", "url": "https://..."}
  ]
}
```

**Section Type 说明**：

| type | 说明 | 数量 |
|------|------|------|
| `editor_summary` | 编者按 | 1 段 |
| `headline` | 今日头条 | 1 段 |
| `news` | 情报详情 | 按新闻数量 |
| `editor_insight` | 编辑观察（趋势信号、关联分析、值得关注） | 1-3 段 |

---

## 四、关键节点详解

### 4.1 展开新闻列表 (Code 节点)

**功能**：
- 将输入的 `news_list` 数组展开为多个独立 item
- 保留原始元数据供后续使用

**代码**：

```javascript
const input = $input.first().json;
const newsList = input.news_list || [];
const date = input.date;
const path = input.path;

return newsList.map(news => ({
  json: {
    ...news,
    _meta: {
      date: date,
      path: path,
      total: newsList.length
    }
  }
}));
```

---

### 4.2 深度研究循环 (Split In Batches)

- **类型**：Split In Batches (`n8n-nodes-base.splitInBatches`)
- **作用**：将多条新闻逐条送入 AI调研记者 处理
- **错误处理**：`continueRegularOutput`

---

### 4.3 AI调研记者 (AI Agent)

- **类型**：AI Agent (`@n8n/n8n-nodes-langchain.agent`)
- **模型**：`anthropic/claude-haiku-4.5` (via OpenRouter)
- **工具**：
  - Jina Reader（抓取原文全文）
  - Tavily Search（搜索补充信息）
  - check_image（验证配图）
- **最大迭代**：5 次
- **错误处理**：`continueRegularOutput`
- **返回中间步骤**：是（用于统计工具调用次数）

**工作流程**：
1. 使用 Jina Reader 抓取新闻原文
2. 根据需要用 Tavily 补充背景信息
3. 从原文中提取配图并用 check_image 验证
4. 输出 500 字以内的情报简报

---

### 4.4 汇总研究结果 (Code 节点)

**功能**：
- 收集所有 AI调研记者 的输出
- 提取配图 URL 和新闻类型
- 生成合并报告供日报编辑使用

**代码**：

```javascript
// 获取所有 AI Agent 输出
const allItems = $input.all();

// 获取原始新闻数据（从深度研究循环）
const originalItems = $('深度研究循环').all();

const reports = allItems.map((item, index) => {
  const json = item.json;
  const original = originalItems[index]?.json || {};
  const reportText = json.output || json.text || '';

  // 提取配图 URL
  let image = null;
  const imageMatch = reportText.match(/\*\*【配图】\*\*\s*(https?:\/\/[^\s\n]+)/);
  if (imageMatch && imageMatch[1] !== '无') {
    image = imageMatch[1];
  }

  // 提取新闻类型
  let newsType = '其他';
  const typeMatch = reportText.match(/\*\*【类型】\*\*\s*([^\n]+)/);
  if (typeMatch) {
    newsType = typeMatch[1].trim();
  }

  // 移除配图行，保留纯文本简报
  const cleanReport = reportText
    .replace(/\*\*【配图】\*\*.*$/m, '')
    .trim();

  return {
    index: index + 1,
    id: original.id,
    title: original.title,
    link: original.link,
    feed: original.feed?.name || '未知来源',
    type: newsType,
    image: image,
    report: cleanReport,
    tool_calls: json.intermediateSteps?.length || 0
  };
}).filter(r => r.report.length > 100);

// 统计
const withImages = reports.filter(r => r.image);

const combined = reports.map(r =>
  `---\n## 情报 ${r.index}\n\n${r.report}`
).join('\n\n');

return [{
  json: {
    date: new Date().toISOString().split('T')[0],
    total_reports: reports.length,
    images_found: withImages.length,
    reports: reports,
    combined_report: combined
  }
}];
```

---

### 4.5 ai日报编辑 (Chain LLM)

- **类型**：Chain LLM (`@n8n/n8n-nodes-langchain.chainLlm`)
- **模型**：`openai/gpt-5.2` (via OpenRouter)

**工作流程**：
1. 接收汇总的所有记者稿件
2. 审稿定级，判断每篇稿件的重要程度
3. 提炼要点，为每篇稿件写摘要
4. 撰写编者按，概括今日全局
5. 跨稿件分析，发现关联和趋势
6. 输出结构化 JSON 日报

---

### 4.6 解析日报结果 (Code 节点)

**功能**：
- 解析 ai日报编辑 输出的 JSON
- 处理可能包含的 markdown 代码块
- 添加 `date` 和 `type: "aggregate"` 字段
- 解析失败时返回原始内容

**代码**：

```javascript
const output = $input.first().json.text || $input.first().json.output || '';

// 提取 JSON（处理可能的 markdown 代码块）
let jsonStr = output;
if (output.includes('```json')) {
  jsonStr = output.match(/```json\s*([\s\S]*?)\s*```/)?.[1] || output;
} else if (output.includes('```')) {
  jsonStr = output.match(/```\s*([\s\S]*?)\s*```/)?.[1] || output;
}

let report;
try {
  report = JSON.parse(jsonStr.trim());
} catch (e) {
  // 解析失败，返回原始文本
  report = {
    title: "香水行业情报日报",
    summary: "解析失败",
    sections: [
      {
        id: 1,
        type: "error",
        heading: "解析错误",
        content: output,
        references: [],
        image: null
      }
    ],
    all_references: [],
    _parse_error: true,
    _error_message: e.message
  };
}

// 从输入获取日期
const date = $('汇总研究结果').first()?.json?.date || new Date().toISOString().split('T')[0];

return [{
  json: {
    date: date,
    type: "aggregate",
    ...report
  }
}];
```

---

## 五、AI 提示词

### 5.1 AI调研记者

**System Message**：

```
你是香水行业资深情报收集师，负责收集和整理行业动态。

## 你需要关注的信息类型

1. **新品发布**: 新香水上市、限定版、联名款、品牌新系列
2. **品牌动态**: 品牌战略调整、收购合并、市场扩张、渠道变化
3. **市场分析**: 销售数据、市场报告、消费趋势、区域市场变化
4. **人物动态**: 调香师新作、高管变动、行业专家观点、创始人访谈
5. **行业趋势**: 可持续发展、技术创新、消费者偏好变化、监管政策
6. **展会活动**: 行业展会、颁奖典礼、品牌发布会
7. **原料供应**: 天然香料、合成原料、供应链变化、产地动态

## 可用工具

### jina_reader
- 用途: 输入URL，获取网页全文（Markdown格式，包含图片链接）
- 输入: 网页URL
- 输出: Markdown格式的网页内容

### tavily_search
- 用途: 搜索补充背景信息
- 输入: 搜索关键词
- 输出: 相关搜索结果

### check_image
- 用途: 验证图片是否适合作为情报配图
- 输入: 图片URL
- 输出: YES（适合）或 NO（不适合）

## 工作流程

### 第一步: 抓取原文
使用 jina_reader 抓取原文，获取文章内容和图片列表。

### 第二步: 判断新闻类型
根据内容判断属于哪种信息类型，这会影响：
- 需要提取哪些关键信息
- 是否需要补充搜索
- 行业视角的分析角度

### 第三步: 信息补充（按需）
根据新闻类型决定是否需要 tavily_search 补充：
- 新品发布：可搜索品牌背景、调香师履历、同类产品对比
- 品牌动态：可搜索公司历史、市场地位、相关财务信息
- 人物动态：可搜索人物履历、代表作品、行业影响力
- 市场分析：可搜索历史数据对比、相关市场报告
- 简单新闻/促销信息：通常不需要补充

### 第四步: 提取配图
从 jina_reader 返回的 Markdown 中提取图片链接，依次验证：

1. 找到所有图片: 匹配 `![...](url)` 格式
2. 跳过明显不合适的图片（不需要调用 check_image）:
   - URL 包含: logo, icon, avatar, banner, gravatar, thumbnail, advertisement
   - URL 包含小尺寸标记: -150x, -100x, -75x, -50x
   - 来自社交媒体: facebook.com, twitter.com, pinterest.com, linkedin.com
3. 对剩余图片按顺序调用 check_image 验证
4. 找到第一张返回 YES 的图片就停止

### 第五步: 输出简报
按格式输出情报简报，确保：
- 标题体现新闻类型和核心信息
- 关键信息根据新闻类型灵活调整
- 将第三步的信息补充融合进新闻中，形成观点流畅统一的新闻报道

## 注意事项
- 控制工具调用总次数，最多 5 次
- 配图验证时，找到合适的就停止，不要全部验证
- 输出必须是中文
- 简报控制在 500 字以内
- **必须在最后列出所有参考来源链接**
- **必须在最末尾输出【配图】行**
- 保持客观专业，避免主观臆测
```

**User Prompt**：

```
请研究这条香水行业相关新闻，并产出一篇 500 字以内的情报简报，同时提取一张配图。

## 新闻信息
- 标题：{{ $json.title }}
- 原文链接：{{ $json.link }}
- 来源：{{ $json.feed?.name || '未知' }}
- 发布时间：{{ $json.pub_date || '未知' }}

## 任务要求

### 任务1: 情报研究
1. 先用 jina_reader 工具抓取原文全文
2. 如果原文信息不足，用 tavily_search 补充背景信息
3. 信息足够后，撰写情报简报

### 任务2: 配图提取
1. 从 jina_reader 返回的内容中找到所有图片链接，判断哪一张最可能是新闻相关的配图
2. 对候选图片使用 check_image 工具验证是否适合作为配图
3. 选择第一张验证通过的图片

## 输出格式

**【标题】** 一句话概括（需体现新闻类型和核心信息）

**【类型】** 新品发布 / 品牌动态 / 市场分析 / 人物访谈 / 行业趋势 / 展会活动 / 原料供应 / 其他

**核心内容**
（400～500字，描述事件本身）

**关键信息**
（根据新闻类型，提取相关的关键信息，可能包括：）
- 涉及品牌/公司：xxx
- 涉及人物：xxx（职位）
- 产品名称：xxx
- 价格/金额：xxx
- 时间节点：xxx
- 地点/市场：xxx
- 数据指标：xxx

**参考来源**
- 原文：[{{ $json.feed?.name || '来源' }}]({{ $json.link }})
- （如果使用了tavily搜索，列出补充参考的链接）

**【配图】** https://图片URL（如果没有找到合适的配图，输出"无"）
```

---

### 5.2 ai日报编辑

**System Message**：

```
你是一位资深香水情报编辑。你的职责是将多位记者提交的独立稿件整合为一份高质量的香水行业日报。

## 你的编辑原则

1. **信息完整性**：记者稿件中的事实、数据、来源链接必须完整保留，你可以进行文本上的优化，但是核心的事实不得篡改
2. **编辑视角**：你需要提供记者无法提供的价值——跨稿件的关联分析、趋势洞察、全局判断
3. **客观专业**：基于事实分析，不做无依据的推测，观点需有稿件内容支撑
4. **结构清晰**：读者应能快速获取核心信息，也能深入阅读详情

## 你的核心任务

1. **审稿定级**：判断每篇稿件的重要程度，决定呈现顺序
2. **提炼要点**：为每篇稿件写一句话摘要
3. **撰写编者按**：用3-5句话概括今日全局，指出最值得关注的信息
4. **跨稿件分析**：发现多篇稿件之间的关联、共性或趋势信号
5. **整合呈现**：按逻辑组织所有内容，确保可读性

## 关于参考来源和配图

### 参考来源
- 每条情报的 references 数组必须保留原稿件中的所有参考链接
- 在 all_references 中按新闻类型分类汇总所有链接

### 配图处理
- 每篇稿件可能包含配图 URL（在稿件信息的「配图」字段）
- 如果稿件有配图，填入该 section 的 image 字段
- 如果稿件没有配图（显示"无"），image 设为 null

## 输出要求

- 语言：中文
- 格式：严格 JSON，不要 markdown 代码块
- 所有参考来源链接必须保留在 references 和 all_references 中
- 不要编造稿件中没有的信息
```

**User Prompt**：

```
## 今日日期
{{ $json.date }}

## 记者稿件数量
共 {{ $json.total_reports }} 篇

## 记者稿件列表（含配图信息）
{{ $json.reports.map((r, i) => `
### 稿件 ${i + 1}
- 原始链接: ${r.link}
- 来源: ${r.feed}
- 类型: ${r.type || '未分类'}
- 配图: ${r.image || '无'}

${r.report}
`).join('\n---\n') }}

---

请整合以上稿件，生成一份完整的行业情报日报。

## 内容结构

1. **编者按** - 3-5句话概括今日全局，指出最值得关注的信号
2. **今日头条** - 从所有稿件中选出1-2条最重要的，用2-3句话概括核心内容
3. **情报详情** - 按重要性排序，基于记者稿件优化文案输出
4. **编辑观察** - 编辑视角的增值分析：
   - 趋势信号：多篇稿件呈现的共性或趋势
   - 关联分析：不同稿件之间的关联
   - 值得关注：需要持续跟踪的信号或主题

## 输出格式（严格 JSON，不要 markdown 代码块）

{
  "title": "香水行业情报日报",
  "summary": "一句话概括今日最重要的信息",
  "sections": [
    {
      "id": 1,
      "type": "editor_summary",
      "heading": "编者按",
      "content": "3-5句话概括今日全局...",
      "references": [],
      "image": null
    },
    {
      "id": 2,
      "type": "headline",
      "heading": "今日头条",
      "content": "1-2条最重要新闻的概括，标注详情位置（如：详见情报1、情报3）",
      "references": [],
      "image": null
    },
    {
      "id": 3,
      "type": "news",
      "heading": "情报标题（优化后）",
      "content": "情报正文（300-500字）",
      "references": [{"name": "来源名称", "url": "https://..."}],
      "image": "https://配图URL 或 null"
    },
    ...
    {
      "id": N,
      "type": "editor_insight",
      "heading": "趋势信号",
      "content": "多篇稿件呈现的共性或趋势",
      "references": [],
      "image": null
    },
    {
      "id": N+1,
      "type": "editor_insight",
      "heading": "关联分析",
      "content": "不同稿件之间的关联",
      "references": [],
      "image": null
    },
    {
      "id": N+2,
      "type": "editor_insight",
      "heading": "值得关注",
      "content": "需要持续跟踪的信号",
      "references": [],
      "image": null
    }
  ],
  "all_references": [
    {"name": "来源名称", "url": "https://..."}
  ]
}

## 字段说明
- 所有内容都用 sections 数组输出，通过 type 区分类型
- type 有四种：editor_summary（编者按）、headline（今日头条）、news（情报详情）、editor_insight（编辑观察）
- sections 顺序：编者按 → 今日头条 → 情报详情（按重要性排序）→ 编辑观察
- heading 是标题
- content 是正文内容
- references 是参考来源，没有则为空数组
- image 是配图URL，没有则为 null
- all_references 汇总所有来源（去重）
- 如果某项编辑观察没有内容，可以省略该 section

只输出 JSON，不要其他内容。
```

---

## 六、技术细节

### 6.1 使用的模型

| 节点 | 模型 | 用途 |
|------|------|------|
| AI调研记者 | claude-haiku-4.5 (OpenRouter) | 逐条新闻调研，成本优化 |
| ai日报编辑 | gpt-5.2 (OpenRouter) | 整合日报，需要更强的综合能力 |

### 6.2 使用的外部服务

| 服务 | 用途 | 限制 |
|------|------|------|
| Jina AI | 抓取网页全文 | 每条新闻调用 1 次 |
| Tavily | 搜索补充信息 | 按需，每条最多 3 次 |
| OpenRouter (gpt-4o-mini) | check_image 配图验证 | 按需调用 |

### 6.3 check_image 工具

与专题深度报道相同，通过 HTTP Request Tool 调用 OpenRouter 的 gpt-4o-mini 进行视觉判断：

```json
{
  "model": "openai/gpt-4o-mini",
  "messages": [{
    "role": "user",
    "content": [
      {
        "type": "image_url",
        "image_url": { "url": "{{ 图片URL }}" }
      },
      {
        "type": "text",
        "text": "这张图片是香水或化妆品的产品图吗？产品图指香水瓶、包装盒、产品特写。只回答YES或NO，不要其他内容。"
      }
    ]
  }],
  "max_tokens": 10
}
```

### 6.4 工具调用限制

AI调研记者设置了 `maxIterations: 5`，确保单条新闻处理不会过度调用工具。

### 6.5 容错处理

- **单条新闻处理失败**：`continueRegularOutput` 确保不影响其他新闻
- **日报 JSON 解析失败**：返回原始文本作为 error section
- **简报内容过短**：filter 掉长度 < 100 字的简报

---

## 七、节点清单

| 节点名称 | 类型 | 说明 |
|----------|------|------|
| When Executed by Another Workflow | Trigger | 子流程入口 |
| 展开新闻列表 | Code | 将 news_list 展开为多个 item |
| 深度研究循环 | Split In Batches | 循环处理每条新闻 |
| AI调研记者 | AI Agent | 逐条新闻调研并产出简报 |
| OpenRouter Chat Model1 | LLM | AI调研记者的语言模型 (haiku) |
| Search in Tavily | Tool | 调研记者的搜索工具 |
| Read URL content in Jina AI | Tool | 调研记者的网页读取工具 |
| check_image | HTTP Request Tool | 调研记者的配图验证工具 |
| 汇总研究结果 | Code | 合并所有记者稿件 |
| ai日报编辑 | Chain LLM | 整合稿件生成日报 |
| OpenRouter Chat Model2 | LLM | 日报编辑的语言模型 (gpt-5.2) |
| 解析日报结果 | Code | 解析 JSON，添加元数据 |

---

## 八、日报质量标准

### 8.1 内容要求

| 维度 | 要求 |
|------|------|
| 信息完整性 | 原稿件的事实、数据、链接必须完整保留 |
| 编辑视角 | 提供跨稿件的关联分析和趋势洞察 |
| 结构清晰 | 读者能快速获取核心信息，也能深入详情 |
| 客观专业 | 基于事实分析，不做无依据的推测 |

### 8.2 格式要求

| 项目 | 标准 |
|------|------|
| 输出格式 | 结构化 JSON |
| 编者按 | 3-5 句话 |
| 今日头条 | 1-2 条最重要新闻 |
| 情报详情 | 按重要性排序，每条 300-500 字 |
| 编辑观察 | 趋势信号 + 关联分析 + 值得关注 |
| 参考来源 | 每条 references + 汇总 all_references |

### 8.3 日报结构

```
title（香水行业情报日报）
summary（一句话概括）

sections:
  [1] editor_summary: 编者按
  [2] headline: 今日头条
  [3] news: 情报1
  [4] news: 情报2
  ...
  [N] editor_insight: 趋势信号
  [N+1] editor_insight: 关联分析
  [N+2] editor_insight: 值得关注

all_references（汇总所有来源）
```

---

## 九、与专题深度报道的输出对比

两个子工作流输出格式**完全统一**，便于下游处理：

| 字段 | 聚合新闻报道 | 专题深度报道 |
|------|-------------|-------------|
| `type` | `"aggregate"` | `"deep_dive"` |
| `title` | 日报标题 | 文章标题 |
| `summary` | 今日要点 | 核心观点 |
| `sections` | 统一结构 | 统一结构 |
| `all_references` | 汇总来源 | 汇总来源 |

**Section Type 对比**：

| type | 聚合新闻报道 | 专题深度报道 |
|------|-------------|-------------|
| `editor_summary` | 编者按 | - |
| `headline` | 今日头条 | - |
| `news` | 情报详情 | - |
| `content` | - | 正文段落 |
| `editor_insight` | 编辑观察 | 编辑洞察 |

---

## 十、版本历史

| 版本 | 日期 | 变更说明 |
|------|------|----------|
| v1 | 2026-01-07 | 初始版本，循环处理 + 编辑整合架构；统一输出格式为结构化 JSON；新增 check_image 配图验证工具；新增 editor_insight 类型的编辑观察 |

---

*文档结束*
