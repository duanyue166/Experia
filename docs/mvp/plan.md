# Experia MVP 实施方案

## —— AI-native 科研工作流构建平台

---

# 1. 项目目标

## 1.1 项目定位

Experia 是一个面向科研数据处理与分析场景的 AI-native 可视化工作流平台。

系统通过节点图（Dataflow Graph）组织科研实验流程，将：

- 数据读取
- 数据清洗
- 数据分析
- 模型训练
- 可视化生成
- 外部程序调用

统一抽象为可组合的数据处理节点。

用户既可以：

- 手动构建工作流
- 编辑节点参数

也可以：

- 使用自然语言生成工作流
- 由 AI 自动构建流程结构

最终实现：

> 科研流程结构化、可视化、可维护、可复现。

---

# 2. MVP 阶段目标

MVP 阶段的目标不是构建完整平台，而是验证以下核心命题：

# 核心验证目标

## 目标 1：自然语言 → 工作流图 是否成立

验证：

- AI 能否根据科研任务描述生成合理 DAG
- 用户是否能够理解 AI 生成结果
- 用户是否能够继续编辑 AI 生成流程

---

## 目标 2：节点图是否能够替代隐式代码流程

验证：

- 科研流程是否可以通过 DAG 清晰表达
- 用户是否更容易理解复杂分析步骤
- DAG 是否比 Notebook 更具可维护性

---

## 目标 3：AI + Workflow 是否具备实际价值

验证：

- AI workflow 是否优于直接生成代码
- 节点图是否降低 AI 代码不可维护问题
- AI 是否能作为 workflow 构建辅助工具

---

# 3. MVP 范围控制

MVP 阶段严格控制功能范围。

## 不实现内容

以下内容明确不属于 MVP：

- 分布式执行
- 云平台
- Kubernetes
- 多用户协作
- Docker 编排
- Notebook 系统
- 插件市场
- 节点社区
- 自动调参
- 自动 Agent Debug
- 自主实验 Agent
- 高性能调度
- 实时协同编辑

---

# 4. 系统总体架构

系统整体采用：

# “表示层（Workflow）与执行层（Execution）解耦” 架构

---

## 总体结构

```text
┌──────────────────────┐
│ Natural Language UI  │
└──────────┬───────────┘
           │
           ▼
┌──────────────────────┐
│ AI Workflow Builder  │
└──────────┬───────────┘
           │
           ▼
┌──────────────────────┐
│ Workflow IR (DAG)    │
└──────────┬───────────┘
           │
 ┌─────────┴─────────┐
 ▼                   ▼
┌──────────┐   ┌────────────┐
│ Graph UI │   │ Backend    │
└──────────┘   └────────────┘
                      │
                      ▼
             ┌────────────────┐
             │ External Tools │
             │ Command Runner │
             └────────────────┘
```

---

# 5. 系统核心模块

---

# 5.1 Workflow IR（核心）

## 定位

Workflow IR 是整个系统的核心数据结构。

它负责：

- 描述节点
- 描述边
- 描述参数
- 描述依赖关系
- 描述执行状态

系统中的：

- AI
- UI
- Executor

全部围绕 IR 工作。

---

## MVP 设计原则

IR 必须：

- 结构清晰
- 可序列化
- 可扩展
- 与 UI 解耦
- 与执行器解耦

---

## 推荐结构

```json
{
  "nodes": [],
  "edges": [],
  "metadata": {}
}
```

---

## Node 基础结构

```json
{
  "id": "node_001",
  "type": "command",
  "inputs": [],
  "outputs": [],
  "params": {},
  "position": {}
}
```

---

# 5.2 Graph Editor（节点编辑器）

## 定位

Graph Editor 是系统的核心交互层。

用于：

- 展示 workflow
- 编辑节点
- 连接数据流
- 查看执行状态

---

## 技术方向

### 前端框架

- React
- TypeScript

### 节点系统

- React Flow

---

## MVP 支持功能

### 节点操作

- 创建节点
- 删除节点
- 连线
- 拖拽
- 编辑参数

