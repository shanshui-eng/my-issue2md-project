# 001 — 任务列表

**版本**: v1.0
**日期**: 2026-05-16

---

## 依赖关系图

```
Phase 1 (Foundation)
├── T01: go.mod 更新
└── T02: pkg/models/models.go
        │
        ├── Phase 2 (GitHub Fetcher)
        │   ├── T03 [P] [TEST] urlparse/parse_test.go
        │   ├── T04 [P] [TEST] github/testdata/ fixtures
        │   │     │
        │   │     ├── T05 [IMPL] urlparse/parse.go ← T03
        │   │     │
        │   │     ├── T06 [TEST] github/client_test.go (Issue) ← T04
        │   │     ├── T07 [IMPL] github/client.go ← T06
        │   │     ├── T08 [IMPL] github/issue.go ← T06
        │   │     │
        │   │     ├── T09 [TEST] github/client_test.go (PR) ← T04
        │   │     ├── T10 [IMPL] github/issue.go (PR) ← T09
        │   │     │
        │   │     ├── T11 [TEST] github/client_test.go (Discussion) ← T04
        │   │     └── T12 [IMPL] github/discussion.go ← T11
        │   │
        │   └── T13: github/client.go Fetch() 分发逻辑 ← T05, T08, T10, T12
        │
        ├── Phase 3 (Markdown Converter)  ← 可并行于 Phase 2
        │   ├── T14 [P] [TEST] converter/converter_test.go (front matter)
        │   ├── T15 [IMPL] converter/frontmatter.go ← T14
        │   │     │
        │   ├── T16 [P] [TEST] converter/converter_test.go (完整 Markdown)
        │   ├── T17 [IMPL] converter/converter.go (基础渲染) ← T16
        │   │     │
        │   ├── T18 [TEST] converter/converter_test.go (用户链接) ← T17
        │   ├── T19 [IMPL] converter/converter.go (用户链接) ← T18
        │   │     │
        │   ├── T20 [TEST] converter/converter_test.go (Reactions) ← T17
        │   └── T21 [IMPL] converter/converter.go (Reactions) ← T20
        │
        └── Phase 4 (CLI Assembly) ← Phase 2 + Phase 3 全部完成
            ├── T22: cmd/issue2md/main.go
            ├── T23: Makefile
            ├── T24: 清理旧 main.go
            └── T25: 端到端验证
```

**标记说明**: `[P]` = 可并行执行 · `[TEST]` = 测试先行 · `[IMPL]` = 实现

---

## Phase 1: Foundation (数据结构定义)

> 本阶段定义所有共享类型。无外部依赖，可直接开始。

---

### T01 — 更新 go.mod 并安装依赖

**文件**: `go.mod`, `go.sum`
**依赖**: 无
**可并行**: 否（必须先于所有代码任务）

**操作**:
1. 确认 `go.mod` 中 module 路径为 `github.com/bigwhite/issue2md`，Go 版本 `1.24`
2. 执行 `go get github.com/google/go-github/v68` 安装唯一的第三方依赖
3. 验证 `go mod tidy` 通过

**验收**: `go.mod` 包含 `require github.com/google/go-github/v68`，`go mod verify` 通过

---

### T02 — 创建共享数据模型 `pkg/models/models.go`

**文件**: `pkg/models/models.go` (新建)
**依赖**: T01
**可并行**: 否

**数据结构清单**:

| 类型 | 说明 |
|------|------|
| `ResourceType` (int iota) | `ResourceIssue`, `ResourcePullRequest`, `ResourceDiscussion`，含 `String()` 方法 |
| `ParsedURL` | `Owner`, `Repo`, `Type`, `Number` |
| `Reaction` | 8 个 reaction 类型的计数字段 (`ThumbsUp`, `ThumbsDown`, `Laugh`, `Hooray`, `Confused`, `Heart`, `Rocket`, `Eyes`) |
| `Comment` | `Author`, `Body`, `CreatedAt`, `IsAnswer`, `Reaction *Reaction` |
| `IssueData` | 通用字段 + Issue 特有字段 + PR 特有字段 + Discussion 特有字段 (参见 plan.md §4) |
| `ConverterOptions` | `EnableReactions bool`, `EnableUserLinks bool` |

