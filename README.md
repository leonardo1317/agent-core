# Agent Core

Core implementation of a tool-using AI agent based on the ReAct pattern and hexagonal architecture.

---

## Overview

**Agent Core** provides the foundational building blocks to implement an AI agent capable of:

* Iterative reasoning (ReAct pattern)
* Tool execution (external actions)
* Dynamic decision-making using an LLM
* Clear separation of concerns via hexagonal architecture

This project focuses on a **single-agent runtime**, designed to be extended into multi-agent systems.

---

## How It Works

The agent follows a ReAct loop:

```
User Input
   ↓
Think (LLM)
   ↓
Act (select tool)
   ↓
Observe (tool result)
   ↓
Repeat or Respond
```

The agent dynamically decides which tool to use based on context and previous observations.

---

## Architecture

This project follows **Hexagonal Architecture (Ports & Adapters)**:

```
internal/
  ├── domain/          # Core business logic
  ├── application/     # Use cases (ReAct loop lives here)
  └── infrastructure/  # External implementations (AI, DB, HTTP, tools)
```

### Key Concepts

* **Agent** → orchestrates reasoning and actions
* **Tool** → external capability (API, DB, computation)
* **Capability** → mapping between roles and tools
* **Use Case** → execution flow (ReAct loop)

---

## ReAct Loop

The core logic is implemented as an iterative loop:

* Build prompt with context (scratchpad)
* Let the model decide next action
* Execute tool if needed
* Append observation
* Repeat until final answer

---

## Extensibility

You can easily extend the agent by:

* Adding new tools
* Plugging different LLM providers
* Changing capability resolution logic
* Replacing infrastructure (DB, APIs, etc.)

---

## Example Use Case

```
Input:
"Get customer data and summarize their activity"

Agent:
1. Decides to call `get_customer_data`
2. Receives data
3. Processes context
4. Returns final answer
```

---

## Future Evolution

This core is designed to evolve into:

* Multi-agent orchestration
* Agent-as-a-tool patterns
* Distributed execution
* Advanced planning strategies

---

## Getting Started

```bash
go run cmd/api/main.go
```

Example request:

```bash
curl -X POST localhost:8080/process \
  -d '{"role":"default","input":"your query"}'
```

---

## Project Goals

* Provide a clean and extensible agent foundation
* Avoid over-engineering while enabling growth
* Keep the core simple, composable, and testable

---

## Notes

This project intentionally avoids:

* Premature multi-agent complexity
* Distributed systems concerns
* Overuse of concurrency primitives

Focus is on correctness, clarity, and extensibility.

---

## License

Apache License 2.0

