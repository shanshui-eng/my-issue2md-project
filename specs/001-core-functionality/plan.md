# 001 — 技术实现方案

**版本**: v1.0
**日期**: 2026-05-16
**状态**: Draft

---

## 1. 技术上下文总结

### 1.1 技术选型

| 决策点 | 选择 | 理由 |
|--------|------|------|
| 语言 | Go >= 1.21 | 用户指定；`slices`、`log/slog` 等标准库能力 |
| HTTP 框架 | `net/http` | 宪法 1.2 — 标准库优先；CLI 工具无需 Web 框架 |
| GitHub REST API | `google/go-github` | 用户指定；自动处理分页、认证、类型映射 |
| GitHub GraphQL | `net/http` 手写 | 仅 Discussion 一个 GraphQL 查询，不值得引入额外依赖 |
| Markdown 生成 | `text/template` + 标准库 | 宪法 1.2/1.3 — 手写 ~200 行远胜引入一个依赖 |
| YAML 生成 | 手写 `fmt.Fprintf` | Front matter 极简单，不需要 `go-yaml` 库 |
| CLI 参数 | `flag` 标准库 | 2 个 bool flag + 位置参数，`flag` 完全够用 |
| 数据存储 | 无 | Spec 明确：实时获取，无持久化 |

### 1.2 外部依赖清单

```
module github.com/<owner>/issue2md

require (
    github.com/google/go-github/v68 v68.x.x   // REST API 客户端
)
```

仅此一个外部依赖。其余全部使用 Go 标准库。

---

## 2. "合宪性"审查 (Constitution Compliance Review)

### 2.1 第一条：简单性原则 (Simplicity First)

| 条款 | 审查结论 | 说明 |
|------|----------|------|
| **1.1 YAGNI** | ✅ 通过 | 方案严格按 spec 范围设计。`google/go-github` 仅导入其 REST 部分的类型和客户端，不使用 Webhook、Actions 等无关功能 |
| **1.2 标准库优先** | ✅ 通过 | GraphQL、Markdown 生成、YAML、CLI 解析均使用标准库。唯一外部依赖 `google/go-github` 是用户明确指令，且该库是 GitHub 官方维护的事实标准 |
| **1.3 反过度工程** | ✅ 通过 | 无接口继承体系。3 个 internal 包 + 1 个 models 包，职责一目了然。每个包 ≤ 3 个 public type |

### 2.2 第二条：测试先行铁律 (Test-First Imperative)

| 条款 | 审查结论 | 说明 |
|------|----------|------|
| **2.1 TDD 循环** | ✅ 将通过 | 实现顺序为：`urlparse` 测试→实现 → `converter` 测试→实现 → `github` 测试→实现 → `main` 集成 |
| **2.2 表格驱动** | ✅ 将通过 | 所有单元测试采用 table-driven 风格。见第 7 节测试计划 |
| **2.3 拒绝 Mocks** | ⚠️ 部分豁免 | `internal/github` 层的集成测试需要真实网络调用。但 `converter` 和 `urlparse` 层完全不需要 mock，纯函数测试。`github` 层将提供录制/回放 fixture 机制（见 7.3） |

### 2.3 第三条：明确性原则 (Clarity and Explicitness)

| 条款 | 审查结论 | 说明 |
|------|----------|------|
| **3.1 错误处理** | ✅ 通过 | 所有错误使用 `fmt.Errorf("...: %w", err)` 包装传递。`main.go` 是唯一调用 `os.Exit` 的地方 |
| **3.2 无全局变量** | ✅ 通过 | `*github.Client` 通过 `main()` 显式创建并传入。Token 从 `os.Getenv` 在 `main()` 中读取并传入 Client 构造函数。绝无 `init()` 函数或包级可变状态 |

---

## 3. 项目结构