**验收**: `go build ./pkg/models/...` 编译通过

---

## Phase 2: GitHub Fetcher (API 交互逻辑)

> 严格 TDD：每个模块先写测试，再写实现。

---

### T03 [P] [TEST] — 编写 URL 解析测试

**文件**: `internal/urlparse/parse_test.go` (新建)
**依赖**: T02
**可并行**: 与 T04 并行

**测试用例** (对应 spec TC-01 ~ TC-06):

```
TestParse
├── "valid issue URL"        → ResourceIssue,  owner/repo, number=42
├── "valid PR URL"           → ResourcePullRequest, owner/repo, number=101
├── "valid Discussion URL"   → ResourceDiscussion, owner/repo, number=15
├── "missing issue number"   → error
├── "unsupported host"       → error
└── "not a URL"              → error
```

**验收**: `go test ./internal/urlparse/...` **失败**（parse.go 尚不存在）

---

### T04 [P] [TEST] — 创建 GitHub client 测试 fixtures

**文件**: `internal/github/testdata/issue.json`, `internal/github/testdata/issue_comments.json`, `internal/github/testdata/pr.json`, `internal/github/testdata/pr_comments.json`, `internal/github/testdata/review_comments.json`, `internal/github/testdata/discussion.json` (新建)
**依赖**: T02
**可并行**: 与 T03 并行

**操作**:
1. 从 GitHub API 文档中截取真实的 Issue/PR/Discussion API 响应 JSON 样本
2. 保存在 `internal/github/testdata/` 目录下
3. 每个 fixture 包含：成功响应的完整 JSON 结构
4. Discussion fixture 需符合 GraphQL 响应格式

**验收**: 所有 `.json` 文件可以通过 `encoding/json` 解析

---

### T05 [IMPL] — 实现 URL 解析

**文件**: `internal/urlparse/parse.go` (新建)
**依赖**: T03
**可并行**: 否

**实现函数**:
```go
func Parse(rawURL string) (*models.ParsedURL, error)
```

**逻辑**:
1. 解析 URL
2. 验证主机为 `github.com`
3. 按路径段识别类型: `issues/` → Issue, `pull/` → PR, `discussions/` → Discussion
4. 提取 owner, repo, number
5. 非法输入返回 `fmt.Errorf` 包装的错误

**验收**: `go test ./internal/urlparse/...` **通过**

---

### T06 [TEST] — 编写 GitHub Issue REST 测试

**文件**: `internal/github/client_test.go` (新建，Issue 部分)
**依赖**: T04
**可并行**: 否

**操作**:
1. 使用 `httptest.NewServer` 启动一个 stub HTTP 服务器
2. Stub 返回 `testdata/issue.json` 和 `testdata/issue_comments.json` 的内容
3. 编写 `TestClient_Fetch_Issue` 测试函数
4. 验证 `Client.Fetch()` 返回的 `*IssueData` 各字段匹配 fixture 内容
5. 验证评论按 `created_at` 正序排列

**验收**: `go test ./internal/github/...` **失败**（client.go 尚不存在）

---

### T07 [IMPL] — 创建 GitHub Client 结构体

**文件**: `internal/github/client.go` (新建)
**依赖**: T06
**可并行**: 否

**实现**:
```go
type Client struct {
    restClient *github.Client  // go-github REST 客户端
    httpClient *http.Client    // 用于 GraphQL 请求
    token      string          // 可为空
}

func NewClient(token string) *Client
```

**逻辑**:
1. 使用 `go-github` 的 `NewClient(nil)` 或基于传入的 `http.Client` 创建
2. 若有 token，设置 HTTP 基本认证或 OAuth2 transport
3. `Fetch()` 方法目前为占位 (stub)，返回 `nil, errors.New("not implemented")`

**验收**: 编译通过。`go test ./internal/github/...` **仍失败**（Fetch 未实现）

---

### T08 [IMPL] — 实现 Issue REST 调用

**文件**: `internal/github/issue.go` (新建)
**依赖**: T07
**可并行**: 否

**实现函数**:
```go
func (c *Client) fetchIssue(ctx context.Context, owner, repo string, number int) (*models.IssueData, error)
```

