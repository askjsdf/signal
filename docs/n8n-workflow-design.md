# N8N AI 每日简报工作流设计文档

## 概述

本文档记录了 UTOO 香水行业情报系统中，使用 N8N 自动生成 AI 每日简报的工作流设计。

## 架构图

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│ Schedule Trigger│────▶│  HTTP Request   │────▶│ Basic LLM Chain │
│   (每日定时)     │     │  (获取列表)      │     │   (AI筛选)      │
└─────────────────┘     └─────────────────┘     └─────────────────┘
                                                        │
                                                        ▼
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│ Basic LLM Chain │◀────│  HTTP Request1  │◀────│      Code       │
│   (生成简报)     │     │  (批量获取详情)  │     │   (解析ID)      │
└─────────────────┘     └─────────────────┘     └─────────────────┘
        │
        ▼
┌─────────────────┐
│  OpenRouter     │
│  Chat Model     │
│ (Claude 3.5     │
│   Haiku)        │
└─────────────────┘
```

## 节点配置详情

### 1. Schedule Trigger（定时触发）

- **触发时间**: 每天 00:00（可调整）
- **用途**: 定时启动工作流

### 2. HTTP Request（获取新闻列表）

- **Method**: GET
- **URL**: `http://host.docker.internal:8085/api/v1/items?page=1&pageSize=100`
- **Authentication**: Header Auth
  - **Name**: `Authorization`
  - **Value**: `Bearer utoo-n8n-secret-token-2026`

**说明**: 获取最近的100条新闻，返回标题和基本信息（不含正文内容）

### 3. Basic LLM Chain（AI 标题筛选）

- **Source for Prompt**: Define below
- **Model**: OpenRouter Chat Model (Claude 3.5 Haiku)

**Prompt（Expression 模式）**:
```
你是香水行业情报分析师。请分析以下RSS订阅条目的标题，筛选出对香水行业从业者有价值的信息。

筛选标准：
- 新品发布、品牌动态、市场趋势
- 原料、供应链相关新闻
- 行业收购、合作、投资
- 重要人物访谈、行业报告
- 排除：普通产品评测、个人博客分享、赠品活动、无关内容

输入数据：
{{ JSON.stringify($json.items.map(item => ({id: item.id, title: item.title, feed: item.feed.name}))) }}

请返回JSON格式，只包含值得深入阅读的条目ID：
{"selected_ids": [id1, id2, id3, ...], "reason": "简要说明筛选逻辑"}
```

### 4. Code（解析筛选结果）

- **Language**: JavaScript
- **Mode**: Run Once for All Items

**代码**:
```javascript
// 解析 AI 返回的 JSON，提取 selected_ids
const text = $input.first().json.text;

// 从 markdown code block 中提取 JSON
let jsonStr = text;
if (text.includes('```json')) {
  jsonStr = text.match(/```json\s*([\s\S]*?)\s*```/)?.[1] || text;
} else if (text.includes('```')) {
  jsonStr = text.match(/```\s*([\s\S]*?)\s*```/)?.[1] || text;
}

const result = JSON.parse(jsonStr.trim());
const ids = result.selected_ids.join(',');

return [{
  json: {
    ids: ids,
    count: result.selected_ids.length,
    reason: result.reason
  }
}];
```

### 5. HTTP Request1（批量获取详情）

- **Method**: GET
- **URL**: `http://host.docker.internal:8085/api/v1/items/batch?ids={{ $json.ids }}`
- **Send Headers**: 开启
  - **Name**: `Authorization`
  - **Value**: `Bearer utoo-n8n-secret-token-2026`

**说明**: 使用批量获取 API，获取筛选后文章的完整内容

### 6. Basic LLM Chain1（生成简报）

- **Source for Prompt**: Define below
- **Model**: OpenRouter Chat Model (Claude 3.5 Haiku)

**Prompt（Expression 模式）**:
```
你是香水行业情报分析师，请根据以下新闻生成一份简洁的每日情报简报。

新闻数据：
{{ JSON.stringify($json.items.map(item => ({title: item.title, content: item.content, link: item.link, source: item.feed.name}))) }}

请按以下格式输出简报：

# 香水行业每日简报

## 新品发布
（列出新香水发布信息，包含品牌、产品名、简要描述）

## 品牌动态
（如有品牌相关新闻）

## 值得关注
（特别值得注意的信息或趋势）

要求：
- 用中文输出
- 每条新闻一句话总结
- 包含原文链接
- 简洁专业
```

