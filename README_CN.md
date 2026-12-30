# rubricknit

> **零依赖 LLM-as-a-Judge 评测评分标准（Rubric）审计器（`RB001`–`RB007`）与确定性「先推理后打分」裁判 Prompt / 严格 JSON Schema 编译器。**

在花费高额 Token 跑万条 LLM 裁判评测之前，先给评分标准做体检。缺失分档锚点、主观形容词泛滥、多维度混评、权重之和不为 1、以及未要求「先引用证据再打分」会直接摧毁裁判一致性。`rubricknit` 离线毫秒级审计 Rubric JSON，并一键编译为可直连 OpenAI/Anthropic 的严格裁判 Prompt 与 JSON Schema。

## 核心特性

- **7 项裁判 Rubric 质量门禁（`RB001`–`RB007`）**：拦截分档锚点缺失、主观模糊词、多维混合打分、权重非法、缺先推理约束、量表过宽与缺失平局/一票否决护栏。
- **双形态确定性编译器**：`rubricknit compile --format prompt|schema` 输出 CoT-First 系统提示词与 `evidence → reasoning → score` 严格 JSON Schema。
- **零外部依赖**：纯 Go 1.22+ 标准库实现，支持 Table / JSON / Markdown 与 `rubricknit demo`。

## 快速开始

```bash
go install github.com/zhaizhoux/rubricknit/cmd/rubricknit@latest

# 运行内置离线演示（未锚定草案 vs 校准后满分 Rubric）
rubricknit demo

# 审计并编译裁判 Prompt 与 Strict JSON Schema
rubricknit audit examples/rubric.json --fail-on high
rubricknit compile examples/rubric.json --format schema
```

## 开源协议

MIT License，详见 [LICENSE](LICENSE)。