**逻辑**:
1. 调用 `go-github` 的 `Issues.Get(ctx, owner, repo, number)` 获取 Issue
2. 调用 `Issues.ListComments(ctx, owner, repo, number, opts)` 获取评论
   - `opts.ListOptions.PerPage = 100`
   - 自动分页：循环直到 `resp.NextPage == 0`
3. 将 `*github.Issue` + `[]*github.IssueComment` 映射到 `*models.IssueData`
4. 映射逻辑:
   - 所有字段一一对应
   - Labels: `labels[].GetName()`
   - Assignees: `assignees[].GetLogin()`
   - Milestone: `issue.Milestone.GetTitle()`
   - 评论按 `created_at` 正序 (API 默认返回顺序)

**验收**: `go test ./internal/github/... -run TestClient_Fetch_Issue` **通过**

---

### T09 [TEST] — 编写 GitHub PR REST 测试

**文件**: `internal/github/client_test.go` (追加 PR 部分)
**依赖**: T04
**可并行**: 否

**操作**:
1. 扩展 stub HTTP 服务器，增加 PR 端点
2. 编写 `TestClient_Fetch_PullRequest` 测试函数
3. 验证: YAML 含 `base`, `head` 字段，不含 `assignees`
4. 验证: Review Comments 和普通 Comments 合并后按时间正序排列
5. 验证: 输出**不包含** diff 内容

**验收**: `go test ./internal/github/... -run TestClient_Fetch_PullRequest` **失败**

---

### T10 [IMPL] — 实现 PR REST 调用

**文件**: `internal/github/issue.go` (追加 PR 方法)
**依赖**: T09
**可并行**: 否

**实现函数**:
```go
func (c *Client) fetchPullRequest(ctx context.Context, owner, repo string, number int) (*models.IssueData, error)
```

**逻辑**:
1. 调用 `PullRequests.Get(ctx, owner, repo, number)` 获取 PR
2. 调用 `Issues.ListComments(ctx, owner, repo, number, opts)` 获取普通评论
3. 调用 `PullRequests.ListComments(ctx, owner, repo, number, opts)` 获取 Review 评论
4. 合并两类评论到 `[]Comment`，按 `CreatedAt` 排序
5. 映射: `Base.GetRef()`, `Head.GetRef()`, `Merged`
6. 不获取 diff/commits/文件列表

**验收**: `go test ./internal/github/... -run TestClient_Fetch_PullRequest` **通过**

---

### T11 [TEST] — 编写 Discussion GraphQL 测试

**文件**: `internal/github/client_test.go` (追加 Discussion 部分)
**依赖**: T04
**可并行**: 否

**操作**:
1. 扩展 stub HTTP 服务器，增加 `/graphql` 端点
2. Stub 返回 `testdata/discussion.json`（GraphQL 格式响应）
3. 编写 `TestClient_Fetch_Discussion` 测试函数
4. 验证:
   - `Category` 字段正确
   - 被标记为 answer 的评论 `IsAnswer == true`
   - 普通评论 `IsAnswer == false`
   - 评论按时间正序

**验收**: `go test ./internal/github/... -run TestClient_Fetch_Discussion` **失败**

---

### T12 [IMPL] — 实现 Discussion GraphQL 调用

**文件**: `internal/github/discussion.go` (新建)
**依赖**: T11
**可并行**: 否

**实现函数**:
```go
func (c *Client) fetchDiscussion(ctx context.Context, owner, repo string, number int) (*models.IssueData, error)
```

**逻辑**:
1. 构造 GraphQL query（参见 spec.md §6.2）
2. 使用 `net/http` 发送 POST 到 `https://api.github.com/graphql`
   - Header: `Authorization: Bearer <token>` (如 token 非空)
   - Header: `Content-Type: application/json`
   - Body: `{"query": "...", "variables": {...}}`
3. 解析 JSON 响应到匿名 struct
4. 映射到 `*models.IssueData`
5. 识别 answer：如果 `response.data.repository.discussion.answer != nil`
   - 比较 answer 的 author+body 与每一条 comment
   - 匹配的 comment 设置 `IsAnswer = true`

**验收**: `go test ./internal/github/... -run TestClient_Fetch_Discussion` **通过**

---

### T13 — 实现 Fetch() 分发逻辑

