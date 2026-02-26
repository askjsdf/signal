---
name: n8n-workflow-editor
description: 通过 N8N REST API 读取、修改和管理 N8N 工作流。当用户要求查看、编辑、调试 N8N 工作流节点、连接、提示词或配置时使用此技能。支持的操作包括：获取工作流列表、读取节点配置、修改节点参数、更新提示词、查看执行日志。
allowed-tools: Bash(curl:*), Read, Write
---

# N8N 工作流编辑器

通过 REST API 与 N8N 实例进行交互，支持读取和修改工作流配置。

## 配置信息

**N8N 实例配置：**
- Base URL: `http://localhost:5678`
- API Key: 存储在环境变量或通过用户提供
- API 版本: v1

## 核心 API 端点

| 操作 | 方法 | 端点 | 说明 |
|------|------|------|------|
| 获取所有工作流 | GET | `/api/v1/workflows` | 列出所有工作流 |
| 获取单个工作流 | GET | `/api/v1/workflows/{id}` | 获取完整工作流 JSON |
| 更新工作流 | PUT | `/api/v1/workflows/{id}` | 更新整个工作流 |
| 激活工作流 | POST | `/api/v1/workflows/{id}/activate` | 激活工作流 |
| 停用工作流 | POST | `/api/v1/workflows/{id}/deactivate` | 停用工作流 |
| 获取执行记录 | GET | `/api/v1/executions` | 查看执行历史 |
| 获取执行详情 | GET | `/api/v1/executions/{id}` | 查看单次执行详情 |

## 认证方式

所有请求需要在 Header 中携带 API Key：

```bash
-H "X-N8N-API-KEY: your-api-key"
```

## 常用操作

### 1. 获取工作流列表

```bash
curl -s "http://192.168.1.29:5678/api/v1/workflows" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" | jq '.data[] | {id, name, active}'
```

### 2. 获取单个工作流完整配置

```bash
curl -s "http://192.168.1.29:5678/api/v1/workflows/{workflow_id}" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" | jq
```

### 3. 获取特定节点配置

```bash
# 获取工作流后用 jq 提取特定节点
curl -s "http://192.168.1.29:5678/api/v1/workflows/{workflow_id}" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" | jq '.nodes[] | select(.name == "节点名称")'
```

### 4. 修改工作流（重要：需要完整替换）

**N8N API 不支持部分更新**，修改流程为：

1. **获取** 完整工作流 JSON
2. **保存** 到临时文件
3. **修改** 需要更改的部分
4. **PUT** 整个工作流回去

```bash
# Step 1: 获取并保存
curl -s "http://192.168.1.29:5678/api/v1/workflows/{id}" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" > /tmp/workflow.json

# Step 2: 修改文件（使用 jq 或手动编辑）
# 例如修改某个节点的参数

# Step 3: 更新工作流
curl -X PUT "http://192.168.1.29:5678/api/v1/workflows/{id}" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" \
  -H "Content-Type: application/json" \
  -d @/tmp/workflow.json
```

### 5. 查看最近执行记录

```bash
curl -s "http://192.168.1.29:5678/api/v1/executions?limit=10" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" | jq '.data[] | {id, workflowId, status, startedAt}'
```

### 6. 查看执行详情（调试用）

```bash
curl -s "http://192.168.1.29:5678/api/v1/executions/{execution_id}" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" | jq
```

## 工作流 JSON 结构

```json
{
  "id": "workflow_id",
  "name": "工作流名称",
  "active": true,
  "nodes": [
    {
      "id": "node_uuid",
      "name": "节点名称",
      "type": "n8n-nodes-base.xxx",
      "typeVersion": 1,
      "position": [x, y],
      "parameters": {
        // 节点特定参数
      }
    }
  ],
  "connections": {
    "源节点名称": {
      "main": [
        [
          {
            "node": "目标节点名称",
            "type": "main",
            "index": 0
          }
        ]
      ]
    }
  },
  "settings": {}
}
```

## 常见节点类型

| 节点类型 | type 值 | 常用参数 |
|---------|---------|----------|
| AI Agent | `@n8n/n8n-nodes-langchain.agent` | `text`, `options` |
| OpenAI Chat | `@n8n/n8n-nodes-langchain.lmChatOpenAi` | `model`, `options` |
| Code | `n8n-nodes-base.code` | `jsCode`, `mode` |
| HTTP Request | `n8n-nodes-base.httpRequest` | `url`, `method`, `body` |
| Merge | `n8n-nodes-base.merge` | `mode` |
| Set | `n8n-nodes-base.set` | `values` |

## 修改提示词示例

AI 节点的提示词通常在 `parameters.text` 或 `parameters.options.systemMessage` 中：

```bash
# 提取 AI 节点的提示词
curl -s "http://192.168.1.29:5678/api/v1/workflows/{id}" \
  -H "X-N8N-API-KEY: $N8N_API_KEY" | \
  jq '.nodes[] | select(.type | contains("langchain")) | {name, prompt: .parameters.text, systemMessage: .parameters.options.systemMessage}'
```

## 注意事项

1. **备份优先** - 修改前先保存原始工作流 JSON
2. **完整替换** - PUT 操作会完全覆盖工作流，不支持部分更新
3. **激活状态** - 更新活跃工作流会自动重新激活
4. **节点 ID** - 每个节点有唯一 UUID，修改时不要改变
5. **连接结构** - connections 使用节点名称（不是 ID）作为键

## 调试技巧

1. **查看节点输出** - 通过执行记录查看每个节点的输入输出
2. **检查连接** - 确认 connections 中的节点名称正确匹配
3. **验证 JSON** - 更新前用 `jq .` 验证 JSON 格式正确
4. **测试执行** - 修改后手动触发一次执行验证

## 香水情报系统工作流

当前系统使用的主要工作流 ID: `SXT3gcUzpDPHrvYN`

关键节点：
- `ai日报编辑` - 主要的 AI 编辑节点
- `ai生成HTML` - 生成 HTML 报告
- `ai生成卡片` - 生成卡片摘要
- `清理HTML` - HTML 后处理
- `合并数据` - 合并分支数据
- `HTTP Request` - 推送到 Fusion API