```
issue2md/
├── cmd/
│   └── issue2md/
│       └── main.go              # 入口：flag解析、编排流程
├── internal/
│   ├── urlparse/
│   │   ├── parse.go             # URL解析 + 类型识别
│   │   └── parse_test.go
│   ├── github/
│   │   ├── client.go            # GitHub API 客户端实现
│   │   ├── client_test.go       # 集成测试 (fixture)
│   │   ├── issue.go             # Issue/PR REST 调用
│   │   ├── discussion.go        # Discussion GraphQL 调用
│   │   └── types.go             # API 响应类型 (私有)
│   └── converter/
│       ├── converter.go         # Markdown 生成引擎
│       ├── converter_test.go
│       └── frontmatter.go       # YAML front matter 生成
├── pkg/
│   └── models/
│       └── models.go            # 共享数据模型 (public)
├── specs/
│   └── 001-core-functionality/
│       ├── spec.md
│       └── plan.md              # 本文件
├── constitution.md
├── CLAUDE.md
├── go.mod
├── go.sum
├── main.go                      # 临时占位，后续迁移到 cmd/issue2md/
└── Makefile
```

### 3.1 包职责与依赖关系

```
cmd/issue2md/main.go
    │
    ├── internal/urlparse/     (无依赖)
    │   └── 职责: URL 解析、验证、类型识别
    │   └── 暴露: func Parse(rawURL string) (*ParsedURL, error)
    │
    ├── internal/github/        → pkg/models/
    │   └── 职责: 调用 GitHub API，返回结构化数据
    │   └── 暴露: type Client struct { ... }
    │   └── 方法: Fetch(parsed *ParsedURL) (*IssueData, error)
    │
    ├── internal/converter/     → pkg/models/
    │   └── 职责: 将 IssueData 渲染为 Markdown 字符串
    │   └── 暴露: func Convert(data *IssueData, opts Options) (string, error)
    │
    └── pkg/models/             (无内部依赖)
        └── 职责: 共享数据类型定义
```

依赖方向: `cmd` → `internal/*` → `pkg/models`（单向，无循环）

---

## 4. 核心数据结构 (`pkg/models/models.go`)

```go
package models

import "time"

// ResourceType 标识 GitHub 资源类型
type ResourceType int

const (
    ResourceIssue      ResourceType = iota // Issue
    ResourcePullRequest                    // Pull Request
    ResourceDiscussion                     // Discussion
)

func (rt ResourceType) String() string {
    switch rt {
    case ResourceIssue:
        return "issue"
    case ResourcePullRequest:
        return "pull_request"
    case ResourceDiscussion:
        return "discussion"
    default:
        return "unknown"
    }
}

// ParsedURL 是从 GitHub URL 中提取的结构化信息
type ParsedURL struct {
    Owner  string       // 组织或用户名
    Repo   string       // 仓库名
    Type   ResourceType // 资源类型
    Number int          // Issue/PR/Discussion 编号
}

// Reaction 包含所有 GitHub Reaction 类型的计数
type Reaction struct {
    ThumbsUp   int // 👍  +1
    ThumbsDown int // 👎  -1
    Laugh      int // 😄  laugh
    Hooray     int // 🎉  hooray
    Confused   int // 😕  confused
    Heart      int // ❤️  heart
    Rocket     int // 🚀  rocket
    Eyes       int // 👀  eyes
}

// Comment 表示一条评论或 Review 评论
type Comment struct {
    Author    string    // GitHub login
    Body      string    // Markdown 正文
    CreatedAt time.Time // 创建时间
    IsAnswer  bool      // 是否为 Discussion 的已接受答案
    Reaction  *Reaction // nil 表示未获取或不展示
}

// IssueData 是统一的、与资源类型无关的内部表示
// 它聚合了 Issue/PR/Discussion 的所有可能字段
type IssueData struct {
    // --- 通用字段 ---
    Title     string
    Author    string
    State     string    // "open", "closed", "merged"
    CreatedAt time.Time
    UpdatedAt time.Time
    Labels    []string
    URL       string
    Body      string    // 主楼 Markdown 正文
    Comments  []Comment // 按时间正序
    Reaction  *Reaction // nil 表示未获取或不展示

    // --- Issue 特有 ---
    Assignees []string // 为空则转换时不输出
    Milestone string   // 为空则转换时不输出

    // --- PR 特有 ---
    Base  string // 目标分支，空则不输出
    Head  string // 源分支，空则不输出

    // --- Discussion 特有 ---
    Category string // 分类名，空则不输出
}

// ConverterOptions 控制 Markdown 输出的可选行为
type ConverterOptions struct {
    EnableReactions  bool // 是否输出 Reactions 统计行
    EnableUserLinks  bool // 是否将 @user 转为链接
}
```

