# AI 卡片 JSON 生成器提示词

## 节点信息

**节点名称**: AI 生成卡片 JSON
**节点类型**: Basic LLM Chain
**模型**: Claude 3.5 Haiku (via OpenRouter) - 简单任务，成本优先
**输入**: AI 编辑生成的 Markdown 日报（与 HTML 生成并行）

---

## User Message

```
请根据以下香水行业日报内容，生成一个用于列表页展示的卡片摘要。

## 日报内容

{{ $json.text }}

## 配图列表

{{ $json.reports ? $json.reports.filter(r => r.image).map(r => r.image).join('\n') : '无配图' }}

## 输出要求

请严格按以下 JSON 格式输出，只输出 JSON，不要其他内容：

{
  "title": "日报标题（15-25字，概括今日核心主题）",
  "summary": "摘要内容（80-120字，提炼今日最重要的2-3个信息点）",
  "cover_image": "封面图URL（从配图列表中选择最适合的一张，如果没有配图则为null）",
  "tags": ["标签1", "标签2", "标签3"],
  "highlights": {
    "intel_count": 10,
    "key_metric": "关键数据（如价格区间、品牌数量等）"
  }
}
```

---

## System Message

```
你是一位资深内容编辑，擅长提炼文章精华。

## 标题撰写原则

- 突出今日最有新闻价值的信息
- 可以使用数字增加吸引力（如"三大品牌同日发新"）
- 避免泛泛而谈（如"今日香水行业动态"）
- 参考示例：
  - "Dior携手Kurkdjian重新定义皮革香，三大奢侈品牌新年首发"
  - "年度榜单揭示'积极乐观主义'，经典IP系列化成主流"
  - "高端香水价格战升级：€23到$465的全谱系覆盖"

## 摘要撰写原则

- 信息密度高，每句话都有实质内容
- 突出品牌、调香师、价格等关键信息
- 建立今日情报之间的关联性
- 结尾可以点出趋势信号或关注点

## 封面图选择原则

- 优先选择产品图（香水瓶、包装）
- 其次选择品牌活动/人物图
- 避免选择 logo、banner 等装饰图
- 如果配图列表为空或都不合适，返回 null

## 标签选择原则

- 3-5个标签
- 可以是品牌名（如 "Dior", "Gucci"）
- 可以是趋势关键词（如 "新品发布", "年度榜单"）
- 可以是香型（如 "皮革调", "花香"）

## JSON 格式要求

- 必须是合法的 JSON
- 字符串使用双引号
- 如果 cover_image 为空，使用 null 而不是空字符串
- 不要添加注释
```

---

## 输出示例

```json
{
  "title": "三大奢侈品牌新年首发，Kurkdjian重新定义皮革美学",
  "summary": "Dior、Gucci、D&G不约而同推出高端香氛新品。Francis Kurkdjian为Dior打造的Cuir Saddle以"第二层肌肤"理念颠覆传统皮革香认知，定价$220-$465。年度榜单揭示"积极乐观主义"成为调香新趋势，小众品牌通过实验性调香构建差异化壁垒。",
  "cover_image": "https://nstperfume.com/wp-content/uploads/2025/12/dior-cuir-saddle.jpg",
  "tags": ["Dior", "Gucci", "新品发布", "皮革调", "年度榜单"],
  "highlights": {
    "intel_count": 10,
    "key_metric": "€23-$465 价格全覆盖"
  }
}
```

---

## N8N 配置说明

### 工作流位置

```
汇总研究结果 → AI编辑生成日报 ─┬─→ AI生成HTML → 清理HTML
                              │
                              └─→ AI生成卡片JSON → 解析JSON
                                                      ↓
                                            合并数据 → 推送到Fusion
```

### 后续处理 Code 节点

解析 JSON 并合并数据：

```javascript
const cardText = $('AI生成卡片JSON').first().json.text;
const htmlContent = $('清理HTML').first().json.html_content;
const editorReport = $('AI编辑生成日报').first().json;

// 解析卡片 JSON
let card;
try {
  let jsonStr = cardText;
  if (cardText.includes('```json')) {
    jsonStr = cardText.match(/```json\s*([\s\S]*?)\s*```/)?.[1] || cardText;
  } else if (cardText.includes('```')) {
    jsonStr = cardText.match(/```\s*([\s\S]*?)\s*```/)?.[1] || cardText;
  }
  card = JSON.parse(jsonStr.trim());
} catch (e) {
  // 解析失败时使用默认值
  card = {
    title: `香水行业日报 ${editorReport.date}`,
    summary: '今日香水行业情报汇总',
    cover_image: null,
    tags: ['日报'],
    highlights: {
      intel_count: editorReport.total_reports || 0,
      key_metric: ''
    }
  };
}

return [{
  json: {
    date: editorReport.date,
    card: card,
    html_content: htmlContent,
    item_count: editorReport.total_reports || card.highlights.intel_count
  }
}];
```

---

## 最终输出数据结构

推送到 Fusion 的数据格式：

```json
{
  "date": "2026-01-04",
  "card": {
    "title": "三大奢侈品牌新年首发...",
    "summary": "Dior、Gucci、D&G不约而同...",
    "cover_image": "https://...",
    "tags": ["Dior", "Gucci", "新品发布"],
    "highlights": {
      "intel_count": 10,
      "key_metric": "€23-$465"
    }
  },
  "html_content": "<!DOCTYPE html>...",
  "item_count": 10
}
```
