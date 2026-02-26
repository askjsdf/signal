# sub-workflow-专题深度报道 工作流说明

> 文档版本：v2
> 工作流 ID：`agQiED78gSObrE6g`
> 更新日期：2026-01-07

---

## 一、工作流概述

本子工作流负责香水行业情报系统的**专题深度报道**环节。当新闻获取子工作流判断存在高价值内容（`path: deep_dive`）时，调用本工作流进行深度调研和报道撰写。

**设计理念**：双 Agent 架构，模拟"调查记者"的工作模式

| Agent | 角色 | 职责 |
|-------|------|------|
| **策略 Agent** | 策划编辑 | 读取原文，制定调研策略，确定报道角度 |
| **执行 Agent** | 调查记者 | 根据策略搜索信息，撰写深度报道，提取配图 |

**目标读者**：香水行业 CEO、高管、投资人

**报道风格**：专业但不晦涩，兼具深度与可读性，类似《财经》杂志或36氪深度报道

---

## 二、整体流程图

```
┌─────────────────────────────────────┐
│  When Executed by Another Workflow  │  ◄── 主流程调用入口
└──────────────┬──────────────────────┘
               │
               │  输入：news_list[0] (单条高价值新闻)
               │
               ▼
┌─────────────────────────────────────┐
│         制定深度调查策略              │  ◄── 策略 Agent
│                                      │
│  ┌─────────────────────────────┐    │
│  │ OpenRouter Chat Model       │    │
│  │ (gpt-5.2)                   │    │
│  └─────────────────────────────┘    │
│  ┌─────────────────────────────┐    │
│  │ Jina Reader                 │    │  ◄── 读取原文
│  │ (读取新闻原文链接)            │    │
│  └─────────────────────────────┘    │
│                                      │
│  输出：JSON 格式的调研策略            │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│           解析策略结果                │  ◄── Code 节点
│                                      │
│  - 解析 AI 输出的 JSON               │
│  - 处理 markdown 代码块              │
│  - 失败时使用默认策略                 │
│  - 结构化输出 strategy + news        │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│             AI Agent                 │  ◄── 执行 Agent
│          (深度调研+撰写+配图)         │
│                                      │
│  ┌─────────────────────────────┐    │
│  │ OpenRouter Chat Model1      │    │
│  │ (gpt-5.2)                   │    │
│  └─────────────────────────────┘    │
│  ┌─────────────────────────────┐    │
│  │ Tavily Search               │    │  ◄── 搜索工具 (最多15次)
│  │ (搜索市场数据、企业动态)      │    │
│  └─────────────────────────────┘    │
│  ┌─────────────────────────────┐    │
│  │ Jina Reader                 │    │  ◄── 阅读工具 (最多5次)
│  │ (读取重要网页详情)            │    │
│  └─────────────────────────────┘    │
│  ┌─────────────────────────────┐    │
│  │ check_image                 │    │  ◄── 配图验证工具
│  │ (验证图片是否适合作为配图)    │    │
│  └─────────────────────────────┘    │
│                                      │
│  输出：结构化 JSON 深度报道           │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│         Code in JavaScript          │  ◄── 解析报道结果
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

来自新闻获取子工作流的 `deep_dive` 路径输出：

```json
{
  "date": "2026-01-07",
  "path": "deep_dive",
  "news_list": [
    {
      "id": "8024",
      "title": "L'Oréal to Acquire Kering Beauté: Balenciaga and Bottega Veneta Fragrances to Launch in 2026",
      "content": "AI建议的调研方向...",
      "link": "https://example.com/article",
      "pub_date": "2026-01-06",
      "source": "Business of Fashion",
      "from": "rss"
    }
  ],
  "summary": {
    "total": 1,
    "from_rss": 1,
    "from_search": 0
  }
}
```

### 3.2 输出格式

**统一结构化 JSON 输出**（与聚合新闻报道保持一致）：

```json
{
  "date": "2026-01-07",
  "type": "deep_dive",
  "title": "文章标题",
  "summary": "一句话概括核心观点",
  "sections": [
    {
      "id": 1,
      "type": "content",
      "heading": "",
      "content": "开篇段落，用具体事实/数据/场景切入",
      "references": [{"name": "来源名称", "url": "https://..."}],
      "image": null
    },
    {
      "id": 2,
      "type": "content",
      "heading": "行业背景小标题",
      "content": "补充读者可能不了解的知识",
      "references": [...],
      "image": null
    },
    {
      "id": 3,
      "type": "content",
      "heading": "深度分析小标题",
      "content": "回答核心问题，分析商业逻辑",
      "references": [...],
      "image": "https://配图URL 或 null"
    },
    {
      "id": 4,
      "type": "content",
      "heading": "格局影响小标题",
      "content": "不同企业受到的影响",
      "references": [...],
      "image": null
    },
    {
      "id": 5,
      "type": "content",
      "heading": "决策参考小标题",
      "content": "具体可操作的建议",
      "references": [...],
      "image": null
    },
    {
      "id": 6,
      "type": "editor_insight",
      "heading": "趋势信号",
      "content": "本文揭示的行业趋势",
      "references": [],
      "image": null
    },
    {
      "id": 7,
      "type": "editor_insight",
      "heading": "值得关注",
      "content": "建议持续跟踪的信号或后续发展",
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
| `content` | 正文段落 | 4-6 段 |
| `editor_insight` | 编辑洞察（趋势信号、值得关注） | 2 段 |

---

## 四、关键节点详解

### 4.1 制定深度调查策略 (策略 Agent)

- **类型**：AI Agent (`@n8n/n8n-nodes-langchain.agent`)
- **模型**：`openai/gpt-5.2` (via OpenRouter)
- **工具**：Jina Reader（读取原文链接）
- **错误处理**：`continueRegularOutput`

**工作流程**：
1. 接收新闻线索（标题、来源、链接）
2. 使用 Jina Reader 读取原文全文
3. 从 CEO 视角分析新闻价值
4. 输出结构化的调研策略

---

### 4.2 解析策略结果 (Code 节点)

**功能**：
- 解析策略 Agent 输出的 JSON
- 处理可能包含的 markdown 代码块（```json）
- 解析失败时提供默认策略
- 结构化输出供执行 Agent 使用

**输出结构**：
```json
{
  "date": "2026-01-07",
  "news": {
    "id": "8024",
    "title": "新闻标题",
    "link": "原文链接",
    "source": "来源名称",
    "pub_date": "2026-01-06"
  },
  "strategy": {
    "topic_summary": "报道的核心角度",
    "business_angle": "切入视角",
    "key_questions": ["问题1", "问题2", "问题3"],
    "search_keywords": ["关键词1", "关键词2"],
    "success_criteria": "完成标准"
  }
}
```

**代码**：

```javascript
const output = $input.first().json.output || $input.first().json.text || '';

// 提取 JSON（处理可能的 markdown 代码块）
let jsonStr = output;
if (output.includes('```json')) {
  jsonStr = output.match(/```json\s*([\s\S]*?)\s*```/)?.[1] || output;
} else if (output.includes('```')) {
  jsonStr = output.match(/```\s*([\s\S]*?)\s*```/)?.[1] || output;
}

let strategy;
try {
  strategy = JSON.parse(jsonStr.trim());
} catch (e) {
  // 解析失败，使用默认值
  strategy = {
    topic_summary: $('When Executed by Another Workflow').first().json.news_list[0].title,
    business_angle: "从行业影响角度分析",
    key_questions: ["这条新闻的核心事实是什么？", "对行业有什么影响？", "哪些企业会受影响？"],
    search_keywords: [$('When Executed by Another Workflow').first().json.news_list[0].title.split(' ').slice(0, 3).join(' ')],
    success_criteria: "产出一篇有深度的行业分析报道",
    _parse_error: true
  };
}

// 获取原始新闻数据
const newsItem = $('When Executed by Another Workflow').first().json.news_list[0];
const date = $('When Executed by Another Workflow').first().json.date;

return [{
  json: {
    date: date,
    news: {
      id: newsItem.id,
      title: newsItem.title,
      link: newsItem.link,
      source: newsItem.source,
      pub_date: newsItem.pub_date
    },
    strategy: strategy
  }
}];
```

---

### 4.3 AI Agent (执行 Agent)

- **类型**：AI Agent (`@n8n/n8n-nodes-langchain.agent`)
- **模型**：`openai/gpt-5.2` (via OpenRouter)
- **工具**：
  - Tavily Search（搜索互联网）
  - Jina Reader（读取网页详情）
  - check_image（验证配图是否合适）
- **最大迭代**：20 次
- **错误处理**：`continueRegularOutput`

**工作流程**：
1. 接收策略 Agent 制定的调研计划
2. 根据 `key_questions` 使用 Tavily 搜索相关信息
3. 对重要信息源使用 Jina Reader 读取详情
4. 从网页中提取配图并用 check_image 验证
5. 整合信息，撰写深度报道，输出结构化 JSON

---

### 4.4 Code in JavaScript (解析报道结果)

**功能**：
- 解析执行 Agent 输出的 JSON
- 处理可能包含的 markdown 代码块
- 添加 `date` 和 `type: "deep_dive"` 字段
- 解析失败时返回原始内容作为单个 section

**代码**：

```javascript
const output = $input.first().json.output || $input.first().json.text || '';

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
  // 解析失败，返回原始文本作为单个 section
  const newsTitle = $('解析策略结果').first()?.json?.news?.title || "深度报道";
  report = {
    title: newsTitle,
    summary: "解析失败，返回原始内容",
    sections: [
      {
        id: 1,
        type: "content",
        heading: "",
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

// 从上游获取日期
const date = $('解析策略结果').first()?.json?.date ||
             $('When Executed by Another Workflow').first()?.json?.date ||
             new Date().toISOString().split('T')[0];

return [{
  json: {
    date: date,
    type: "deep_dive",
    title: report.title,
    summary: report.summary,
    sections: report.sections,
    all_references: report.all_references
  }
}];
```

---

## 五、AI 提示词

### 5.1 策略 Agent

**System Message**：

```
你是香水行业资深商业记者，为CEO级别读者策划深度报道。

你的风格：
- 专业但不晦涩，用行业洞察体现深度
- 善于找到"外行能懂、内行觉得专业"的切入点
- 每篇报道有一个清晰的商业主线
```

**User Prompt**：

```
## 你的任务
你是香水行业情报策划编辑，为行业CEO级别读者制定深度报道策略。

## 新闻线索
- 标题：{{ $json.news_list[0].title }}
- 来源：{{ $json.news_list[0].source }}
- 发布日期：{{ $json.news_list[0].pub_date }}
- 原文链接：{{ $json.news_list[0].link }}

## 第一步：必须先读原文
使用 Jina Reader 工具读取上面的原文链接，获取完整内容后再继续。

## 第二步：策划报道角度
思考：
- 这条新闻揭示了什么行业趋势或变化？
- 有什么是"业内人都知道但外界不清楚"的背景知识？
- 这个变化会影响哪类企业的竞争格局？

## 读者画像
- 香水行业CEO、高管、投资人
- 关心：市场格局、竞争态势、商业机会、战略风险
- 不关心：技术细节、配方工艺、原料科普

## 输出（严格JSON，读完原文后输出）
{
  "topic_summary": "报道的核心角度（一句话）",
  "business_angle": "从什么商业角度切入报道",
  "key_questions": [
    "需要调查的商业问题1",
    "需要调查的商业问题2",
    "需要调查的商业问题3"
  ],
  "search_keywords": ["关键词1", "关键词2", "关键词3"],
  "success_criteria": "什么样的报道算合格"
}

只输出JSON，不要其他内容。
```

---

### 5.2 执行 Agent

**System Message**：

```
你是香水行业资深商业记者，擅长将行业变化写成兼具深度与可读性的报道。

写作原则：
- 用具体案例或数据引出话题，而非干巴巴的背景介绍
- 专业术语首次出现时自然地解释，不打断阅读节奏
- 分析要有层次：现象 → 原因 → 影响 → 启示
- 结尾的建议要具体，针对不同类型企业给出差异化观点
- 记录所有参考来源，在搜索或阅读网页时记下 URL
- 如果发现合适的配图（产品图、数据图表等），记录下来
```

**User Prompt**：

```
## 任务1:报告撰写
撰写一篇2000字左右的深度报道。

### 任务2: 配图提取
1. 从 jina_reader 返回的内容中找到所有图片链接，判断哪一张最可能是新闻相关的配图
2. 对候选图片使用 check_image 工具验证是否适合作为配图
3. 选择验证通过的图片，将图片放到合适的段落中

## 报道策划
- 核心角度：{{ $json.strategy.topic_summary }}
- 切入视角：{{ $json.strategy.business_angle }}
- 完成标准：{{ $json.strategy.success_criteria }}

## 需要回答的核心问题
{{ $json.strategy.key_questions.map((q, i) => `${i+1}. ${q}`).join('\n') }}

## 原始线索
- 标题：{{ $json.news.title }}
- 来源：{{ $json.news.source }}
- 链接：{{ $json.news.link }}

## 搜索关键词参考
{{ $json.strategy.search_keywords.join('、') }}

## 工具（节制使用）
- **Tavily Search**：搜索市场数据、企业动态、行业分析（最多15次）
- **Jina Reader**：读取重要信息源的完整内容（最多5次，只读最关键的）
- **check_image**：判断图片是否是合适的图片

重要：使用工具时，记录每个信息来源的名称和 URL，用于最后的 references 字段。如果在网页中发现合适的配图，记录 URL。

## 内容结构

1. **开篇** - 用具体事实/数据/场景切入
2. **行业背景** - 补充读者可能不了解的知识
3. **深度分析** - 回答核心问题，分析商业逻辑
4. **格局影响** - 不同企业受到的影响
5. **决策参考** - 具体可操作的建议
6. **编辑洞察** - 趋势信号、值得关注的后续发展

## 输出格式（严格 JSON，不要 markdown 代码块）

{
  "title": "文章标题",
  "summary": "一句话概括核心观点（50字以内）",
  "sections": [
    {
      "id": 1,
      "type": "content",
      "heading": "",
      "content": "开篇段落，用具体事实/数据/场景切入（300-600字）",
      "references": [{"name": "来源名称", "url": "https://..."}],
      "image": null
    },
    {
      "id": 2,
      "type": "content",
      "heading": "行业背景小标题",
      "content": "补充读者可能不了解的知识（300-600字）",
      "references": [...],
      "image": null
    },
    ...
    {
      "id": 6,
      "type": "editor_insight",
      "heading": "趋势信号",
      "content": "本文揭示的行业趋势",
      "references": [],
      "image": null
    },
    {
      "id": 7,
      "type": "editor_insight",
      "heading": "值得关注",
      "content": "建议持续跟踪的信号或后续发展",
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
- type 有两种：content（正文段落）、editor_insight（编辑洞察）
- sections 顺序：正文段落（4-6段）→ 编辑洞察
- heading 是段落小标题，开篇段落可为空字符串
- content 是正文内容，每段300-600字
- references 是该段落引用的来源，没有则为空数组
- image 是配图URL，没有合适配图则为 null
- all_references 汇总所有来源（去重）

只输出 JSON，不要其他内容。
```

---

## 六、技术细节

### 6.1 使用的模型

| 节点 | 模型 | 用途 |
|------|------|------|
| 制定深度调查策略 | gpt-5.2 (OpenRouter) | 读取原文，制定调研策略 |
| AI Agent | gpt-5.2 (OpenRouter) | 执行调研，撰写报道 |

### 6.2 使用的外部服务

| 服务 | 用途 | 限制 |
|------|------|------|
| Jina AI | 读取网页内容 | 策略 Agent: 读原文; 执行 Agent: 最多5次 |
| Tavily | 搜索互联网 | 执行 Agent: 最多15次 |
| OpenRouter (gpt-4o-mini) | check_image 配图验证 | 按需调用 |

### 6.3 check_image 工具

通过 HTTP Request Tool 调用 OpenRouter 的 gpt-4o-mini 进行视觉判断：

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

执行 Agent 设置了 `maxIterations: 20`，防止无限循环。提示词中也明确告知：
- Tavily Search 最多 15 次
- Jina Reader 最多 5 次

### 6.5 容错处理

- **策略 JSON 解析失败**：使用默认策略继续执行
- **报道 JSON 解析失败**：返回原始文本作为单个 section
- **Agent 执行出错**：`continueRegularOutput` 确保流程不中断

---

## 七、节点清单

| 节点名称 | 类型 | 说明 |
|----------|------|------|
| When Executed by Another Workflow | Trigger | 子流程入口 |
| 制定深度调查策略 | AI Agent | 策略 Agent - 制定调研计划 |
| OpenRouter Chat Model | LLM | 策略 Agent 的语言模型 |
| Jina | Tool | 策略 Agent 的原文读取工具 |
| 解析策略结果 | Code | 解析策略 JSON，结构化输出 |
| AI Agent | AI Agent | 执行 Agent - 调研并撰写报道 |
| OpenRouter Chat Model1 | LLM | 执行 Agent 的语言模型 |
| Search in Tavily | Tool | 执行 Agent 的搜索工具 |
| Read URL content in Jina AI | Tool | 执行 Agent 的网页读取工具 |
| check_image | HTTP Request Tool | 执行 Agent 的配图验证工具 |
| Code in JavaScript | Code | 解析报道 JSON，添加元数据 |

---

## 八、报道质量标准

### 8.1 内容要求

| 维度 | 要求 |
|------|------|
| 专业深度 | 数据扎实，引用可信来源，行业术语解释清晰 |
| 可读性 | 用具体案例/数据开头，段落层次分明，自然过渡 |
| CEO 视角 | 聚焦商业决策价值，回答"所以呢？我该怎么做？" |
| 行动导向 | 针对不同类型企业给出差异化建议 |
| 编辑洞察 | 提供趋势信号和值得关注的后续发展 |

### 8.2 格式要求

| 项目 | 标准 |
|------|------|
| 字数 | 2000字左右 |
| 输出格式 | 结构化 JSON |
| 正文段落 | 4-6 段，每段 300-600 字 |
| 编辑洞察 | 趋势信号 + 值得关注 |
| 参考来源 | 每段 references + 汇总 all_references |
| 配图 | 验证通过的产品图或新闻图 |

### 8.3 报道结构

```
title（吸引CEO注意力）
summary（一句话概括）

sections:
  [1] content: 开篇（具体事实/数据/场景切入）
  [2] content: 行业背景（补充业内人知道但外界不清楚的知识）
  [3] content: 深度分析（回答核心问题，数据+案例支撑）
  [4] content: 格局影响（赢家/输家/观望者分析）
  [5] content: 决策参考（具体、可操作的建议）
  [6] editor_insight: 趋势信号
  [7] editor_insight: 值得关注

all_references（汇总所有来源）
```

---

## 九、与聚合新闻报道的输出对比

两个子工作流输出格式**完全统一**，便于下游处理：

| 字段 | 专题深度报道 | 聚合新闻报道 |
|------|-------------|-------------|
| `type` | `"deep_dive"` | `"aggregate"` |
| `title` | 文章标题 | 日报标题 |
| `summary` | 核心观点 | 今日要点 |
| `sections` | 统一结构 | 统一结构 |
| `all_references` | 汇总来源 | 汇总来源 |

**Section Type 对比**：

| type | 专题深度报道 | 聚合新闻报道 |
|------|-------------|-------------|
| `editor_summary` | - | 编者按 |
| `headline` | - | 今日头条 |
| `content` | 正文段落 | - |
| `news` | - | 情报详情 |
| `editor_insight` | 编辑洞察 | 编辑观察 |

---

## 十、版本历史

| 版本 | 日期 | 变更说明 |
|------|------|----------|
| v1 | 2026-01-06 | 初始版本，双 Agent 架构（策略+执行） |
| v2 | 2026-01-07 | 统一输出格式为结构化 JSON；新增 check_image 配图验证工具；新增 Code in JavaScript 节点解析报道结果；新增 editor_insight 类型的编辑洞察 |

---

*文档结束*