### 7. OpenRouter Chat Model

- **Credential**: OpenRouter account（需配置 API Key）
- **Model**: `anthropic/claude-haiku-4.5`

## API 配置

### Fusion 后端配置

在 `.env` 文件中添加：
```env
# API Token for external services (N8N, etc.)
API_TOKEN="utoo-n8n-secret-token-2026"
```

### 新增的 API 端点

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/v1/items` | GET | 获取新闻列表（Token 认证） |
| `/api/v1/items/batch` | GET | 批量获取新闻详情（Token 认证） |
| `/api/v1/items/:id` | GET | 获取单条新闻详情（Token 认证） |

## N8N 部署

### Docker Compose 配置

文件位置: `/Volumes/SD2/香水行业情报系统/n8n/docker-compose.yml`

```yaml
version: '3.8'
services:
  n8n:
    image: n8nio/n8n:latest
    container_name: n8n
    restart: unless-stopped
    ports:
      - "5678:5678"
    environment:
      - N8N_BASIC_AUTH_ACTIVE=true
      - N8N_BASIC_AUTH_USER=admin
      - N8N_BASIC_AUTH_PASSWORD=utoo2026
      - GENERIC_TIMEZONE=Asia/Shanghai
      - TZ=Asia/Shanghai
    volumes:
      - n8n_data:/home/node/.n8n
    extra_hosts:
      - "host.docker.internal:host-gateway"

volumes:
  n8n_data:
```

### 启动命令

```bash
cd /Volumes/SD2/香水行业情报系统/n8n
docker-compose up -d
```

### 访问地址

- N8N: http://localhost:5678
- 用户名: admin
- 密码: utoo2026

## 工作流执行结果示例

### AI 筛选结果
```json
{
  "selected_ids": [794, 796, 797, 540, 538, 321, 324, 325, 327, 146, 151, 153],
  "reason": "筛选标准：这些条目均为主流香水品牌的新品发布信息..."
}
```

### 生成的简报示例

```markdown
# 香水行业每日简报

## 新品发布

1. **Prada** - Infusion de Santal Chai（檀香柴香调）- 2025年1月推出
2. **Armani Privé** - Orange Méditerranée & Oud Nacre（地中海橙香 & 珍珠沉香）
3. **Christian Dior** - Addict三款Glow系列（Peachy/Purple/Rosy Glow）
4. **Gucci** - Lignum Idealis & Ylang Ambrato
5. **Dolce & Gabbana** - The One Intense
...

## 值得关注

- 多个经典香水系列（Dior Addict、Mugler Alien、Victoria's Secret Very Sexy）集中推出侧翼产品
- Dolce & Gabbana（The One 20周年）和 Fragonard（品牌100周年）通过标志性水释放纪念版传承
...
```

## 后续开发计划

### 简报存储模块

1. **数据模型**
```go
type Report struct {
    ID        uint
    Title     string     // 简报标题
    Content   string     // Markdown 内容
    Date      time.Time  // 简报日期
    ItemCount int        // 包含的新闻条数
    CreatedAt time.Time
}
```

2. **新增 API**
- `POST /api/v1/reports` - N8N 调用，创建简报
- `GET /api/reports` - 前端调用，获取简报列表
- `GET /api/reports/latest` - 前端调用，获取最新简报

3. **前端页面**
- 侧边栏添加 "AI 每日简报" 入口
- 简报列表页（按日期排列）
- 简报详情页（渲染 Markdown）

## 注意事项

1. **Token 安全**: API Token 应妥善保管，不要提交到公开仓库
2. **网络配置**: N8N 在 Docker 中运行，需要使用 `host.docker.internal` 访问宿主机服务
3. **RSS 内容限制**: 部分 RSS 源只提供摘要，不包含完整文章内容
4. **AI 成本**: Claude 3.5 Haiku 成本较低，适合大量标题筛选任务

## 更新日志

- 2026-01-03: 初始版本，完成工作流搭建和测试
