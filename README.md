# 象胥 (Xiangxu) — 词典翻译服务

象胥是一个词典翻译服务，支持通过 CLI 和 HTTP API 两种方式查词。内置 MDX/MDD 格式解析器，架构支持扩展更多词典格式。

## 安装

```bash
# 克隆项目
git clone https://github.com/jiaozhouke/xiangxu.git
cd xiangxu

# 构建（需要 Go 1.22+）
go build -o xiangxu .
```

## 配置

配置文件遵循 XDG 规范，位于 `~/.config/xiangxu/config.toml`：

```toml
# 词典目录路径（必填）
dict_dir = "/home/user/dict"

# HTTP 服务监听地址（仅 server 子命令使用）
addr = ":8080"
```

所有配置项均可通过 CLI 标志覆盖，标志优先级高于配置文件。

## 使用

### CLI 查词

基本用法：

```bash
# 查词，终端彩色输出
xiangxu dict hello --dict-dir /path/to/dicts

# JSON 输出
xiangxu dict hello --json --dict-dir /path/to/dicts

# 指定配置文件
xiangxu dict hello --config ~/.config/xiangxu/config.toml
```

示例输出（终端格式）：

```
=== 现代英汉汉英综合大辞典 ===
hello[ˈheləu, heˈləu]n.1.■表示问候, 惊奇或唤起注意时的用语
Say hello to him for me. (=Tell him " hello " for me.)代我问候他。
```

示例输出（JSON 格式）：

```json
{"query":"hello","results":[{"dict":"现代英汉汉英综合大辞典","definition":"<html>..."}]}
```

支持子串搜索（类似 SQL `LIKE '%keyword%'`），输入"世界"会匹配"世界劳工联合会"、"吉尼斯世界纪录"等所有包含"世界"的词条。

### HTTP 服务

```bash
# 启动服务
xiangxu server --addr :8080 --dict-dir /path/to/dicts

# 指定配置文件
xiangxu server --config ~/.config/xiangxu/config.toml
```

#### API 接口

**查词**

```
GET /translate?q=<词>&format=<html|terminal|text>
```

参数：

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `q` | 查询词（必填） | — |
| `format` | 输出格式 | `html` |

三种格式：

- `html` — 原始 HTML 释义，适合浏览器展示
- `terminal` — 终端风格文本（去除 ANSI 彩色后的纯文本，适合在 JSON 中使用）
- `text` — 纯文本释义，无格式标记

##### 示例

```bash
# 查词，返回 HTML
curl "http://localhost:8080/translate?q=hello&format=html"

# 查词，返回纯文本
curl "http://localhost:8080/translate?q=hello&format=text"

# 查词，返回终端文本
curl "http://localhost:8080/translate?q=hello&format=terminal"

# 查中文，子串匹配
curl "http://localhost:8080/translate?q=世界&format=text"
```

响应格式：

```json
{
  "query": "hello",
  "format": "text",
  "results": [
    {
      "dict": "现代英汉汉英综合大辞典",
      "definition": "hello[ˈheləu, heˈləu]n.1.■表示问候..."
    }
  ]
}
```

**静态资源**

```
GET /static/<词典名>/<资源路径>
```

词典的 `.mdd` 资源文件（CSS、图片、音频等）通过此路由访问。释义 HTML 中引用的资源路径会自动重写。

### 资源文件

象胥支持加载词典的伴生资源文件（如 `.mdd` 中的 CSS、图片、音频）。启动时会自动扫描词典目录下的同名 `.mdd` 文件，其中的 CSS、图片、音频等资源通过 HTTP `/static/` 路由提供。没有 `.mdd` 文件不影响查词功能。

## 词典准备

### 支持的格式

当前内置以下格式解析器，架构支持扩展更多格式：

| 格式 | 说明 |
|------|------|
| **MDX** | MDict 词典文件（词条与释义），原生解析，零外部依赖 |
| **MDD** | MDict 资源文件（CSS、图片、音频等），可选 |
| 更多 | 预留扩展点，可接入其他词典格式 |

### 目录结构

### 目录结构

词典按目录组织，一个目录对应一本词典：

```
/path/to/dicts/
├── 现代英汉汉英综合大辞典/
│   ├── 现代英汉汉英综合大辞典.mdx
│   └── 现代英汉汉英综合大辞典.mdd    # 可选
└── 新世纪汉英大/
    ├── 新世纪汉英大词典.mdx
    ├── 新世纪汉英大词典.png           # 伴生资源
    └── xsjhydcd.css                   # 伴生资源
```

## 编译说明

### Go 版本

需要 Go 1.22 或更高版本。

```bash
# 使用系统默认 Go
go build -o xiangxu .

# 使用指定 Go 版本
GOTOOLCHAIN=local /path/to/go1.22/bin/go build -o xiangxu .
```

### 构建产物

```bash
go build -o xiangxu .     # 单二进制文件，约 11MB
```

## 许可证

Copyright (C) 2026  xiangxu contributors

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