### 4.1 设计说明

- **`Comment.IsAnswer`**: Discussion 的 answer 在 GitHub API 中是一个独立的字段（指向某条评论的指针）。在组装 `IssueData` 时，将该评论的 `IsAnswer` 设为 `true`。`converter` 看到该标记后插入引用块。
- **`IssueData` 不区分类型**: 用统一 struct 承载三种资源，通过字段是否为空来表达差异。避免了 interface + 类型断言的开销。`converter` 看到空字段就跳过输出。
- **`Reaction` 为指针**: `nil` 表示 "不展示"（用户没开 flag 或数据不可用），零值 struct 表示 "展示但全为 0"。两者语义不同。

---

## 5. 接口设计

### 5.1 `internal/urlparse` — 纯函数，无 interface

```go
// Parse 解析 GitHub URL 并返回结构化信息。
// 如果 URL 不是合法的 GitHub Issue/PR/Discussion 地址，返回 error。
func Parse(rawURL string) (*models.ParsedURL, error)
```

### 5.2 `internal/github` — 结构体 + 方法

```go
// NewClient 创建 GitHub API 客户端。
// token 可以为空（未认证模式）。
// httpClient 允许注入自定义 HTTP 客户端（测试用）。
func NewClient(token string, httpClient *http.Client) *Client

// Fetch 根据解析后的 URL 获取完整数据。
// 内部根据 ResourceType 分发到对应的 REST 或 GraphQL 调用。
func (c *Client) Fetch(ctx context.Context, parsed *models.ParsedURL) (*models.IssueData, error)
```

`Client` 是具体类型而非 interface。遵循宪法 1.3 — 当前只有一个实现，不需要 interface 抽象。如果未来需要测试替身，Go 的习惯是由调用方定义 interface（见 5.3）。

### 5.3 `internal/converter` — 纯函数

```go
// Convert 将 IssueData 渲染为 Markdown 字符串。
// opts 控制可选功能（Reactions、用户链接）的开关。
func Convert(data *models.IssueData, opts models.ConverterOptions) string
```

纯函数的好处：输入确定则输出确定，测试不需要任何 mock。

### 5.4 `cmd/issue2md/main.go` — 消费方定义的 interface（可选）

```go
// 仅在 main.go 中定义，用于解耦测试
type fetcher interface {
    Fetch(ctx context.Context, parsed *models.ParsedURL) (*models.IssueData, error)
}
```

遵循 Go 最佳实践：interface 由消费方定义，而非实现方暴露。

---

## 6. 核心流程

### 6.1 主流程 (`cmd/issue2md/main.go`)

```
1. 解析 flag
2. 提取位置参数: url (必选), outputFile (可选)
3. 调用 urlparse.Parse(url) → ParsedURL
4. 读取 GITHUB_TOKEN 环境变量
5. 创建 github.Client(token)
6. 调用 client.Fetch(ctx, parsed) → IssueData
7. 调用 converter.Convert(data, opts) → Markdown 字符串
8. 若 outputFile 非空 → 写入文件；否则 → fmt.Print 到 stdout
9. 退出码 0
   ─ 任何步骤失败:
     fmt.Fprintf(os.Stderr, "error: %v\n", err)
     os.Exit(1)
```

