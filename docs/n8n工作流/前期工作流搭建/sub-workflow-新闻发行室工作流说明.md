# sub-workflow-新闻发行室 工作流说明

> 版本：v1
> 更新日期：2026-01-07
> 状态：设计中

## 概述

新闻发行室（Publishing Room）是日报系统 2.0 的核心子工作流，负责将上游子工作流（专题深度报道 / 聚合新闻报道）输出的统一 JSON 格式转换为多种可发布形态。

## 输入格式

接收来自上游的统一 JSON 结构：

```json
{
  "date": "2026-01-07",
  "type": "deep_dive | aggregate",
  "title": "标题",
  "summary": "摘要",
  "sections": [
    {
      "id": 1,
      "type": "editor_summary | headline | news | content | editor_insight",
      "heading": "标题",
      "content": "正文内容",
      "references": [{"name": "来源名称", "url": "https://..."}],
      "image": "https://... 或 null"
    }
  ],
  "all_references": [{"name": "来源名称", "url": "https://..."}]
}
```

## 输出产物

| 产物 | 用途 | 生成方式 |
|------|------|----------|
| **卡片元数据** | 列表页展示 | Code 节点（直接提取） |
| **HTML 正文** | 详情页展示 | AI 生成（Claude Opus） |
| **Takeaway 海报** | 社交媒体分享 | AI 生成（Nano Banana / Gemini） |

## 工作流结构

```
┌─────────────────────────────────────────────────────────────────────┐
│                        sub-workflow-新闻发行室                         │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   [Execute Workflow Trigger]                                        │
│              ↓                                                       │
│   [输入验证] (Code)                                                  │
│              ↓                                                       │
│   ┌─────────┴─────────┬──────────────────┐                          │
│   ↓                   ↓                  ↓                          │
│ [卡片生成]         [HTML生成]        [海报生成]                       │
│ (Code)             (AI Chain)        (AI/HTTP)                       │
│   │                   ↓                  │                          │
│   │              [清理HTML]              │                          │
│   │               (Code)                 │                          │
│   └─────────┬─────────┴──────────────────┘                          │
│             ↓                                                        │
│         [Merge]                                                      │
│             ↓                                                        │
│       [合并输出] (Code)                                              │
│             ↓                                                        │
│       [写入存储] (HTTP Request)                                      │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

## 节点详细设计

### 1. 输入验证 (Code)

**功能**：验证上游输入的 JSON 格式完整性

```javascript
const input = $input.first().json;

// 必填字段验证
const requiredFields = ['date', 'type', 'title', 'sections'];
for (const field of requiredFields) {
  if (!input[field]) {
    throw new Error(`缺少必填字段: ${field}`);
  }
}

// 类型验证
if (!['deep_dive', 'aggregate'].includes(input.type)) {
  throw new Error(`未知报告类型: ${input.type}`);
}

// sections 验证
if (!Array.isArray(input.sections) || input.sections.length === 0) {
  throw new Error('sections 不能为空');
}

return [{ json: input }];
```

### 2. 卡片生成 (Code)

**功能**：从结构化 JSON 直接提取列表页所需元数据

**输出格式**：
```json
{
  "title": "日报标题",
  "summary": "摘要内容",
  "cover_image": "封面图URL或null",
  "tags": ["标签1", "标签2"],
  "intel_count": 5
}
```

**实现逻辑**：
```javascript
const input = $input.first().json;
const sections = input.sections || [];

// 1. 提取封面图：优先使用第一张非空图片
const coverImage = sections
  .filter(s => s.image)
  .map(s => s.image)[0] || null;

// 2. 生成标签：根据 section types 映射
const tagMap = {
  'headline': '头条',
  'news': '新品发布',
  'content': '深度分析',
  'editor_insight': '编辑观察'
};

const tags = [...new Set(
  sections
    .filter(s => tagMap[s.type])
    .map(s => tagMap[s.type])
)].slice(0, 5);

// 3. 统计情报数量
const intelCount = sections.filter(s =>
  s.type === 'news' || s.type === 'content'
).length;

return [{
  json: {
    title: input.title,
    summary: input.summary,
    cover_image: coverImage,
    tags: tags.length > 0 ? tags : ['日报'],
    intel_count: intelCount
  }
}];
```

### 3. HTML 生成 (AI Chain)

**功能**：将结构化 JSON 渲染为精美的 HTML 页面

**AI 模型**：Claude Opus 4.5 (via OpenRouter)

**System Prompt**：
```
你是一位专业的前端设计师，擅长将内容转化为精美的网页。

## 设计原则
1. 内容驱动设计 - 根据日报的实际内容灵活调整布局
2. 信息层次清晰 - 通过字号、颜色、间距建立视觉层次
3. 现代简约美学 - 大量留白，避免视觉拥挤
4. 可读性优先 - 正文使用舒适的行高和字号