**文件**: `internal/github/client.go` (修改，替换 T07 中的 stub)
**依赖**: T05, T08, T10, T12
**可并行**: 否

**实现**:
```go
func (c *Client) Fetch(ctx context.Context, parsed *models.ParsedURL) (*models.IssueData, error) {
    switch parsed.Type {
    case models.ResourceIssue:
        return c.fetchIssue(ctx, parsed.Owner, parsed.Repo, parsed.Number)
    case models.ResourcePullRequest:
        return c.fetchPullRequest(ctx, parsed.Owner, parsed.Repo, parsed.Number)
    case models.ResourceDiscussion:
        return c.fetchDiscussion(ctx, parsed.Owner, parsed.Repo, parsed.Number)
    default:
        return nil, fmt.Errorf("unknown resource type: %v", parsed.Type)
    }
}
```

**验收**: `go test ./internal/github/...` 全量通过

---

## Phase 3: Markdown Converter (转换逻辑)

> 可于 Phase 2 并行开发。Converter 仅依赖 `pkg/models`，不依赖 `urlparse` 或 `github`。

---

### T14 [P] [TEST] — 编写 YAML Front Matter 测试

**文件**: `internal/converter/converter_test.go` (新建，front matter 部分)
**依赖**: T02
**可并行**: 与 Phase 2 所有任务并行

**测试用例** (对应 spec TC-07, TC-08, TC-10):

```
TestFrontMatter
├── "Issue with all fields"     → front matter 含 title, author, state,
│                                  labels, url, assignees, milestone
├── "Issue without milestone"   → front matter 不含 milestone 字段
├── "Issue without labels"      → front matter 中 labels 显示为 []
├── "PR"                        → front matter 含 base, head, 不含 assignees, milestone
└── "Discussion"                → front matter 含 category, 不含 base/head/assignees
```

**验收**: `go test ./internal/converter/... -run TestFrontMatter` **失败**

---

### T15 [IMPL] — 实现 YAML Front Matter 生成

**文件**: `internal/converter/frontmatter.go` (新建)
**依赖**: T14
**可并行**: 否

**实现函数**:
```go
func writeFrontMatter(w io.Writer, data *models.IssueData) error
```

**逻辑**:
1. 写入 `---\n`
2. 逐行写入所有非空字段，缩进对齐
3. 时间格式: `"2006-01-02T15:04:05Z"`
4. 字符串值加双引号，数组用 `- item` 格式
5. 条件字段仅在非空时输出 (milestone, assignees, base, head, category)
6. 写入 `---\n\n`

**验收**: `go test ./internal/converter/... -run TestFrontMatter` **通过**

---

### T16 [P] [TEST] — 编写完整 Markdown 转换测试

**文件**: `internal/converter/converter_test.go` (追加，基础渲染部分)
**依赖**: T02
**可并行**: 与 Phase 2 所有任务并行

**测试用例** (对应 spec TC-09, TC-11):

```
TestConvert
├── "Issue with 3 comments"        → 验证评论按时间正序、分隔线、标题
├── "Issue with empty body"        → 正文区域仅标题，无内容
├── "Discussion with answer"       → 对应评论前有 "> **✅ Accepted Answer**"
├── "PR comments merged correctly" → Review + 普通评论时间正序平铺
└── "No comments"                  → 输出不含 "## Comments" 标题
```

**验收**: `go test ./internal/converter/... -run TestConvert` **失败**

---

### T17 [IMPL] — 实现 Markdown 渲染引擎

**文件**: `internal/converter/converter.go` (新建)
**依赖**: T15, T16
**可并行**: 否

**实现函数**:
```go
func Convert(data *models.IssueData, opts models.ConverterOptions) (string, error)
```

**逻辑**:
1. 调用 `writeFrontMatter`
2. 渲染标题: `# {Title}\n\n`
3. 渲染正文: `{Body}\n\n`
4. 如有评论:
   - 写入 `---\n\n## Comments\n\n`
   - 遍历评论:
     - 若 `IsAnswer`: 写入 `> **✅ Accepted Answer**\n\n`
     - 写入 `### {Author} ({CreatedAt})\n\n`
     - 写入 `{Body}\n\n`
     - 非最后一条: 写入 `---\n\n`
5. 使用 `strings.Builder` 拼接，`\n` 换行

