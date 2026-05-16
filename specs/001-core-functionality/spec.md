# 001 — 核心功能：GitHub URL → Markdown 转换

**版本**: v1.0
**生效日期**: 2026-05-16
**状态**: Approved

---

## 1. 用户故事 (User Stories)

### 1.1 CLI 用户故事

| ID | 故事 | 验收条件 |
|----|------|----------|
| US-01 | 作为开发者，我想输入一个 GitHub Issue URL，直接得到 Markdown 输出，方便我归档到笔记或文档中 | 给定一个 Issue URL，执行命令后 stdout 输出符合规范的 Markdown |
| US-02 | 作为开发者，我想输入一个 PR URL，得到 PR 描述和所有 Review 评论的 Markdown，而不包含 diff | 给定一个 PR URL，输出只含描述和评论，不含代码变更 |
| US-03 | 作为开发者，我想输入一个 Discussion URL，得到完整的讨论内容，并被标记哪个是已接受的答案 | 给定一个 Discussion URL，被接受的答案有明显的视觉标记 |
| US-04 | 作为开发者，我不想手动指定 URL 类型，工具应自动识别 | 任意合法的 GitHub Issue/PR/Discussion URL 均能被自动识别 |
| US-05 | 作为开发者，我想通过管道将输出重定向到文件 | `issue2md <url> > my-note.md` 正常工作 |
| US-06 | 作为开发者，我想通过位置参数直接指定输出文件路径 | `issue2md <url> output.md` 将内容写入 output.md |
| US-07 | 作为开发者，我想可选地查看 Reactions 统计 | `-enable-reactions` 开启后主楼和评论下显示 Reactions |
| US-08 | 作为开发者，我想可选地将 @username 转为可点击的链接 | `-enable-user-links` 开启后 @mention 变为链接 |
| US-09 | 作为开发者，我想通过环境变量传入 Token 以提升 API 限额 | 设置 `GITHUB_TOKEN` 后自动携带认证头 |

### 1.2 未来用户故事 (v2+)

| ID | 故事 |
|----|------|
| US-F01 | 作为用户，我想在浏览器中输入 URL，在线预览并下载 Markdown（Web UI） |
| US-F02 | 作为用户，我想一次传入多个 URL 进行批量转换 |
| US-F03 | 作为用户，我想支持 GitLab / Gitee 等其他平台的 URL |
| US-F04 | 作为用户，我想自定义 Markdown 输出模板 |

---

## 2. 功能性需求 (Functional Requirements)

### 2.1 URL 解析与类型识别

- **FR-01**: 工具必须自动从 URL 结构中识别资源类型，无需用户手动指定
- **FR-02**: 支持的 URL 模式：

| 类型 | URL 模式 |
|------|----------|
| Issue | `https://github.com/<owner>/<repo>/issues/<number>` |
| Pull Request | `https://github.com/<owner>/<repo>/pull/<number>` |
| Discussion | `https://github.com/<owner>/<repo>/discussions/<number>` |

- **FR-03**: 对无效 URL（非 GitHub 域名、无法解析的路径）必须在 stderr 输出明确错误并退出

### 2.2 数据抓取

- **FR-04**: 工具必须通过 GitHub API 获取数据
  - Issue/PR 使用 REST API v3
  - Discussion 使用 GraphQL API v4（REST API 不支持 Discussions）
- **FR-05**: 必须抓取的字段：
  - 标题 (title)
  - 作者 (user.login)
  - 创建时间 (created_at)
  - 更新时间 (updated_at) / 关闭时间 (closed_at)
  - 状态 (state)
  - 标签 (labels[].name)
  - 主楼正文 (body)
  - 所有评论 (body + user.login + created_at)
- **FR-06**: 评论按创建时间正序排列
- **FR-07**: PR 的 Review Comments 和普通 Comments 统一按时间正序平铺，不按 Review 分组
- **FR-08**: Issue 特有字段：assignees, milestone
- **FR-09**: PR 特有字段：merged 状态, base/head 分支名
- **FR-10**: Discussion 特有字段：category, answer（被标记为答案的评论）

### 2.3 认证

- **FR-11**: 工具必须仅从 `GITHUB_TOKEN` 环境变量获取 Token
- **FR-12**: 工具**不得**提供 `--token` 命令行参数（防止 Shell 历史泄露）
- **FR-13**: 未设置 `GITHUB_TOKEN` 时，以未认证模式请求（60 次/小时限额）
- **FR-14**: 仅支持公开仓库，不处理私有仓库场景

### 2.4 命令行接口

```
issue2md [flags] <url> [output_file]
```

- **FR-15**: `<url>` 为必选位置参数
- **FR-16**: `[output_file]` 为可选位置参数，指定输出文件路径
- **FR-17**: 不指定 `output_file` 时，输出到 stdout
- **FR-18**: 支持的 Flags：

