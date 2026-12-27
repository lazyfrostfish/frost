# Orbit

用 Go 与 [mygo](https://github.com/egoist/mygo) 构建的原生 Go IDE（无 Web 前端）。
界面采用 OpenIDEA 的 Islands 布局：自绘标题栏、工具窗口竖条（Stripe）、岛屿式面板、
底部 Problems / Terminal / Run / TODO / Git、状态栏与 Welcome 页面。所有 UI 与编辑器
都在 Go 进程内运行，不再依赖 Vite、React 或 Node。

## 快速开始

```powershell
# 直接运行（当前目录即工作区）
go run .

# 指定工作区
go run . --root D:\path\to\project
# 或设置 ORBIT_ROOT

# 构建
go build -o bin/orbit.exe .

# 跨平台构建脚本 / GoReleaser
scripts/build-all.ps1
scripts/build-all.sh
goreleaser release --clean

# 无窗口性能基准（Phase 0）
go run . --bench

# 版本号
go run . --version

# 测试
go test ./...
```

需要 Go 1.27.4 或更新版本。Windows 终端使用 ConPTY（完整交互式终端）；Linux/macOS 构建提供
基于管道的命令会话（可运行 shell 命令，不支持伪终端窗口调整）。

打包产物：`scripts/build-all.ps1`（Windows）与 `scripts/build-all.sh`（Linux/macOS）
在 `dist/` 下为 windows/linux/darwin × amd64/arm64 生成可执行文件、`orbit_<os>_<arch>.zip`
压缩包与 `checksums.txt`（SHA-256）；版本可通过 `-Version` 参数或 `VERSION` 环境变量
覆盖，并以 `-ldflags "-X orbit/internal/orbit.Version=..."` 注入。发布/测试流程与
`.github/workflows` 的 CI 说明见 `docs/TESTING.md` 与仓库工作流目录（若已启用）。

### NixOS 与 direnv

启用 Nix 的 `nix-command` 和 `flakes` 后，在 NixOS 配置中加入以下设置。若使用 Home Manager，也可以在用户配置中启用这两个选项并打开所用 shell 的集成。

```nix
programs.direnv = {
  enable = true;
  nix-direnv.enable = true;
};
```

应用配置并重启终端后，在仓库根目录运行以下命令。首次加载会下载依赖，后续进入目录时由 nix-direnv 复用开发环境。

```bash
direnv allow
go test ./...
go run . --root .
```

也可以直接运行 `nix develop`，或用 `nix develop -c go run . --bench` 执行无窗口基准。
开发环境通过 `flake.lock` 固定 nixpkgs，提供 Go、Git 和 Linux 上 mygo 需要的 GTK 4 等动态库。
默认使用与 CI 一致的 `CGO_ENABLED=0`。运行竞态检测需要 C 编译器和 `CGO_ENABLED=1`。

## 功能

- **标题栏与窗口**：无边框自绘标题栏（拖动、双击最大化、最小化 / 最大化 / 关闭）、
  项目徽标与最近项目、Git 分支、运行配置（▶ 运行 / 调试 / 更多）、全局搜索、设置；
  主题菜单支持悬停实时预览。
- **Welcome**：项目导航、最近项目、打开 / 新建 / 克隆仓库、远程开发入口与主题设置。
- **工作台布局**：左右 Stripe 工具窗口与可拖拽分隔条；左侧 项目 / 版本控制 / 结构 /
  搜索，底部 终端 / 运行 / 问题 / TODO / Git，右侧 通知 / AI 助手；布局与尺寸持久化。
- **项目树**：惰性加载、文件类型图标、展开 / 折叠、单击选择、Ctrl 多选、双击打开、
  右键新建 / 重命名 / 删除 / 复制路径 / 在资源管理器中显示；支持外部库、临时文件、
  数据库控制台分组与大纲。
- **编辑器**：多标签与分屏、未保存标记、行号、当前行、语法高亮、自动缩进、括号补全、
  括号着色、缩进参考线、小地图、粘性滚动、Git 变更 gutter（相对 HEAD 增删改）、
  大文件只读预览（>8MB 关闭高亮 / LSP / gutter，>128MB 拒绝打开）。
- **Vim / Neovim / Helix 模式**：Vim 支持 Normal / Insert / Visual / Visual Line、
  操作符与文本对象、寄存器、宏录制回放、`.` 重复、`/` 搜索；Neovim 预设增加
  `<Space>` leader 映射与 `gd` / `K`；Helix 预设提供选择优先的 Normal / Select /
  Insert 模式、`w/e/b` 选择、`x` 行选择、`d/c/y/p`、`i/a/I/A/o/O`、`u/U` 与
  `<Space>` leader。
- **语言服务（LSP）**：gopls、pyright、rust-analyzer、typescript-language-server
  等 161 个 LSP 服务器定义；诊断、补全、悬停、跳转定义、引用、重命名、格式化、
  签名帮助、Inlay Hints、代码操作、工作区符号与服务管理面板。
  - 语言服务状态面板只显示运行中 / 启动中 / 失败的服务器；打开文件时按语言自动
    启动对应 LSP；底部状态栏显示语言服务索引进度条。
  - 语言服务设置页为左右分栏（语言列表 + 详情）并支持搜索；未安装的服务器支持
    **一键安装**（常见语言通过 npm/pip/cargo/go/dotnet 等包管理命令，Phoxite、
    clangd、java-analyzer、ZLS、OLS、ElixirLS、helm-ls、LemMinX 直接从 GitHub
    Release 下载到 `%APPDATA%\Orbit\tools`；其余提供下载页/复制安装说明）。
  - 自定义启动配置（可执行文件 + 启动参数，支持带空格/反斜杠的 Windows 路径）
    位于详情顶部，保存后立即持久化并自动重启对应语言服务。
  - 代码补全弹窗：无标题栏，候选项带图标、前缀高亮，右侧文档面板，底部状态栏
    （匹配数与按键提示）；LSP 未就绪时使用内置离线候选（109 种语言关键字/内置
    函数/代码片段）。
  - 语言定义覆盖 109 种语言（语法高亮、注释规则、运行方式）。
- **Git**：工作区更改、暂存 / 取消暂存 / 丢弃、并排 Diff 与词级高亮、Hunk 暂存、
  Blame、提交图、提交 / 刷新、分支切换与历史。
- **终端与任务**：多标签与分屏终端、终端字体与配置、`.orbit/run.json` 任务、
  运行输出与停止、问题 / TODO 面板。可执行文件的绿色 ▶ 运行按钮显示在对应语言的
  **main 入口方法旁**（Go `func main`、Python `if __name__`/`def main`、Rust
  `fn main`、Java/C#/Kotlin/C/C++/Dart/Swift 等的 main 方法；无显式 main 的脚本
  位于首行），按文件类型（go / python / node / rust / shell 等）选择运行方式，
  点击即可运行当前文件；运行控制台是真实 ConPTY 伪终端，启动后直接键入即可与程序
  交互，无需额外的输入行。
- **代码洞察**：项目搜索、全局搜索替换、TODO 扫描、大纲、自定义语言与 JSON 配置
  （`.orbit/config.json`、快捷键、主题、插件）；**双击 Shift** 打开全局搜索
  （文件 / 符号 / 命令 / 设置 / 最近项目）。
- **快捷打开**：内置 FileFinder（`Ctrl+P`，按文件名与完整路径排序）与 Television
  （`tv files`，`Ctrl+Alt+P`）两种文件查找方式。
- **编辑辅助**：实时模板（输入缩写后按 `Tab` 展开，如 `for`/`fn`/`if`/`main` 等）；
  问题诊断气泡（编辑区行尾内联显示错误/警告并悬停查看信息）；Ctrl+滚轮缩放编辑器
  字号（默认开启，可在设置关闭）；字体选择器（界面 / 编辑器 / 终端字体族）。
- **预览与外观**：Markdown 预览（分栏 / 预览 / 源码切换、TOC、工具栏、代码块与
  表格）；图片（PNG/JPEG/GIF/WebP/BMP 等）、SVG、PDF 与二进制（十六进制）预览；
  未知扩展名按内容嗅探自动选择预览方式（可打开任意文件类型）；背景图片与玻璃
  （半透明）效果设置；可视化主题编辑器与主题导入/导出；编码设置（状态栏实时切换
  UTF-8 / UTF-8 with BOM / UTF-16 / GBK / GB18030 / Big5 / Shift_JIS 等，打开与
  保存保持编码）。
- **系统集成（Windows，HKCU）**：资源管理器中文件/文件夹右键「用 Orbit 打开」、
  文件类型关联，在设置 → 系统集成中一键安装/移除。
- **调试 / 数据库 / HTTP**：DAP 调试会话与调试面板、数据库客户端、HTTP 客户端。
- **远程 / 更新 / 打包**：WSL 与 SSH 会话入口、自动更新清单校验与新版提示、
  GoReleaser 与跨平台构建脚本。

## 快捷键

| 快捷键 | 动作 |
| --- | --- |
| `Ctrl+S` / `Ctrl+Shift+S` | 保存 / 全部保存 |
| `Ctrl+O` | 打开项目文件夹 |
| `Ctrl+P` | 文件查找器 (FileFinder) |
| `Ctrl+Alt+P` | Television 查找文件 |
| `Shift` `Shift` | 全局搜索（双击 Shift） |
| `Tab` | 展开实时模板（输入模板缩写后） |
| `Ctrl` + 滚轮 | 缩放编辑器字号（默认开启） |
| `Ctrl+Shift+F` | 项目搜索 |
| `Ctrl+Shift+P` | 命令面板 |
| `Ctrl+\`` | 切换终端 |
| `F5` / `Shift+F5` | 运行 / 停止 |
| `Ctrl+,` | 设置 |
| `Esc` | 关闭菜单 / 对话框 |

快捷键可在设置中切换预设（默认 / VSCode / Vim 等）并自定义。

## 目录结构

```
main.go                    程序入口（窗口模式、--version、--bench）
internal/appui/            mygo 原生 UI：标题栏、Welcome、工作台、项目树、编辑器、
                           终端、Git、设置、主题、对话框、Vim、插件与面板
  completion*.go           代码补全弹窗 + 离线内置候选
  lsp_ui.go / lsp_settings.go  LSP 状态面板 / 语言服务设置页
  gutter_run.go            行号 gutter 运行按钮（按文件类型运行）
  run_console.go           运行控制台（ConPTY 直接交互）
  background.go            背景图片与玻璃效果
  markdown.go              Markdown 预览 / 分栏 / TOC / 工具栏
  preview*.go              图片 / SVG / PDF / 二进制预览与内容嗅探
  search.go / globalsearch.go  后台文本搜索与双击 Shift 全局搜索
  files.go                 大文件预览、重载与保存
  livetemplates.go         实时模板（Tab 展开）
  integration*.go          Windows 系统集成（资源管理器右键 / 文件关联）
  theme_editor.go          可视化主题编辑器
internal/orbit/            后端服务：项目树、文件读写与编码、搜索、Git、LSP、
                           DAP、数据库、HTTP、更新、远程会话、运行配置
internal/core/             终端 PTY（Windows ConPTY / Unix 管道回退）、搜索、文件工具
internal/textenc/          文本编码检测与转换（UTF-8/BOM、UTF-16、GBK/GB18030、
                           Big5、Shift_JIS、ISO-8859-1、Windows-1252）
internal/term/             终端会话封装
flake.nix / .envrc         Nix 开发环境与 direnv 入口
scripts/                   跨平台构建脚本（build-all.ps1 / build-all.sh）
docs/ROADMAP.md            分阶段路线图与完成状态
docs/UI_GAP.md             UI 差距追踪与验收记录
docs/BENCHMARK.md          性能基准与指标
docs/CONFIGURATION.md      JSON 配置说明
docs/TESTING.md            测试、基准、trace 与手动冒烟步骤
```

## 测试

```powershell
go test ./... -count=1
go vet ./...
```

CI 与手动冒烟步骤见 `docs/TESTING.md`。