---

### Workflow 操作

- 保存 workflow
- 加载 workflow

---

### 执行可视化

- 节点状态
- 执行中
- 执行成功
- 执行失败

---

# 5.3 Workflow Executor（执行器）

## 定位

负责：

- 解析 DAG
- 调度执行
- 管理节点状态
- 启动外部进程
- 收集 stdout / stderr
- 管理输入输出文件

---

## MVP 原则

Executor 不负责复杂 orchestration，也不绑定任何具体科研语言或运行时。

只验证：

> Workflow 是否能够通过统一的进程模型真正运行。

---

## MVP 支持

### DAG 拓扑排序

### 进程启动与回收

### CLI command node

### 任意可执行程序节点

---

## 输入输出模式

MVP 阶段：

# 使用文件作为节点数据接口

例如：

```text
data.csv
↓
cleaner --input data.csv --output clean.csv
↓
clean.csv
```

---

# 5.4 AI Workflow Builder（AI-native 核心）

## 定位

负责：

# 自然语言 → Workflow IR

---

## MVP 原则

AI 不直接生成代码。

AI 只生成：

- 节点
- 参数
- 数据流结构

---

## 输入示例

```text
读取CSV文件
进行标准化
PCA降维
绘制二维散点图
```

---

## 输出示例

```json
{
  "nodes": [...],
  "edges": [...]
}
```

---

## 技术路线

### LLM API

- OpenAI
- Claude

---

## 推荐模式

### Structured Output / Function Calling

避免：

- 自由文本生成
- 不稳定 JSON

---

# 5.5 Node System（节点系统）

## 定位

节点系统是 workflow 的基本构件。

---

## MVP 节点类型

### 数据节点

- CSV Reader

---

### 数据处理节点

- Filter
- Normalize
- PCA

---

### 可视化节点

- Scatter Plot

---

### 通用执行节点

- Command
- Shell Command
- Executable

---

## Node 定义原则

节点必须：

- 输入输出明确
- 参数结构明确
- 可独立执行

---

# 6. 技术路线

---

# 6.1 前端

| 模块       | 技术        |
| ---------- | ----------- |
| UI         | React       |
| 语言       | TypeScript  |
| 节点编辑器 | React Flow  |
| 样式       | TailwindCSS |
| 状态管理   | Zustand     |

---

# 6.2 后端

| 模块     | 技术                               |
| -------- | ---------------------------------- |
| API      | Go（HTTP API / REST）              |
| 执行器   | Go（os/exec / process management） |
| 任务调度 | Go（goroutine / channel / timer）  |

---

# 6.3 数据存储

MVP：

- SQLite

存储：

- workflow
- execution history
- node metadata

---

# 6.4 AI

| 模块     | 技术              |
| -------- | ----------------- |
| LLM API  | OpenAI / Claude   |
| 输出模式 | Structured Output |

---

# 7. 推荐开发阶段

---

# Phase 1：Workflow IR

## 目标

定义：

- Node Schema
- Edge Schema
- Workflow Schema

这是整个系统最重要的阶段。

---

# Phase 2：Graph Editor

## 目标

完成：

- 节点编辑
- 连线
- workflow 保存

验证：

> DAG UI 是否可用。

---

# Phase 3：Executor

## 目标

实现：

- DAG 执行
- 进程调度
- 基础日志

验证：

> workflow 是否真正可运行。

---

# Phase 4：AI Workflow Builder

## 目标

实现：

- 自然语言 → DAG

验证：

> AI-native workflow 是否成立。

---

# Phase 5：Workflow Polish

## 目标

增加：

- 执行状态
- workflow history
- workflow import/export

---

# 8. MVP 成功标准

MVP 成功不以功能数量衡量。

而以：

# 是否证明以下命题成立

---

## 成功标准 1

用户能够通过自然语言生成 workflow。

---

## 成功标准 2

用户能够理解 AI 生成流程。

---

## 成功标准 3

用户能够编辑 AI 生成流程。

---