| Flag | 类型 | 默认 | 说明 |
|------|------|------|------|
| `-enable-reactions` | bool | false | 在主体和评论下方追加 Reactions 统计 |
| `-enable-user-links` | bool | false | 将 @username 转为 GitHub 主页链接 |
| `-h` / `--help` | — | — | 显示帮助信息 |

### 2.5 输出格式

- **FR-19**: 输出必须为 GitHub Flavored Markdown
- **FR-20**: 文件头部必须包含 YAML front matter，字段见 4.1 节
- **FR-21**: Discussion 的被接受答案必须使用 `> **✅ Accepted Answer**` 引用块标记
- **FR-22**: 图片/附件保留原始 GitHub URL，不下载
- **FR-23**: 评论之间使用 `---` 分隔线分隔
- **FR-24**: 输出使用 LF (`\n`) 换行

### 2.6 Reactions（可选）

- **FR-25**: 当 `-enable-reactions` 开启时，在主楼和每条评论后追加 Reactions 行
- **FR-26**: 格式为 `> Reactions: 👍 N | 👎 N | 😄 N | 🎉 N | 😕 N | ❤️ N | 🚀 N | 👀 N`

### 2.7 用户链接（可选）

- **FR-27**: 当 `-enable-user-links` 开启时，将正文和评论中的 `@username` 替换为 `[@username](https://github.com/username)`
- **FR-28**: 用户名匹配正则：`@([a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)`（兼容 GitHub 用户名规则）

---

## 3. 非功能性需求 (Non-functional Requirements)

### 3.1 架构

- **NFR-01**: Go 标准库优先，不引入不必要的第三方依赖
- **NFR-02**: 无全局变量，所有依赖通过结构体成员显式注入
- **NFR-03**: URL 解析、API 调用、Markdown 生成三层职责分离

### 3.2 错误处理

- **NFR-04**: 所有错误信息输出到 stderr
- **NFR-05**: 错误信息必须清晰可读，包含具体原因
- **NFR-06**: 退出码：成功 `0`，失败 `1`
- **NFR-07**: 不做自动重试。API 限流时直接透传 GitHub 的错误信息
- **NFR-08**: 所有错误必须使用 `fmt.Errorf("...: %w", err)` 包装

### 3.3 测试

- **NFR-09**: 必须采用表格驱动测试 (Table-Driven Tests)
- **NFR-10**: 遵循 TDD 流程：先写失败测试，再写实现
- **NFR-11**: 测试必须覆盖：URL 解析、Markdown 生成、Discussion Answer 标记

### 3.4 性能

- **NFR-12**: 单个 Issue（含 30 条评论）应在 3 秒内完成
- **NFR-13**: 必须复用 HTTP 连接（keep-alive）

---

## 4. 输出格式示例 (Output Examples)

### 4.1 Issue 输出示例

````markdown
---
title: "Add retry logic to HTTP client"
author: dev-user
state: open
created_at: "2026-01-15T10:30:00Z"
updated_at: "2026-05-01T08:00:00Z"
labels:
  - enhancement
  - help-wanted
url: https://github.com/acme/project/issues/42
assignees:
  - dev-user
milestone: "v2.0"
---

# Add retry logic to HTTP client

We need to add exponential backoff retry logic to the HTTP client used
for external API calls. Currently any transient network error causes an
immediate failure.

```go
// proposed API
client := NewRetryClient(maxRetries: 3, baseDelay: 1*time.Second)
```

---

## Comments

### reviewer-1 (2026-01-16T09:30:00Z)

Should we make the max retries configurable via environment variable?

### dev-user (2026-01-16T10:00:00Z)

Good point, I'll add that to the spec.
````

### 4.2 PR 输出示例

````markdown
---
title: "Fix: handle nil pointer in user cache"
author: fixer-bot
state: merged
created_at: "2026-02-20T14:00:00Z"
updated_at: "2026-02-21T09:00:00Z"
labels:
  - bug
url: https://github.com/acme/project/pull/101
base: main
head: fix/nil-pointer-cache
---

# Fix: handle nil pointer in user cache

Added nil check before accessing user cache entry.

---

## Comments

### reviewer-2 (2026-02-20T15:30:00Z)

Can we add a test case for the nil scenario?

### fixer-bot (2026-02-20T16:00:00Z)

Done, added table-driven test covering nil cache entry.

### reviewer-2 (2026-02-21T08:45:00Z)

LGTM 👍
````

### 4.3 Discussion（含 Accepted Answer）输出示例

````markdown
---
title: "Best practice for error handling in Go?"
author: learner
state: open
created_at: "2026-03-10T08:00:00Z"
updated_at: "2026-03-12T20:00:00Z"
labels: []
url: https://github.com/acme/project/discussions/15
category: Q&A
---

# Best practice for error handling in Go?

What's the recommended approach for error handling in Go? Should I
use custom error types or just fmt.Errorf with wrapping?