## 技术规范
- 使用 Tailwind CSS CDN
- Google Fonts: Noto Serif SC（标题）+ Inter（正文）
- 主色调: indigo-600 作为强调色
- 响应式设计，移动端友好
- 图片使用 lazy loading
```

**User Prompt**：
```
请将以下香水行业日报 JSON 数据转换为精美的独立 HTML 页面。

## 日报数据
{{ JSON.stringify($json, null, 2) }}

## 布局建议
- Header: 日期、标题、情报数量
- 编者按: 深色背景突出
- 情报速览: 可快速扫描的列表
- 情报详情: 卡片式布局
- 编辑观察: 趋势分析区块
- 参考来源: 分类链接列表

## 输出要求
- 直接输出完整 HTML，以 <!DOCTYPE html> 开头
- 不要使用 markdown 代码块包裹
```

### 4. 海报生成 (AI - Nano Banana)

**功能**：生成适合社交媒体分享的 Takeaway 海报

**技术方案**：使用 Google Gemini 的图像生成能力（Nano Banana）

**实现方式**：HTTP Request Tool 调用 Gemini API

```javascript
// HTTP Request 配置
{
  method: "POST",
  url: "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash-exp:generateContent",
  headers: {
    "Content-Type": "application/json"
  },
  body: {
    "contents": [{
      "parts": [{
        "text": `生成一张香水行业情报日报海报。

设计要求：
- 尺寸：1080x1350像素（Instagram竖版）
- 风格：现代简约，高端杂志感
- 配色：深紫色渐变背景，金色/白色文字
- 布局：顶部日期，中间大标题，底部3-5个要点

内容：
- 日期：${input.date}
- 标题：${input.title}
- 要点：
${sections.filter(s => s.type === 'news' || s.type === 'headline')
  .slice(0, 5)
  .map((s, i) => `  ${i+1}. ${s.heading}`)
  .join('\n')}

请生成一张视觉精美、文字清晰可读的海报图片。`
      }]
    }],
    "generationConfig": {
      "responseModalities": ["image", "text"],
      "imageDimensions": {
        "width": 1080,
        "height": 1350
      }
    }
  }
}
```

**备选方案**：通过 OpenRouter 调用支持图像生成的模型

### 5. 清理 HTML (Code)

**功能**：处理 AI 输出中的转义字符

```javascript
const rawText = $input.first().json.text;

const html = rawText
  .replace(/\\n/g, '\n')
  .replace(/\\t/g, '\t')
  .replace(/\\"/g, '"')
  .replace(/^```html\n?/, '')
  .replace(/\n?```$/, '')
  .trim();

return [{ json: { html_content: html } }];
```

### 6. 合并输出 (Code)

**功能**：将三个并行分支的输出合并为最终格式

```javascript
const htmlData = $('清理HTML').first().json;
const cardData = $('卡片生成').first().json;
const posterData = $('海报生成').first().json;
const inputData = $('输入验证').first().json;

return [{
  json: {
    // 基础信息
    date: inputData.date,
    type: inputData.type,

    // 卡片数据
    title: cardData.title,
    summary: cardData.summary,
    cover_image: cardData.cover_image,
    tags: cardData.tags,
    intel_count: cardData.intel_count,

    // HTML 内容
    html_content: htmlData.html_content,

    // 海报图片
    poster_url: posterData.poster_url || null,

    // 元数据
    created_at: new Date().toISOString()
  }
}];
```

### 7. 写入存储 (HTTP Request)

**功能**：将最终数据 POST 到后端 API

**配置**：
- Method: POST
- URL: `http://host.docker.internal:8085/api/v1/daily-briefs`
- Headers: `Content-Type: application/json`
- Body: `{{ JSON.stringify($json) }}`

## 与 MVP 的主要差异

| 方面 | MVP | 2.0 发行室 |
|------|-----|-----------|
| **输入** | Markdown 文本 | 结构化 JSON |
| **卡片生成** | AI (Haiku) 解析 | Code 直接提取 |
| **HTML生成** | AI (Opus) | AI (Opus)，保持不变 |
| **海报生成** | 无 | 新增 Nano Banana |
| **复用性** | 单体工作流 | 子工作流，可被多个上游调用 |

## 错误处理

1. **输入验证失败**：抛出明确错误，中断执行
2. **AI 生成失败**：使用 onError: continueRegularOutput，记录错误但继续
3. **海报生成失败**：poster_url 返回 null，不影响其他输出
4. **存储写入失败**：记录错误，返回失败状态

## 后续扩展

1. **多格式海报**：支持微信公众号封面（900x383）、小红书（1242x1660）等尺寸
2. **模板系统**：支持自定义 HTML 模板
3. **多渠道推送**：集成邮件、企业微信、Slack 等渠道
4. **版本管理**：支持日报修订和版本历史

## 依赖

- **Credentials**:
  - OpenRouter API (Claude 模型)
  - Google AI API (Gemini/Nano Banana)
  - HTTP Header Auth (后端 API)

- **上游工作流**:
  - sub-workflow-专题深度报道
  - sub-workflow-聚合新闻报道
