# N8N API 详细参考

## API 响应格式

### 成功响应

```json
{
  "data": { ... }
}
```

### 错误响应

```json
{
  "code": 404,
  "message": "The requested workflow was not found"
}
```

## 完整 API 端点列表

### 工作流管理

```
GET    /api/v1/workflows                    # 获取所有工作流
GET    /api/v1/workflows/{id}               # 获取单个工作流
POST   /api/v1/workflows                    # 创建新工作流
PUT    /api/v1/workflows/{id}               # 更新工作流（完整替换）
DELETE /api/v1/workflows/{id}               # 删除工作流
POST   /api/v1/workflows/{id}/activate      # 激活工作流
POST   /api/v1/workflows/{id}/deactivate    # 停用工作流
```

### 执行管理

```
GET    /api/v1/executions                   # 获取执行列表
GET    /api/v1/executions/{id}              # 获取执行详情
DELETE /api/v1/executions/{id}              # 删除执行记录
```

### 凭证管理

```
GET    /api/v1/credentials                  # 获取凭证列表
POST   /api/v1/credentials                  # 创建凭证
DELETE /api/v1/credentials/{id}             # 删除凭证
```

## 查询参数

### 工作流列表

| 参数 | 类型 | 说明 |
|------|------|------|
| `active` | boolean | 仅返回活跃/非活跃工作流 |
| `tags` | string | 按标签过滤（逗号分隔） |
| `limit` | number | 返回数量限制 |
| `cursor` | string | 分页游标 |

### 执行列表

| 参数 | 类型 | 说明 |
|------|------|------|
| `workflowId` | string | 按工作流 ID 过滤 |
| `status` | string | 按状态过滤：success, error, waiting |
| `limit` | number | 返回数量限制 |

## 节点参数详解

### AI Agent 节点

```json
{
  "type": "@n8n/n8n-nodes-langchain.agent",
  "parameters": {
    "text": "={{ $json.input }}",
    "options": {
      "systemMessage": "你是一个专业的助手...",
      "returnIntermediateSteps": false
    }
  }
}
```

### OpenAI Chat Model 节点

```json
{
  "type": "@n8n/n8n-nodes-langchain.lmChatOpenAi",
  "parameters": {
    "model": "gpt-4o",
    "options": {
      "temperature": 0.7,
      "maxTokens": 4096
    }
  }
}
```

### Code 节点

```json
{
  "type": "n8n-nodes-base.code",
  "parameters": {
    "mode": "runOnceForAllItems",
    "jsCode": "// JavaScript 代码\nreturn items;"
  }
}
```

### HTTP Request 节点

```json
{
  "type": "n8n-nodes-base.httpRequest",
  "parameters": {
    "url": "https://api.example.com/endpoint",
    "method": "POST",
    "sendBody": true,
    "bodyParameters": {
      "parameters": [
        { "name": "key", "value": "={{ $json.value }}" }
      ]
    },
    "options": {
      "timeout": 30000
    }
  }
}
```

### Merge 节点

```json
{
  "type": "n8n-nodes-base.merge",
  "parameters": {
    "mode": "append"  // 可选: append, combine, chooseBranch, multiplex
  }
}
```

## 表达式语法

N8N 使用 `={{ }}` 包裹表达式：

```javascript
// 引用当前项的 JSON 数据
={{ $json.fieldName }}

// 引用其他节点的输出
={{ $('节点名称').first().json.fieldName }}

// 使用 JavaScript
={{ $json.items.map(i => i.name).join(', ') }}

// 条件表达式
={{ $json.status === 'success' ? '成功' : '失败' }}
```

## 连接结构详解

```json
{
  "connections": {
    "Start": {
      "main": [
        [
          {
            "node": "HTTP Request",
            "type": "main",
            "index": 0
          }
        ]
      ]
    },
    "HTTP Request": {
      "main": [
        [
          { "node": "Branch A", "type": "main", "index": 0 },
          { "node": "Branch B", "type": "main", "index": 0 }
        ]
      ]
    }
  }
}
```

- `main` - 主输出端口
- 数组第一层 `[[]]` - 输出端口索引（0 = 第一个输出）
- 数组第二层 `[]` - 连接到的目标节点列表
- `index` - 目标节点的输入端口索引

## 常见错误处理

### 401 Unauthorized

API Key 无效或缺失：
```bash
-H "X-N8N-API-KEY: your-valid-key"
```

### 404 Not Found

工作流或执行 ID 不存在，检查 ID 是否正确。

### 400 Bad Request

JSON 格式错误，使用 `jq .` 验证：
```bash
cat workflow.json | jq .
```

### 409 Conflict

工作流名称冲突或资源冲突。

## 实用 jq 查询

```bash
# 列出所有节点名称和类型
jq '.nodes[] | {name, type}'

# 查找包含特定关键词的节点
jq '.nodes[] | select(.name | contains("AI"))'

# 提取所有连接关系
jq '.connections | to_entries[] | {from: .key, to: .value.main[][].node}'

# 查找特定类型的节点
jq '.nodes[] | select(.type | contains("langchain"))'

# 提取 Code 节点的代码
jq '.nodes[] | select(.type == "n8n-nodes-base.code") | {name, code: .parameters.jsCode}'
```

## 批量操作脚本

### 备份所有工作流

```bash
#!/bin/bash
API_KEY="your-api-key"
BASE_URL="http://192.168.1.29:5678"
BACKUP_DIR="./n8n-backups/$(date +%Y%m%d)"

mkdir -p "$BACKUP_DIR"

# 获取所有工作流 ID
workflow_ids=$(curl -s "$BASE_URL/api/v1/workflows" \
  -H "X-N8N-API-KEY: $API_KEY" | jq -r '.data[].id')

for id in $workflow_ids; do
  curl -s "$BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $API_KEY" > "$BACKUP_DIR/$id.json"
  echo "Backed up workflow: $id"
done
```

### 搜索包含特定文本的节点

```bash
#!/bin/bash
API_KEY="your-api-key"
BASE_URL="http://192.168.1.29:5678"
SEARCH_TEXT="$1"

workflow_ids=$(curl -s "$BASE_URL/api/v1/workflows" \
  -H "X-N8N-API-KEY: $API_KEY" | jq -r '.data[].id')

for id in $workflow_ids; do
  result=$(curl -s "$BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $API_KEY" | \
    jq --arg text "$SEARCH_TEXT" '.nodes[] | select(. | tostring | contains($text)) | .name')

  if [ -n "$result" ]; then
    echo "Found in workflow $id:"
    echo "$result"
  fi
done
```