**验收**: `go test ./internal/converter/... -run TestConvert` **通过**

---

### T18 [TEST] — 编写用户链接功能测试

**文件**: `internal/converter/converter_test.go` (追加，用户链接部分)
**依赖**: T17
**可并行**: 否

**测试用例** (对应 spec TC-12, TC-13):

```
TestConvert_UserLinks
├── "disabled by default"            → @username 保持原样
├── "enabled in body"                → 正文中 @user → [@user](https://github.com/user)
├── "enabled in comments"            → 评论中 @user 也被转换
├── "multiple mentions in one line"  → 全部转换
├── "no match without @"             → 不转换
└── "edge case: email address"       → user@example.com 不转换
```

**验收**: `go test ./internal/converter/... -run TestConvert_UserLinks` **失败**

---

### T19 [IMPL] — 实现用户链接转换

**文件**: `internal/converter/converter.go` (修改，追加上下文)
**依赖**: T18
**可并行**: 否

**实现函数**:
```go
func linkifyUsers(body string) string
```

**逻辑**:
1. 仅当 `opts.EnableUserLinks == true` 时执行
2. 对正文和每条评论的 body 应用正则替换
3. 正则: `@([a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)`
4. 替换为: `[@$1](https://github.com/$1)`
5. 不匹配 email 地址 (使用 `\B@` 或前后检查非单词字符)

**验收**: `go test ./internal/converter/... -run TestConvert_UserLinks` **通过**

---

### T20 [TEST] — 编写 Reactions 功能测试

**文件**: `internal/converter/converter_test.go` (追加，Reactions 部分)
**依赖**: T17
**可并行**: 与 T18 并行

**测试用例** (对应 spec TC-14):

```
TestConvert_Reactions
├── "disabled by default"        → 输出不含 "> Reactions:"
├── "enabled, has reactions"     → 主楼后出现 Reactions 统计行
├── "enabled, comment reactions" → 每条评论后也出现 Reactions 行
├── "enabled, nil reaction"      → 无 reaction 数据的项不输出 Reactions 行
└── "format check"               → 验证格式 "> Reactions: 👍 N | 👎 N | ..."
```

**验收**: `go test ./internal/converter/... -run TestConvert_Reactions` **失败**

---

### T21 [IMPL] — 实现 Reactions 输出

**文件**: `internal/converter/converter.go` (修改，追加 Reactions 逻辑)
**依赖**: T20
**可并行**: 与 T19 并行（不同功能区域，但都改 converter.go — 建议串行）

**实现函数**:
```go
func writeReactions(w io.Writer, r *models.Reaction)
```

**逻辑**:
1. 仅当 `opts.EnableReactions == true` 且 `Reaction != nil` 时执行
2. 在主楼正文后和每条评论正文后，写入:
   ```
   > Reactions: 👍 {ThumbsUp} | 👎 {ThumbsDown} | 😄 {Laugh} | 🎉 {Hooray} | 😕 {Confused} | ❤️ {Heart} | 🚀 {Rocket} | 👀 {Eyes}
   ```
3. 计数为 0 的 reaction 仍然显示

**验收**: `go test ./internal/converter/... -run TestConvert_Reactions` **通过**

---

## Phase 4: CLI Assembly (命令行入口集成)

> 所有内部包就绪后，组装 CLI。

---

### T22 — 实现 CLI 入口

**文件**: `cmd/issue2md/main.go` (新建)
**依赖**: T05, T13, T21 (Phase 2 + 3 全部完成)
**可并行**: 否

**实现内容**:

```
func main():
  1. 解析 flag:
     - flag.Bool("enable-reactions", false, "...")
     - flag.Bool("enable-user-links", false, "...")
     - flag.Parse()
  2. 提取位置参数:
     - args := flag.Args()
     - 若 len(args) < 1 → fmt.Fprintf(os.Stderr, usage) → os.Exit(1)
     - url := args[0]
     - outputFile := ""; 若 len(args) >= 2 → outputFile = args[1]
  3. urlparse.Parse(url) → ParsedURL
     - 失败 → stderr + os.Exit(1)
  4. token := os.Getenv("GITHUB_TOKEN")
  5. client := github.NewClient(token)
  6. ctx := context.Background()
     - 可设 30s 超时: ctx, cancel := context.WithTimeout(...)
  7. data, err := client.Fetch(ctx, parsed)
     - 失败 → stderr + os.Exit(1)
  8. opts := models.ConverterOptions{
       EnableReactions: *enableReactions,
       EnableUserLinks: *enableUserLinks,
     }
  9. markdown, err := converter.Convert(data, opts)
     - 失败 → stderr + os.Exit(1)
 10. 若 outputFile != "":
       os.WriteFile(outputFile, []byte(markdown), 0644)
       失败 → stderr + os.Exit(1)
     否则:
       fmt.Print(markdown)
 11. os.Exit(0)
```

