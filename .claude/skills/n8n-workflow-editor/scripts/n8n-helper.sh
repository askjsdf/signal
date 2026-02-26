#!/bin/bash
# N8N API Helper Script
# Usage: ./n8n-helper.sh <command> [args]

# Configuration
N8N_BASE_URL="${N8N_BASE_URL:-http://localhost:5678}"
N8N_API_KEY="${N8N_API_KEY:-eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJmZWEyOTAzNi1jN2U5LTQzMDAtODUwNy1jNWU2ZjhkMzg0NDQiLCJpc3MiOiJuOG4iLCJhdWQiOiJwdWJsaWMtYXBpIiwiaWF0IjoxNzY3NjYzODgxLCJleHAiOjE3NzAxODEyMDB9.R8T2Y5T1H31KP1QO9-2nZh1i9M2YLxLiX52FFTveObg}"

# Check API key
check_api_key() {
  if [ -z "$N8N_API_KEY" ]; then
    echo "Error: N8N_API_KEY environment variable not set"
    echo "Usage: export N8N_API_KEY='your-api-key'"
    exit 1
  fi
}

# List all workflows
list_workflows() {
  check_api_key
  curl -s "$N8N_BASE_URL/api/v1/workflows" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | \
    jq -r '.data[] | "\(.id)\t\(.active)\t\(.name)"' | \
    column -t -s $'\t'
}

# Get workflow by ID
get_workflow() {
  check_api_key
  local id="$1"
  if [ -z "$id" ]; then
    echo "Usage: $0 get <workflow_id>"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | jq
}

# Get specific node from workflow
get_node() {
  check_api_key
  local workflow_id="$1"
  local node_name="$2"
  if [ -z "$workflow_id" ] || [ -z "$node_name" ]; then
    echo "Usage: $0 node <workflow_id> <node_name>"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/workflows/$workflow_id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | \
    jq --arg name "$node_name" '.nodes[] | select(.name == $name)'
}

# List nodes in workflow
list_nodes() {
  check_api_key
  local id="$1"
  if [ -z "$id" ]; then
    echo "Usage: $0 nodes <workflow_id>"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | \
    jq -r '.nodes[] | "\(.name)\t\(.type)"' | \
    column -t -s $'\t'
}

# Get connections in workflow
get_connections() {
  check_api_key
  local id="$1"
  if [ -z "$id" ]; then
    echo "Usage: $0 connections <workflow_id>"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | \
    jq '.connections'
}

# Backup workflow to file
backup_workflow() {
  check_api_key
  local id="$1"
  local output="${2:-workflow_$id.json}"
  if [ -z "$id" ]; then
    echo "Usage: $0 backup <workflow_id> [output_file]"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" > "$output"
  echo "Workflow backed up to: $output"
}

# Update workflow from file
update_workflow() {
  check_api_key
  local id="$1"
  local input="$2"
  if [ -z "$id" ] || [ -z "$input" ]; then
    echo "Usage: $0 update <workflow_id> <json_file>"
    exit 1
  fi
  if [ ! -f "$input" ]; then
    echo "Error: File not found: $input"
    exit 1
  fi
  curl -s -X PUT "$N8N_BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" \
    -H "Content-Type: application/json" \
    -d @"$input" | jq
}

# Get recent executions
get_executions() {
  check_api_key
  local workflow_id="$1"
  local limit="${2:-10}"
  local url="$N8N_BASE_URL/api/v1/executions?limit=$limit"
  if [ -n "$workflow_id" ]; then
    url="$url&workflowId=$workflow_id"
  fi
  curl -s "$url" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | \
    jq -r '.data[] | "\(.id)\t\(.status)\t\(.startedAt)\t\(.workflowId)"' | \
    column -t -s $'\t'
}

# Get execution details
get_execution() {
  check_api_key
  local id="$1"
  if [ -z "$id" ]; then
    echo "Usage: $0 execution <execution_id>"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/executions/$id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | jq
}

# Get node output from execution
get_node_output() {
  check_api_key
  local execution_id="$1"
  local node_name="$2"
  if [ -z "$execution_id" ] || [ -z "$node_name" ]; then
    echo "Usage: $0 output <execution_id> <node_name>"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/executions/$execution_id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | \
    jq --arg name "$node_name" '.data.resultData.runData[$name]'
}

# Activate workflow
activate_workflow() {
  check_api_key
  local id="$1"
  if [ -z "$id" ]; then
    echo "Usage: $0 activate <workflow_id>"
    exit 1
  fi
  curl -s -X POST "$N8N_BASE_URL/api/v1/workflows/$id/activate" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | jq
}

# Deactivate workflow
deactivate_workflow() {
  check_api_key
  local id="$1"
  if [ -z "$id" ]; then
    echo "Usage: $0 deactivate <workflow_id>"
    exit 1
  fi
  curl -s -X POST "$N8N_BASE_URL/api/v1/workflows/$id/deactivate" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | jq
}

# Extract prompts from AI nodes
get_prompts() {
  check_api_key
  local id="$1"
  if [ -z "$id" ]; then
    echo "Usage: $0 prompts <workflow_id>"
    exit 1
  fi
  curl -s "$N8N_BASE_URL/api/v1/workflows/$id" \
    -H "X-N8N-API-KEY: $N8N_API_KEY" | \
    jq '.nodes[] | select(.type | contains("langchain") or contains("openai")) | {name: .name, type: .type, text: .parameters.text, systemMessage: .parameters.options.systemMessage}'
}

# Show help
show_help() {
  echo "N8N API Helper Script"
  echo ""
  echo "Usage: $0 <command> [args]"
  echo ""
  echo "Commands:"
  echo "  list                          List all workflows"
  echo "  get <id>                      Get workflow by ID"
  echo "  nodes <id>                    List nodes in workflow"
  echo "  node <id> <name>              Get specific node"
  echo "  connections <id>              Get workflow connections"
  echo "  prompts <id>                  Extract AI prompts from workflow"
  echo "  backup <id> [file]            Backup workflow to file"
  echo "  update <id> <file>            Update workflow from file"
  echo "  activate <id>                 Activate workflow"
  echo "  deactivate <id>               Deactivate workflow"
  echo "  executions [id] [limit]       List recent executions"
  echo "  execution <id>                Get execution details"
  echo "  output <exec_id> <node>       Get node output from execution"
  echo ""
  echo "Environment variables:"
  echo "  N8N_BASE_URL   Base URL (default: http://192.168.1.29:5678)"
  echo "  N8N_API_KEY    API key (required)"
}

# Main
case "$1" in
  list)
    list_workflows
    ;;
  get)
    get_workflow "$2"
    ;;
  nodes)
    list_nodes "$2"
    ;;
  node)
    get_node "$2" "$3"
    ;;
  connections)
    get_connections "$2"
    ;;
  prompts)
    get_prompts "$2"
    ;;
  backup)
    backup_workflow "$2" "$3"
    ;;
  update)
    update_workflow "$2" "$3"
    ;;
  activate)
    activate_workflow "$2"
    ;;
  deactivate)
    deactivate_workflow "$2"
    ;;
  executions)
    get_executions "$2" "$3"
    ;;
  execution)
    get_execution "$2"
    ;;
  output)
    get_node_output "$2" "$3"
    ;;
  help|--help|-h)
    show_help
    ;;
  *)
    show_help
    exit 1
    ;;
esac