---

## Comments

### gopher-expert (2026-03-10T09:00:00Z)

The idiomatic approach is to use `fmt.Errorf("context: %w", err)` for
wrapping. Reserve custom error types for when callers need to
programmatically inspect the error.

### learner (2026-03-10T09:30:00Z)

Thanks! That makes sense. So custom types only when `errors.Is`
or `errors.As` is needed?

> **✅ Accepted Answer**

### gopher-expert (2026-03-10T10:00:00Z)

Exactly. Use `errors.Is` for sentinel errors and `errors.As` for
custom types. The key principle: "Errors are values."

### newbie-dev (2026-03-12T20:00:00Z)

Great discussion, learned a lot!
````

### 4.4 Reactions 可选输出（-enable-reactions 开启时）

在每条内容（主楼或评论）正文之后、分隔线之前追加：

```markdown
> Reactions: 👍 12 | 👎 0 | 😄 3 | 🎉 5 | 😕 0 | ❤️ 2 | 🚀 1 | 👀 8
```

---

## 5. 验收标准 (Acceptance Criteria)

### 5.1 URL 解析测试

| ID | 输入 | 期望结果 |
|----|------|----------|
| TC-01 | `https://github.com/owner/repo/issues/42` | 识别为 Issue, owner=owner, repo=repo, number=42 |
| TC-02 | `https://github.com/owner/repo/pull/101` | 识别为 PR, owner=owner, repo=repo, number=101 |
| TC-03 | `https://github.com/owner/repo/discussions/15` | 识别为 Discussion, owner=owner, repo=repo, number=15 |
| TC-04 | `https://github.com/owner/repo/issues/` | 解析失败，输出错误 |
| TC-05 | `https://gitlab.com/owner/repo/issues/1` | 解析失败，输出 "unsupported host" |
| TC-06 | `not-a-url` | 解析失败，输出错误 |

### 5.2 Markdown 生成测试

| ID | 输入 | 期望结果 |
|----|------|----------|
| TC-07 | Issue API 响应（含 labels, assignees, milestone） | YAML front matter 完整包含所有字段 |
| TC-08 | Issue API 响应（无 milestone） | milestone 字段不出现在 YAML 中 |
| TC-09 | 评论列表（3 条） | 输出按时间正序排列 3 条评论 |
| TC-10 | PR API 响应 | YAML 含 base, head，不含 assignees |
| TC-11 | Discussion 含 accepted answer | 对应评论前有 `> **✅ Accepted Answer**` 标记 |
| TC-12 | 正文含 `@username`，未开 `-enable-user-links` | 保持 `@username` 原样 |
| TC-13 | 正文含 `@username`，开启 `-enable-user-links` | 转换为 `[@username](https://github.com/username)` |
| TC-14 | 开启 `-enable-reactions` | 每条内容和评论后出现 Reactions 统计行 |

### 5.3 集成测试

| ID | 场景 | 期望结果 |
|----|------|----------|
| TC-15 | 公开 Issue URL，不设 `GITHUB_TOKEN` | 成功输出 Markdown |
| TC-16 | 不存在的 Issue URL (404) | stderr 输出错误，退出码 1 |
| TC-17 | 指定 `output_file` | 文件存在且内容正确 |
| TC-18 | `GITHUB_TOKEN` 设置无效值 | API 返回 401，stderr 输出错误，退出码 1 |

---

## 6. 技术规范附录

### 6.1 关键 API 端点

| 资源 | 方法 | 端点 |
|------|------|------|
| Issue 详情 | REST GET | `/repos/{owner}/{repo}/issues/{number}` |
| Issue 评论 | REST GET | `/repos/{owner}/{repo}/issues/{number}/comments` |
| PR 详情 | REST GET | `/repos/{owner}/{repo}/pulls/{number}` |
| PR 评论 | REST GET | `/repos/{owner}/{repo}/issues/{number}/comments` |
| PR Review 评论 | REST GET | `/repos/{owner}/{repo}/pulls/{number}/comments` |
| Discussion | GraphQL POST | `/graphql` |

### 6.2 Discussion GraphQL 查询参考

```graphql
query($owner: String!, $repo: String!, $number: Int!) {
  repository(owner: $owner, name: $repo) {
    discussion(number: $number) {
      title
      body
      author { login }
      createdAt
      updatedAt
      category { name }
      answer { body author { login } createdAt }
      comments(first: 100) {
        nodes {
          body
          author { login }
          createdAt
          reactions { content count }
        }
      }
    }
  }
}
```

### 6.3 项目结构（推荐）

```
cmd/issue2md/main.go     # 入口
internal/
  urlparse/              # URL 解析与类型识别 (FR-01~03)
  github/                # GitHub API 客户端 (FR-04~10, FR-11~14)
  converter/             # Markdown 生成引擎 (FR-19~28)
pkg/
  models/                # 共享数据模型
```