**验收**:
- `go build ./cmd/issue2md/...` 编译成功
- `./issue2md https://github.com/golang/go/issues/1` 输出 Markdown 到 stdout
- `./issue2md https://github.com/golang/go/issues/1 out.md` 创建文件
- `./issue2md` (无参数) 显示 usage 并退出码 1

---

### T23 — 创建 Makefile

**文件**: `Makefile` (新建)
**依赖**: T22
**可并行**: 否

**目标**:

```makefile
.PHONY: build test clean

build:
    go build -o issue2md ./cmd/issue2md/

test:
    go test ./...

clean:
    rm -f issue2md
```

**验收**: `make build` 生成二进制, `make test` 全量通过

---

### T24 — 清理旧入口文件

**文件**: `main.go` (修改)
**依赖**: T22
**可并行**: 否

**操作**:
将根目录的 `main.go` 内容替换为：
```go
package main

import (
    "fmt"
    "os"
)

func main() {
    fmt.Fprintf(os.Stderr, "issue2md: use 'go build ./cmd/issue2md/' to build\n")
    os.Exit(1)
}
```

或者直接删除根目录 `main.go`。

**验收**: 项目根目录不再有可执行的 `main.go` 逻辑。`go build ./...` 仅生成 `cmd/issue2md` 产物。

---

### T25 — 端到端验证

**文件**: 无（手动验证）
**依赖**: T22, T23, T24
**可并行**: 否

**验证清单**:

| # | 命令 | 预期结果 |
|---|------|----------|
| 1 | `make test` | 所有测试通过 |
| 2 | `make build` | 生成 `issue2md` 二进制 |
| 3 | `./issue2md https://github.com/golang/go/issues/1` | stdout 输出含 YAML front matter 的 Markdown |
| 4 | `./issue2md -enable-reactions https://github.com/golang/go/issues/1` | 输出含 Reactions 统计行 |
| 5 | `./issue2md -enable-user-links https://github.com/golang/go/issues/1` | @mention 转为链接 |
| 6 | `./issue2md https://github.com/golang/go/pull/1` | PR 输出含 base/head |
| 7 | `./issue2md https://github.com/notexist/repo/issues/99999` | stderr 输出 404 错误, 退出码 1 |
| 8 | `./issue2md https://gitlab.com/foo/bar/issues/1` | stderr 输出错误, 退出码 1 |
| 9 | `./issue2md https://github.com/golang/go/issues/1 out.md` | `out.md` 存在且内容正确 |
| 10 | `./issue2md` | stderr 输出 usage, 退出码 1 |

**验收**: 清单 10 项全部通过

---

## 执行建议

### 并行执行策略

```
时间线 →
───────────────────────────────────────────────────────

T01 → T02
        │
        ├── T03 → T05 ────────────────────┐
        ├── T04 → T06 → T07 → T08 ────┐   │
        │         T09 → T10 ──────────┤   │
        │         T11 → T12 ──────────┤   │
        │                          T13 ←───┘
        │
        └── T14 → T15 ────────┐
             T16 → T17 ────┐  │
                  T18→T19  │  │
                  T20→T21  │  │
                           │  │
Phase 2 + 3 完成 ──────────┘  │
        └── T22 → T23 → T24 → T25
```

**最大并行度**: 在 T02 完成后，可同时启动 4 条工作流：
1. `urlparse` 测试+实现 (T03→T05)
2. `github` Issue REST 测试+实现 (T04→T06→T07→T08)
3. `converter` front matter 测试+实现 (T14→T15)
4. `converter` 基础渲染测试+实现 (T16→T17)