### 6.2 Fetch 内部分发 (`internal/github/client.go`)

```
Fetch(ctx, parsed):
  switch parsed.Type:
    case ResourceIssue:
      → fetchIssueREST() + fetchIssueCommentsREST()
    case ResourcePullRequest:
      → fetchPullRequestREST() + fetchPRCommentsREST() + fetchReviewCommentsREST()
    case ResourceDiscussion:
      → fetchDiscussionGraphQL()  // 单次查询获取全部内容
```

### 6.3 REST 调用流程 (Issue 示例)

```
1. GET /repos/{owner}/{repo}/issues/{number}
   → go-github Issues.Get() → *github.Issue
2. 映射到 models.IssueData (通用字段 + Issue 特有字段)
3. GET /repos/{owner}/{repo}/issues/{number}/comments
   → go-github Issues.ListComments() → []*github.IssueComment
   → 自动处理分页 (通过 ListOptions)
4. 映射 []*github.IssueComment → []models.Comment
5. 组装返回
```

### 6.4 GraphQL 调用流程 (Discussion)

```
1. 构造 GraphQL query (字符串常量)
2. 使用 net/http 发送 POST 到 https://api.github.com/graphql
   - Header: Authorization: Bearer <token> (如有)
   - Body: {"query": "...", "variables": {...}}
3. 解析 JSON 响应到匿名 struct
4. 映射到 models.IssueData
```

### 6.5 Converter 渲染流程 (`internal/converter/converter.go`)

```
Convert(data, opts):
  1. 渲染 YAML front matter
     - 通用字段: title, author, state, created_at, updated_at
     - labels 数组
     - url
     - 条件字段: assignees(非空), milestone(非空), base/head(PR), category(Discussion)
  2. 渲染标题: # {Title}
  3. 渲染正文: {Body}
  4. 若 EnableReactions && Reaction != nil → 追加 Reactions 行
  5. 若 len(Comments) > 0:
     - 渲染 ## Comments 标题
     - 遍历 Comments:
       a. 若 IsAnswer → 先输出 > **✅ Accepted Answer**
       b. 渲染 ### {Author} ({CreatedAt})
       c. 渲染评论正文 (若 EnableUserLinks → 替换 @mention)
       d. 若 EnableReactions && Reaction != nil → Reactions 行
       e. 渲染 --- 分隔线 (最后一条除外)
```

---

## 7. 测试计划

### 7.1 测试分层

```
┌─────────────────────────────┐
│  集成测试 (cmd/issue2md)     │  ← 端到端，真实 GitHub API
├─────────────────────────────┤
│  单元测试 (urlparse)         │  ← 纯函数，无外部依赖
│  单元测试 (converter)        │  ← 纯函数，给定 IssueData 验证输出
├─────────────────────────────┤
│  集成测试 (github client)    │  ← 真实 API 调用 + fixture 回放
└─────────────────────────────┘
```

### 7.2 表格驱动测试用例（来自 spec 验收标准）

**`internal/urlparse/parse_test.go`** (对应 TC-01 ~ TC-06):

```go
func TestParse(t *testing.T) {
    tests := []struct {
        name    string
        url     string
        want    *models.ParsedURL
        wantErr string
    }{
        {
            name: "valid issue URL",
            url:  "https://github.com/owner/repo/issues/42",
            want: &models.ParsedURL{Owner: "owner", Repo: "repo", Type: models.ResourceIssue, Number: 42},
        },
        {
            name: "valid PR URL",
            url:  "https://github.com/owner/repo/pull/101",
            want: &models.ParsedURL{Owner: "owner", Repo: "repo", Type: models.ResourcePullRequest, Number: 101},
        },
        {
            name: "valid Discussion URL",
            url:  "https://github.com/owner/repo/discussions/15",
            want: &models.ParsedURL{Owner: "owner", Repo: "repo", Type: models.ResourceDiscussion, Number: 15},
        },
        {
            name:    "missing number",
            url:     "https://github.com/owner/repo/issues/",
            wantErr: "invalid GitHub URL: could not parse issue number",
        },
        {
            name:    "unsupported host",
            url:     "https://gitlab.com/owner/repo/issues/1",
            wantErr: "unsupported host: gitlab.com",
        },
        {
            name:    "not a URL",
            url:     "not-a-url",
            wantErr: "could not parse URL",
        },
    }
    // ...
}
```