## 成功标准 4

workflow 能够稳定执行。

---

## 成功标准 5

workflow 比 Notebook 更清晰。

---

# 9. 后续扩展方向（非 MVP）

后续可扩展：

- Subgraph
- Macro Node
- Docker Node
- Remote Execution
- Workflow Versioning
- Workflow Diff
- AI Debugging
- AI Workflow Optimization
- Plugin Marketplace
- Workflow Collaboration
- Experiment Provenance
- Agent-based Experimentation

---

# 10. MVP 落地补充说明

当前仓库仅包含文档与一个极简 Go 测试程序，说明项目尚未进入工程化实现阶段。因此，在正式编码前，需要先把 MVP 的“可交付边界”补齐，否则容易在实现时反复返工。

---

## 10.1 MVP 交付物定义

MVP 最终应至少交付以下内容：

- 一个可运行的前端工作台
- 一个可保存/加载的 Workflow IR 数据模型
- 一个最小可用的 Graph Editor
- 一个可执行的 DAG Executor 原型
- 一个自然语言生成 Workflow 的 AI 接口原型
- 一套最小的示例节点（CSV Reader / Transform / Plot / Command）
- 一份可验证的端到端演示流程

---

## 10.2 需要提前补齐的关键细节

### A. Workflow IR 约束

在实现前需要明确：

- 节点、边、参数的 JSON Schema
- 节点输入输出端口的命名规则
- 节点参数的类型系统
- 节点状态枚举
- Workflow 版本字段与兼容策略

### B. 节点执行约束

在实现前需要明确：

- 节点的输入输出全部基于文件路径
- Command 节点的命令行参数模板规则
- 执行时工作目录与临时目录规范
- stdout / stderr / exit code 的记录方式
- 失败节点是否允许重试

### C. 前端交互约束

在实现前需要明确：

- Graph Editor 采用何种状态管理方式
- workflow 的保存、导入、导出格式
- 节点参数编辑器的交互模型
- 执行状态如何映射到节点 UI
- AI 生成结果如何差异化展示

### D. AI 生成约束

在实现前需要明确：

- AI 输入提示词模板
- AI 输出必须遵循的结构化 schema
- 不合法 DAG 的自动修复策略
- 节点类型白名单
- 生成结果是否允许人工二次修正后再运行

---

## 10.3 推荐的实现顺序

建议按以下顺序推进：

1. 定义 Workflow IR Schema
2. 建立前后端基础工程骨架
3. 实现 Workflow 存储与加载
4. 实现 Graph Editor 最小编辑能力
5. 实现 Executor 的 DAG 调度与命令执行
6. 接入 AI 生成 Workflow 的结构化输出
7. 补齐运行日志、状态展示与导入导出
8. 构建一个完整的演示用 workflow 场景

---

## 10.4 MVP 验收标准细化

MVP 验收不只看“能不能跑”，还要看“能不能证明命题成立”。建议增加以下验收项：

- 用户能通过自然语言生成一个合法 workflow
- 用户能在图上修改节点并重新保存
- 用户能成功执行至少一个包含 3 个以上节点的 DAG
- 用户能查看每个节点的执行状态与日志
- 用户能导入导出 workflow JSON
- 用户能理解 AI 生成图与手工图之间的差异

---

## 10.5 当前仓库的现实起点

由于当前仓库尚未形成完整前端/后端结构，建议先完成“项目骨架期”而不是直接进入功能开发：

- 确定单仓库或前后端分离方案
- 确定前端包管理与构建工具
- 确定后端 Go API 目录结构
- 确定 shared schema 的存放位置
- 确定开发、测试、启动脚本

---

# 11. 项目核心理念总结

FlowForge 并不试图替代：

- Python
- Shell
- Notebook
- CLI 工具链

它只负责把这些能力组织成可视化、可维护、可复现的工作流。

而是希望：

# 将科研流程从“隐式代码”转变为“结构化工作流”

并在 AI 时代提供：

# “自然语言生成 + 人类可维护”的科研工作流表示层。
