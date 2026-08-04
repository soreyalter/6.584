---
name: annotate-go
description: "为 MIT 6.5840 分布式系统 lab 的 Go 代码文件添加详细中文注释，包含 Go 语法解释和 JS/TS 类比。
disable-model-invocation: true
---

# Annotate Go — 为 6.5840 Lab 代码添加中文注释

## 目标

为用户指定的 Go 源文件添加详细、直观、易理解的中文注释。用户完全不会 Go，只会 JS/TS，所以注释必须：

1. 解释每个 Go 语法结构（如果可以，使用 JS/TS 对应的概念进行类比）
2. 解释代码在 lab 中的作用和设计意图，但**禁止**给出lab答案或直接的思路
3. 让用户仅通过阅读注释就能理解代码在做什么、为什么这样做

## 注释风格

核心原则：直观易理解、美观整洁。

### 结构

- 用 `// ===...===` 分隔大的逻辑段落，每段有标题
- 段落开头用块注释解释这段代码的整体目的
- 关键行用行内注释解释具体语法或逻辑
- 在复杂逻辑前给出具体例子（用数据演示执行过程）

### 内容层次

每个注释应覆盖三个层面（按需组合，不必每行都写全）：

1. **Go 语法**：这行代码用了什么 Go 语法特性？怎么读？
2. **JS/TS 类比**：可选，用 `JS 类比：` 前缀，给出等价或者相似概念的 JS/TS 写法
3. **Lab 逻辑**：这段代码在分布式系统 lab 中扮演什么角色？为什么需要它？

### JS/TS 类比的写法

```go
// Go 的 defer 类似 JS 的 finally 块，但更简洁：
// 它会在当前函数返回时执行，无论是正常 return 还是 panic。
//
// JS 类比：
//   try { doWork() } finally { mu.unlock() }
//   但 Go 的 defer 是语句级别的，可以写多个，按 LIFO 顺序执行
defer rf.mu.Unlock()
```

### 需要重点解释的 Go 概念

这些是 JS/TS 开发者最容易困惑的 Go 特性，遇到时务必详细解释：

- **指针 `*` 和 `&`**：JS 没有显式指针。解释值传递 vs 引用传递。
- **接收者方法 `func (rf *Raft) Method()`**：类似 class 的方法，但接收者是显式参数。
- **goroutine `go func()`**：不是 async/await，是真正的并发线程。
- **channel `chan`**：类似 EventEmitter 或 async generator，但是类型安全的。
- **`sync.Mutex`**：JS 单线程不需要锁，Go 多线程必须用锁保护共享状态。
- **interface**：类似 TS 的 interface，但 Go 是隐式实现（不需要 `implements`）。
- **`:=` vs `=`**：短变量声明 vs 赋值。
- **多返回值 `val, err := fn()`**：Go 的错误处理模式，没有 try/catch。
- **`defer`**：类似 finally，但是语句级别。
- **切片 `[]Type` vs 数组 `[N]Type`**：切片是动态的（像 JS Array），数组是固定长度的。
- **`nil`**：类似 JS 的 null，但有类型。
- **大写字母开头 = 导出**：类似 JS 的 export，但是通过命名约定而非关键字。
- **struct**：类似 TS 的 interface/type，但是值类型。

### Lab 逻辑解释

根据文件所在目录判断属于哪个 lab，提供对应的分布式系统背景：

- `src/mr/`：MapReduce — 解释 coordinator/worker 模型、任务分发、容错
- `src/kvsrv1/`：KV Server — 解释版本化 Put、幂等性、客户端重试
- `src/raft1/`：Raft 共识 — 解释选举、日志复制、持久化、快照
- `src/kvraft1/`：基于 Raft 的 KV — 解释 RSM、线性一致性
- `src/shardkv1/`：分片 KV — 解释分片、配置变更、数据迁移
- `src/labrpc/`：模拟 RPC 网络 — 解释为什么需要模拟网络故障
- `src/raftapi/`：Raft 接口定义 — 解释接口契约

## 执行步骤

1. 读取用户指定的文件
2. 理解文件在项目中的角色（根据路径和 import 判断）
3. 逐段添加注释，保持原有代码不变
4. 如果文件已有注释，保留并补充（不重复）
5. 将注释后的完整文件写回

## 注意事项

- 注释语言：中文
- 不要修改任何代码逻辑，只添加注释
- 不要删除已有的英文注释（它们是 lab 框架提供的提示）
- 对于 skeleton 代码（`// Your code here`），**禁止**给出答案或思路
- 如果文件很长，可以分段处理，但最终输出完整文件
- 保持注释简洁有力，避免废话，但该详细时不要吝啬