**`internal/converter/converter_test.go`** (对应 TC-07 ~ TC-14):

```go
func TestConvert_Issue(t *testing.T) {
    // TC-07: 完整 Issue — 验证所有字段出现在 front matter 中
    // TC-08: 无 milestone — 验证 milestone 不出现在输出中
    // TC-09: 3 条评论 — 验证按时间正序
}

func TestConvert_PR(t *testing.T) {
    // TC-10: PR 输出含 base/head，不含 assignees
}

func TestConvert_Discussion(t *testing.T) {
    // TC-11: 验证 Accepted Answer 标记
}

func TestConvert_UserLinks(t *testing.T) {
    // TC-12: 未开启 → @user 原样
    // TC-13: 开启 → [@user](https://github.com/user)
}

func TestConvert_Reactions(t *testing.T) {
    // TC-14: 开启 reactions → 输出统计行
}
```

### 7.3 `internal/github` 集成测试策略

遵循宪法 2.3（拒绝 Mocks），`github` 包测试采用 fixture 模式：

1. **fixture 录制**: 手动运行一次真实 API 调用，将 JSON 响应保存到 `internal/github/testdata/` 目录
2. **测试回放**: 单元测试时使用 `httptest.NewServer` 返回 fixture JSON，验证解析逻辑
3. **健康检查**: 在 CI 中定期用真实 Token 跑一次全量集成测试（标记 `//go:build integration`）

这使得本地开发不需要网络，CI 也能快速通过。

### 7.4 测试环境变量约定

| 变量 | 用途 |
|------|------|
| `GITHUB_TOKEN` | 集成测试用 Token（可选，不设则跳过网络测试） |
| `ISSUE2MD_TEST_ISSUE` | 指定一个可用的公开 Issue URL 用于冒烟测试 |

---

## 8. 实现顺序 (TDD 迭代计划)

按依赖关系排列，每个迭代严格遵循 Red-Green-Refactor：

| 迭代 | 包 | 内容 | 对应 TC |
|------|-----|------|---------|
| **1** | `pkg/models` | 定义所有数据结构 | — |
| **2** | `internal/urlparse` | URL 解析 + 测试 | TC-01~06 |
| **3** | `internal/converter` | Markdown 生成 + YAML front matter + 测试 | TC-07~14 |
| **4** | `internal/github` | GitHub 客户端 (REST + GraphQL) + fixture 测试 | — |
| **5** | `cmd/issue2md` | CLI 入口、flag 解析、流程编排 + 冒烟测试 | TC-15~18 |

迭代 2 和 3 无外部依赖，可以立即开始。迭代 4 需要 `google/go-github` 安装。迭代 5 负责把所有组件串联。

---

## 9. 风险与缓解

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| `google/go-github` API 版本变化 | 编译失败 | 锁定 `v68` 大版本；仅使用稳定的 Issues/PullRequests 子集 |
| GitHub GraphQL API schema 变化 | Discussion 查询失败 | GraphQL query 使用具体字段名；集成测试覆盖 |
| 大 Issue (500+ 评论) 性能问题 | 超时 | `--max-comments` flag 限制；并发分页拉取（未来迭代） |
| 未认证 API 限流 (60/h) | 开发体验差 | 默认行为清晰提示限流；文档引导设置 `GITHUB_TOKEN` |
| Windows 换行符问题 | 输出 CRLF | `converter` 内部硬编码 `\n`；测试用 `strings.Contains` 而非逐字节对比 |
