# Orbit

用 Go（[mygo](https://github.com/egoist/mygo) 窗口 + 后端服务）与 TypeScript / React 前端构建的 Go IDE。
界面还原 OpenIDEA 的 Islands 布局：无边框自绘标题栏、工具窗口竖条（Stripe）、岛屿式面板、
底部 Problems / Terminal / Run / TODO、状态栏面包屑，以及带最近项目列表的 Welcome 页面。

## 快速开始

```powershell
npm install              # 首次安装前端依赖

# 开发（Vite HMR + mygo 窗口）
go tool mygo dev

# 构建可执行文件（build/windows-amd64/Orbit.exe）
go tool mygo build

# 只构建前端 / 类型检查
npm run build:web
npm run typecheck

# 直接运行（当前目录即工作区）
go run .

# 指定工作区
go run . --root D:\path\to\project
# 或设置 ORBIT_ROOT

# 重新生成 Go -> TS 绑定（修改 internal/orbit 的服务方法后）
go tool mygo generate
```

需要 Go 1.27+、Node 22+ 与 Windows 桌面会话。图标与配色取自 OpenIDEA（MIT）的 ExpUI 图标集与 Islands Dark tokens。

## 功能

- **窗口**：无边框 + 自绘标题栏（拖动、双击最大化、最小化 / 最大化 / 关闭）。
  首次启动按主屏工作区 86% 自适应尺寸（最大 1280×800），不会超出笔记本屏幕。
- **标题栏**：☰ 主菜单（点击后整条变为 文件 / 编辑 / 视图 / 导航 / 代码 / 重构 / 构建 / 运行 / Git / 工具 / 窗口 / 帮助 经典菜单栏）、项目徽标（弹出最近项目面板）、Git 分支、居中的运行配置（▶ 运行 / 调试 / 更多）、新建任务、搜索、设置与窗口按钮。
- **Welcome**：左侧 240px 导航（项目 / 自定义，底部齿轮），项目搜索、新建项目 / 打开 / 克隆仓库 / 远程开发、最近项目列表（双击打开、右键移除、清空），空状态引导卡片与 Ctrl+O 提示；自定义页含颜色主题、强调色、字体、按键映射与启动选项。
- **工具窗口**：左右细条（Stripe）切换；岛屿式网格 + 可拖拽分隔条（左侧 项目 / 版本控制 / 结构，底部 运行 / 终端 / 问题 / Git，右侧 通知 / AI 助手）。
- **项目树**：根节点项目名 + 路径、文件类型图标、展开/折叠、选中、右键菜单（新建/重命名/删除/复制路径/在资源管理器中显示），惰性加载树由 Go 端提供。
- **编辑器**：多标签页、未保存标记、行号与当前行高亮、语法高亮、自动缩进、Tab/Enter 智能缩进、跳转到问题行、函数/符号浮动标记、脏文件关闭确认。
- **底部面板**：问题（`go vet` + 实时诊断）、终端（执行命令）、运行（运行配置输出，支持停止）、TODO（扫描 TODO / FIXME / HACK）、Git（工作区更改）。
- **状态栏**：项目与文件面包屑、问题计数、光标位置、行尾、编码、缩进、只读标记。
- **对话框与菜单**：新建文件 / 文件夹 / 重命名 / 删除确认 / 关于，标题栏与工具窗口的下拉菜单、右键上下文菜单。

## 快捷键

| 快捷键 | 动作 |
| --- | --- |
| `Ctrl+S` / `Ctrl+Shift+S` | 保存 / 全部保存 |
| `Ctrl+O` | 打开项目文件夹 |
| `Ctrl+P` | Project 工具窗口 |
| `Ctrl+F` | Search 工具窗口 |
| `Ctrl+\`` | 切换 Terminal |
| `F5` / `Shift+F5` | 运行 / 停止 |
| `Esc` | 关闭菜单 / 对话框 |

## 目录结构

```
main.go                 mygo 窗口与应用入口（绑定 internal/orbit 服务）
internal/orbit/         Go 后端：项目树、文件读写、搜索、Git、诊断、TODO、命令执行
mygo.config.ts          mygo 项目配置（Vite dev / 构建 / 绑定生成）
src/mygo.ts             由 `go tool mygo generate` 生成的类型化绑定
src/actions.ts          前端动作层（打开项目/文件、保存、搜索、运行、菜单、对话框…）
src/store.ts            基于 useSyncExternalStore 的全局状态
src/components/         标题栏、Welcome、工具窗口网格、项目树、搜索、Git、编辑器、底部面板、状态栏
src/ui/                 图标（ExpUI）、高亮、菜单、对话框、工具函数
src/styles/             OpenIDEA tokens / 全局样式 / 字体
src/openidea.css        Islands 布局样式（标题栏、竖条、岛屿、树、编辑器、状态栏、Welcome、菜单）
src/workbench.css       工作台布局与组件样式
public/fonts/           Inter / JetBrains Mono 字体
```

## 测试

```powershell
go test ./...
```
