# issue2md — 实现报告

**版本**: v1.0
**日期**: 2026-05-17
**状态**: MVP 完成

---

## 1. 概述

`issue2md` 是一个命令行工具，将 GitHub Issue / Pull Request / Discussion 的 URL 转换为结构化的 Markdown 文件。聚焦于**讨论过程的归档**，不关心代码变更。

### 核心指标

| 指标 | 数值 |
|------|------|
| 外部依赖 | 1 个 (`google/go-github`) |
| Go 源文件 | 12 个 |
| 单元测试 | 24 个 (全部通过) |
| 二进制大小 | ~9.8 MB |

---

## 2. 使用说明

### 2.1 安装与构建

```bash
# 克隆项目后
go mod tidy
make build
# 或: go build -o issue2md ./cmd/issue2md/
```

### 2.2 基本用法

```
issue2md [flags] <url> [output_file]
```

#### 输出到标准输出 (stdout)

```bash
./issue2md https://github.com/golang/go/issues/1
```

#### 输出到文件

```bash
./issue2md https://github.com/golang/go/issues/1 golang-issue-1.md
```

#### 管道重定向

```bash
./issue2md https://github.com/golang/go/issues/1 > my-notes.md
```

### 2.3 支持的 URL 类型

| 类型 | URL 格式 | 示例 |
|------|----------|------|
| Issue | `github.com/<owner>/<repo>/issues/<N>` | `./issue2md https://github.com/golang/go/issues/1` |
| Pull Request | `github.com/<owner>/<repo>/pull/<N>` | `./issue2md https://github.com/golang/go/pull/2` |
| Discussion | `github.com/<owner>/<repo>/discussions/<N>` | `./issue2md https://github.com/golang/go/discussions/3` |

工具自动从 URL 结构识别资源类型，无需手动指定。

### 2.4 命令行参数

| 参数 | 说明 |
|------|------|
| `-enable-reactions` | 在主楼和每条评论后追加 Reactions 统计行 (👍 👎 😄 🎉 😕 ❤️ 🚀 👀) |
| `-enable-user-links` | 将 `@username` 转换为 `[@username](https://github.com/username)` 可点击链接 |
| `-h` | 显示帮助信息 |

#### 示例

```bash
# 开启 Reactions 统计
./issue2md -enable-reactions https://github.com/golang/go/issues/1

# 开启用户链接转换
./issue2md -enable-user-links https://github.com/golang/go/issues/1

# 两个功能同时开启
./issue2md -enable-reactions -enable-user-links https://github.com/golang/go/issues/1
```

### 2.5 认证 (可选)

通过环境变量 `GITHUB_TOKEN` 传入 Personal Access Token 以提升 API 限额：

```bash
# 未认证: 60 次/小时
./issue2md https://github.com/some/repo/issues/1

# 使用 Token: 5000 次/小时
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
./issue2md https://github.com/some/repo/issues/1
```

Token 仅通过环境变量获取，不提供命令行参数，防止 Shell 历史泄露。

### 2.6 输出格式

```markdown
---
title: Add retry logic to HTTP client
author: dev-user
state: open
created_at: 2026-01-15T10:30:00Z
updated_at: 2026-05-01T08:00:00Z
labels:
  - enhancement
  - help-wanted
url: https://github.com/acme/project/issues/42
assignees:
  - dev-user
milestone: v2.0
---

# Add retry logic to HTTP client

We need to add exponential backoff retry logic...

---

## Comments

### reviewer-1 (2026-01-16T09:30:00Z)

Should we make this configurable?

---

### dev-user (2026-01-16T10:00:00Z)

Good point, I'll add that to the spec.
```

#### Discussion 特别标记

被标记为 Accepted Answer 的评论会显示：

```markdown
> **✅ Accepted Answer**

### gopher-expert (2026-03-10T09:00:00Z)

The idiomatic approach is to use...
```

---

## 3. 技术实现

### 3.1 项目结构

