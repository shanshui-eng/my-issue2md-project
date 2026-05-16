# issue2md — 功能规格说明书

**版本**: v1.0
**生效日期**: 2026-05-16
**状态**: Draft

---

## 1. 概述 (Overview)

`issue2md` 是一个命令行工具，输入一个或多个 GitHub Issue / Pull Request / Discussion 的 URL，将讨论内容转换为 GitHub Flavored Markdown，支持输出到标准输出 (stdout) 或文件。

### 1.1 核心价值

- 将 GitHub 讨论内容归档为可离线阅读、可版本控制的 Markdown
- 聚焦于 **"讨论过程"** 的存档，不关心代码变更
- 支持 stdout 输出，方便管道重定向和其他工具组合

---

## 2. 核心功能 (Core Features)

### 2.1 支持的资源类型

| 类型 | URL 模式 | 关注重点 |
|------|----------|----------|
| Issue | `github.com/<owner>/<repo>/issues/<number>` | 主楼描述 + 所有评论 |
| Pull Request | `github.com/<owner>/<repo>/pull/<number>` | 描述 + Review 评论（**不含 diff/commits**） |
| Discussion | `github.com/<owner>/<repo>/discussions/<number>` | 主楼描述 + 所有评论回复 |

### 2.2 抓取内容

**所有类型共有的必选内容：**
- 标题 (title)
- 作者 (author login)
- 创建时间 (created_at)
- 更新时间 (updated_at) 或关闭时间
- 状态 (state: open / closed / merged)
- 标签 (labels)
- 主楼正文 (body) — 原始 GitHub Flavored Markdown
- 所有评论 (comments)，每条包含：作者、时间、正文

**Issue 特有：**
- Assignees（指派人）
- Milestone（里程碑，可选）

**Pull Request 特有：**
- 合并状态 (merged / not merged)
- 目标分支 (base) 和源分支 (head)

**Discussion 特有：**
- 分类 (category)
- 答案标记 (accepted answer，可选)

### 2.3 可选功能（通过 Flag 控制）

| Flag | 功能 |
|------|------|
| `-r, --reactions` | 在主楼和每条评论下方追加 Reactions 统计汇总 |
| `-l, --linkify-users` | 将正文和评论中的 `@username` 转换为指向 GitHub 主页的可点击链接 |

### 2.4 评论处理

- 默认抓取**所有**评论（自动处理 API 分页）
- 提供 `--max-comments <N>` 参数限制最大评论数
- 评论按时间正序排列

### 2.5 图片处理

- 保留原始 GitHub 图片/附件 URL，**不下载到本地**

---

## 3. CLI 接口 (Command-Line Interface)

### 3.1 命令格式

```
issue2md [flags] <url1> [url2] [url3 ...]
```

无子命令，URL 作为位置参数直接传入。

### 3.2 参数表

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `-o, --output <path>` | string | — | 输出目标。单 URL 时可指定 `.md` 文件路径；多 URL 时须指定目录 |
| `-r, --reactions` | bool | `false` | 在主楼和评论下方追加 Reactions 统计 |
| `-l, --linkify-users` | bool | `false` | 将 `@username` 转换为可点击的 GitHub 主页链接 |
| `--max-comments <N>` | int | `0` (无限制) | 最大评论抓取数 |
| `-c, --concurrency <N>` | int | `5` | 并发抓取数（仅多 URL 时有效） |
| `-f, --file <path>` | string | — | 从文件读取 URL 列表（每行一个） |
| `-v, --verbose` | bool | `false` | 显示详细进度 |
| `-q, --quiet` | bool | `false` | 安静模式，抑制进度输出 |
| `--config <path>` | string | `.issue2md.yaml` | 配置文件路径 |
| `-h, --help` | — | — | 显示帮助信息 |

### 3.3 输出行为

| 场景 | 行为 |
|------|------|
| 单 URL，无 `-o` | 输出到 **stdout** |
| 单 URL，`-o foo.md` | 写入 `foo.md` |
| 单 URL，`-o ./dir/` | 写入 `./dir/<owner>/<repo>/<type>/<number>.md` |
| 多 URL，无 `-o` | 写入当前目录，按目录结构自动组织 |
| 多 URL，`-o ./dir/` | 写入 `./dir/`，按目录结构自动组织 |

### 3.4 进度输出

进度信息输出到 **stderr**（不污染 stdout）。

默认模式（非 `-q`）：

```
  [1/3] owner/repo#123 ... ✓
  [2/3] owner/repo#456 ... ✓
  [3/3] owner/repo#999 ... ✗ 404 Not Found

Done. 2 succeeded, 1 failed.

Failures:
  https://github.com/owner/repo/issues/999 — 404 Not Found
```

### 3.5 输入方式

三种来源的 URL 自动合并：

1. **命令行参数**: `issue2md https://github.com/a/b/issues/1 https://github.com/a/b/pull/2`
2. **stdin 管道**: `echo "https://..." | issue2md`
3. **文件**: `issue2md -f urls.txt`

---

## 4. 输出规范 (Output Specification)

### 4.1 目录结构（当输出到目录时）

```
<output-dir>/
└── <owner>/
    └── <repo>/
        ├── issues/
        │   └── <number>.md
        ├── pulls/
        │   └── <number>.md
        └── discussions/
            └── <number>.md
```

- 目标文件已存在时：**直接覆盖**
- 中间目录不存在时：**自动创建**

### 4.2 Markdown 文件格式

