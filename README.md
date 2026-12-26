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

需要 Go 1.27+。Windows 终端使用 ConPTY（完整交互式终端）；Linux/macOS 构建提供
基于管道的命令会话（可运行 shell 命令，不支持伪终端窗口调整）。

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
- **语言服务（LSP）**：gopls、pyright、rust-analyzer、typescript-language-server；
  诊断、补全、悬停、跳转定义、引用、重命名、格式化、签名帮助、Inlay Hints、
  代码操作、工作区符号与服务管理面板。
- **Git**：工作区更改、暂存 / 取消暂存 / 丢弃、并排 Diff 与词级高亮、Hunk 暂存、
  Blame、提交图、提交 / 刷新、分支切换与历史。
- **终端与任务**：多标签与分屏终端、终端字体与配置、`.orbit/run.json` 任务、
  运行输出与停止、问题 / TODO 面板。可执行文件行号旁带绿色 ▶ 运行按钮，
  点击即可运行当前文件；运行面板是真实伪终端（ConPTY），启动后直接键入即可与
  程序交互，无需额外的输入行。
- **代码洞察**：项目搜索、全局搜索替换、TODO 扫描、大纲、自定义语言与 JSON 配置
  （`.orbit/config.json`、快捷键、主题、插件）。
- **快捷打开**：内置 FileFinder（`Ctrl+P`，按文件名与完整路径排序）与 Television
  （`tv files`，`Ctrl+Alt+P`）两种文件查找方式。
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
internal/orbit/            后端服务：项目树、文件读写与编码、搜索、Git、LSP、
                           DAP、数据库、HTTP、更新、远程会话、运行配置
internal/core/             终端 PTY（Windows ConPTY / Unix 管道回退）、搜索、文件工具
internal/textenc/          文本编码检测与转换（UTF-8/BOM、UTF-16、GBK/GB18030、
                           Big5、Shift_JIS、ISO-8859-1、Windows-1252）
internal/term/             终端会话封装
docs/ROADMAP.md            分阶段路线图与完成状态
docs/BENCHMARK.md          性能基准与指标
docs/CONFIGURATION.md      JSON 配置说明
```

## 测试

```powershell
go test ./...
go vet ./...
```