```
cmd/issue2md/main.go           # CLI 入口，参数解析，流程编排
internal/
  urlparse/parse.go             # GitHub URL 解析与类型识别
  urlparse/parse_test.go        # 9 个表格驱动测试
  github/client.go              # API 客户端 (NewClient + Fetch 分发)
  github/issue.go               # Issue/PR REST API 调用
  github/discussion.go          # Discussion GraphQL API 调用
  github/types.go               # GraphQL 请求/响应类型
  github/client_test.go         # 集成测试 (httptest + fixture)
  github/testdata/*.json        # 6 个 API 响应 fixtures
  converter/converter.go        # Markdown 渲染引擎
  converter/frontmatter.go      # YAML front matter 生成
  converter/converter_test.go   # 12 个表格驱动测试
pkg/models/models.go            # 共享数据模型 (6 个类型)
Makefile                        # build / test / vet / clean
```

### 3.2 数据流

```
URL 输入
  │
  ▼
urlparse.Parse()
  │  ParsedURL{Owner, Repo, Type, Number}
  ▼
github.Client.Fetch()
  │  REST (Issues/PullRequests) 或 GraphQL (Discussions)
  ▼
models.IssueData{Title, Body, Comments, Labels, ...}
  │
  ▼
converter.Convert()
  │  YAML front matter + Markdown 正文 + Comments
  ▼
stdout 或 文件
```

### 3.3 技术选型

| 决策 | 选择 | 理由 |
|------|------|------|
| HTTP 客户端 | `net/http` (标准库) | 宪法 1.2 — 标准库优先 |
| GitHub REST API | `google/go-github` v68 | 官方维护，自动处理分页/认证 |
| GitHub GraphQL | 手写 `net/http` + JSON | 仅 1 个查询，不引入额外依赖 |
| Markdown 生成 | `strings.Builder` + `fmt` | 宪法 1.3 — 手写 ~150 行胜于引入依赖 |
| YAML 生成 | 手写 `fmt.Fprintf` | Front matter 极简单 |
| CLI 参数 | `flag` 标准库 | 2 个 bool flag + 位置参数 |

### 3.4 测试策略

```
┌──────────────────────────┐
│  urlparse: 9 纯函数测试   │  ← 表格驱动，无外部依赖
├──────────────────────────┤
│  github: 3 fixture 测试   │  ← httptest.Server + 录制 JSON
├──────────────────────────┤
│  converter: 12 纯函数测试 │  ← 给定 IssueData，验证输出
└──────────────────────────┘
```

测试覆盖率：URL 解析 9 个 + API 客户端 3 个 + 转换器 12 个 = **24 个测试用例**。

---

## 4. v1 功能边界

### 已实现

- Issue / Pull Request / Discussion 三种资源类型
- URL 自动识别（无需手动指定类型）
- 标题、作者、时间、状态、标签、正文、评论
- YAML front matter (兼容 Hugo/Jekyll)
- `-enable-reactions` 可选 Reactions 统计
- `-enable-user-links` 可选 @username 链接转换
- `GITHUB_TOKEN` 环境变量认证
- Discussion Accepted Answer 标记
- PR 描述 + 评论（不含 diff）
- 评论按时间正序排列
- stdout 输出 + 文件输出
- 清晰 stderr 错误 + 退出码

### 未实现 (v2+)

- 批量 URL 处理 / 并发抓取
- GitLab / Gitee 等平台
- PR 完整 diff / commits
- 图片下载到本地
- `#123` 引用转链接
- 自定义输出模板
- 配置文件 (`.issue2md.yaml`)
- Web UI

---

## 5. 用法速查

```bash
# 构建
make build

# 运行测试
make test

# 基本用法
./issue2md https://github.com/<owner>/<repo>/issues/<N>

# 带可选功能
./issue2md -enable-reactions -enable-user-links https://github.com/<owner>/<repo>/issues/<N>

# 输出到文件
./issue2md https://github.com/<owner>/<repo>/issues/<N> output.md

# 使用 Token (提升限额)
GITHUB_TOKEN=ghp_xxx ./issue2md https://github.com/<owner>/<repo>/issues/<N>
```