```markdown
---
title: "Issue Title Here"
author: username
state: open
created_at: "2026-01-15T10:30:00Z"
updated_at: "2026-05-01T08:00:00Z"
labels:
  - bug
  - help-wanted
url: https://github.com/owner/repo/issues/123
assignees:                # Issue 特有
  - user1
milestone: "v2.0"         # Issue 特有 (可选)
base: main                # PR 特有
head: feature/foo         # PR 特有
category: General         # Discussion 特有
answer_accepted: true     # Discussion 特有 (可选)
---

# Issue Title Here

原始正文内容（GitHub Flavored Markdown）

---

## Comments

### username1 (2026-01-15T12:00:00Z)

评论正文...

### username2 (2026-01-16T09:30:00Z)

评论正文...
```

### 4.3 Reactions 可选输出格式（`-r` 开启时）

在主楼和每条评论内容下方追加：

```
> Reactions: 👍 5 | 👎 1 | 😄 3 | 🎉 2 | 😕 0 | ❤️ 4 | 🚀 1 | 👀 2
```

### 4.4 用户链接格式（`-l` 开启时）

```
[@username](https://github.com/username)
```

---

## 5. 配置文件 (Configuration)

### 5.1 文件位置

默认读取当前目录下的 `.issue2md.yaml`，可通过 `--config` 指定。

### 5.2 支持的配置项

```yaml
# .issue2md.yaml
output: "./archived-issues"   # 默认输出目录/文件
concurrency: 3                # 默认并发数
max_comments: 50              # 默认最大评论数 (0=无限制)
reactions: true               # 默认是否输出 reactions
linkify_users: true           # 默认是否转换 @username 为链接
quiet: false                  # 是否默认安静模式
```

### 5.3 优先级

命令行参数 > 配置文件 > 内置默认值

---

## 6. 认证与速率限制 (Authentication & Rate Limiting)

### 6.1 v1 策略

- 仅支持**公有仓库** (public repositories)
- 默认使用**未认证**的 GitHub REST API v3 请求
- 可选：通过 `GITHUB_TOKEN` 环境变量传入 Personal Access Token
- 检测到 Token 存在时自动携带于 HTTP 请求头

### 6.2 速率限制处理

- 未认证：60 次/小时；认证后：5000 次/小时
- 检测到 HTTP 429 (Rate Limit Exceeded)：
  1. 读取 `X-RateLimit-Reset` 响应头
  2. 计算等待秒数
  3. 向 stderr 输出：`Rate limited. Waiting <N>s until reset...`
  4. 等待后自动重试
- 最多重试 **3 次**，仍失败则报错退出

---

## 7. 错误处理 (Error Handling)

### 7.1 错误类型与行为

| 错误场景 | 行为 |
|----------|------|
| 无效 URL（非 GitHub 格式） | 向 stderr 打印错误，跳过，继续处理下一个 |
| 资源不存在 (404) | 向 stderr 打印错误，跳过，继续处理下一个 |
| 私有仓库 (404/403) | 向 stderr 打印错误，提示可能需要 Token，跳过 |
| 网络错误（超时、DNS 等） | 向 stderr 打印错误，跳过，继续处理下一个 |
| 速率限制 (429) | 自动等待后重试（见 6.2） |
| 文件写入失败 | 向 stderr 打印错误，跳过，继续处理下一个 |

### 7.2 批量汇总

全部处理完后，向 stderr 打印汇总及失败列表。

### 7.3 退出码

- `0`: 全部成功
- `1`: 部分或全部失败

---

## 8. 技术约束

- **语言**: Go >= 1.24
- **依赖**: 标准库优先（`net/http`, `encoding/json`, `html/template` 等）
- **API**: GitHub REST API v3 (`api.github.com`)
- **架构**: 无全局变量，依赖通过结构体显式注入
- **测试**: 表格驱动测试优先，TDD 流程

### 8.1 关键 API 端点

| 资源 | 端点 |
|------|------|
| Issue | `GET /repos/{owner}/{repo}/issues/{number}` |
| Issue Comments | `GET /repos/{owner}/{repo}/issues/{number}/comments` |
| PR | `GET /repos/{owner}/{repo}/pulls/{number}` |
| PR Review Comments | `GET /repos/{owner}/{repo}/pulls/{number}/comments` |
| Discussion | `POST /graphql` (GitHub GraphQL API v4) |

---

## 9. 非功能需求

### 9.1 性能

- 单个 Issue（含 30 条评论）应在 3 秒内完成
- 并发模式下 10 个 URL 应在 10 秒内完成

### 9.2 兼容性

- 支持 Windows / Linux / macOS
- 输出文件使用 LF (`\n`) 换行符

---

## 10. v1 不做（Out of Scope）

- GitLab / Gitee 等其他平台
- PR 的完整 diff 或 commits 历史
- 图片/附件下载到本地
- `#123` Issue 引用自动转换链接
- 自定义输出模板
- Webhook / 监听模式
- CI/CD 集成 (GitHub Actions)
- 增量更新（只抓新增评论）
- 数据库存储
- **Web UI**（记录为未来用户故事）

---

## 11. 未来用户故事 (Future User Stories)

- **Web UI**: 提供一个 Web 界面，用户可以在浏览器中输入 URL，在线预览 Markdown 并下载
- **多平台支持**: 扩展支持 GitLab、Gitee 等平台
- **自定义模板**: 允许用户自定义 Markdown 输出模板
