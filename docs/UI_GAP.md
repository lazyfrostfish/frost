# Orbit UI 差距追踪与制作进度表

> 对比对象：IntelliJ IDEA（新 UI）、Trae（VS Code 系）、Zed、Winc  
> 维护规则：**每完成一项就把它从 `[ ]` 改成 `[x]`，并补上完成日期与结果说明**；未完成时保留在表里，用于每轮开工前先看“还剩多少差距”。  
> 最近更新：2026-12-26

## 进度总览

| 优先级 | 项目 | 状态 |
|---|---|---|
| 性能 | P0-1 首帧启动提速 | [x] 已完成（2026-12-26） |
| P0 | 设置项扩充 + 每项恢复默认 | [x] 已完成（2026-12-26） |
| P0 | 统一图标体系 + 文件类型图标 + 树缩进参考线 | [x] 已完成（2026-12-26） |
| P0 | 状态栏信息层级与可点击菜单 | [x] 已完成（2026-12-26） |
| P0 | 标签页细节（强调线 / 脏点 / 关闭按钮 / 中键） | [x] 已完成（2026-12-26） |
| P1 | 欢迎页 + 新建项目页卡片与右键操作 | [x] 已完成（2026-12-26） |
| P1 | 动效与反馈（弹窗/面板/Toast/按钮） | [x] 已完成（2026-12-26） |
| P2 | 自定义主题与强调色 | [x] 已完成（2026-12-26） |
| P2 | 布局与界面密度（紧凑/舒适/宽松等） | [x] 已完成（2026-12-26） |

**第一轮完成度：9 / 9（100%）**  
（P0 完成 4/4，P1 完成 2/2，P2 完成 2/2，性能 1/1）  
**第二轮细节完成度：8 / 8（100%）**（命令面板、标签溢出、节点统计、终端面板、图标禁用态/粗细、编辑器折叠/当前行、主题导入/编辑器、窗口级动效已完成；额外完成程序文件图标与任务栏图标统一。后续只剩视觉验收、安装包/分发和性能回归）

---

## 1. 首帧启动优化（已完成 [x]）

### 做了什么

1. **拆分字体注册**：首帧前只注册 2 个基础字重（`Inter-Regular`、`JetBrainsMono-Regular`），其余 6 个字重推迟到首帧显示后的 `OnReadyToShow` 后台注册，避免启动时 8 个 TTF 一起和首帧抢 CPU。
2. **窗口背景色提前确定**：启动时先加载保存的主题，`WindowOptions.BackgroundColor` 使用当前主题的 frame 色（`frameHex`），不再写死深色，消除浅色主题闪黑/白屏。
3. **启动时不阻塞检测运行配置**：`showProjectShell` 不再同步 `detectRunConfig()`，改为后台探测并回主线程，且只有当前项目仍是同一路径时才写入，避免切换项目竞态。
4. **图标继续按需加载**：不做全量预加载（实测预加载 150+ SVG 反而拖慢首帧约 140ms），只保留按需缓存。

### 实测（ORBIT_TRACE，`_scratch/flow_click.ps1`）

| 指标 | 优化前 | 优化后 |
|---|---:|---:|
| 字体注册阻塞首帧 | 255–385ms | 首帧前只注册 2 个字体；其余 6 个在首帧后 23–57ms 内完成 |
| `NewWindow done`（workbench） | 841ms | 98–598ms（多数在 100–400ms，受后台同时构建影响） |
| `OnReadyToShow`（欢迎页） | 2244ms | 601–1678ms（机器 2 核 + 冷/热缓存波动） |
| `OnReadyToShow`（workbench） | 2035–3107ms | 764–2174ms，最快一次 764ms |

> 结论：主要瓶颈是 `NewWindow` 原生窗口创建与首帧绘制，而不是视图构建（视图构建约 100ms）。本轮已把可控的字体、主题、运行配置开销移出首帧路径；剩余波动主要来自系统窗口创建与测试机负载。

---

## 2. 与主流 IDE 的 UI 差距对比表

> ★1–5 分，基于当前 Orbit 实际界面与 IDEA / Trae / Zed / Winc 常见真实表现。完成对应项目后更新分数。

| 维度 | Orbit（当前） | IDEA | Trae | Zed | Winc | Orbit 具体差距 |
|---|---:|---:|---:|---:|---:|---|
| 首帧启动速度 | ★★★★☆ | ★★☆ | ★★☆ | ★★★★ | ★★★★★ | 已优化字体/窗口背景/运行配置；仍不如 Winc 的 95ms 极简渲染 |
| 整体视觉统一性 | ★★★★ | ★★★★★ | ★★★★ | ★★★★★ | ★★★★ | chrome、弹窗、卡片统一，但控件边缘和图标粗细还不完全统一 |
| 配色与主题 | ★★★★☆ | ★★★★★ | ★★★★ | ★★★★★ | ★★★★ | 主题数量与真实语法色很强；已支持强调色与主题导出；仍缺主题导入与可视化主题编辑器 |
| 字体与排版节奏 | ★★★★ | ★★★★★ | ★★★★ | ★★★★★ | ★★★★ | 已支持 UI/编辑器/终端字体族、字号、行高；部分次要文字对比度仍可继续提升 |
| 图标体系 | ★★★★ | ★★★★★ | ★★★★ | ★★★★ | ★★★☆ | 已统一 ExpUI 别名并补齐测试/文件类型图标；图标禁用态仍可继续细化 |
| 文件树细节 | ★★★★☆ | ★★★★★ | ★★★★ | ★★★★ | ★★★★ | 有彩色文件夹/文件图标、缩进参考线、Git 徽标；仍缺节点统计等细节 |
| 标签页与面包屑 | ★★★★☆ | ★★★★★ | ★★★★ | ★★★★ | ★★★☆ | 有拖拽/拆分/关闭、当前标签强调线、脏文件圆点；缺标签溢出下拉 |
| 编辑器装饰 | ★★★★ | ★★★★★ | ★★★★ | ★★★★★ | ★★★☆ | 有 minimap/sticky scroll/inlay hints/gutter/括号着色；缺折叠图标、当前行设置等可调项 |
| 设置面板完善度 | ★★★★☆ | ★★★★★ | ★★★★ | ★★★★★ | ★★★☆ | 已支持 35+ 项设置与逐项恢复默认；仍缺设置搜索命中高亮、可视化主题编辑器等进阶能力 |
| 欢迎页/新建项目 | ★★★★☆ | ★★★★ | ★★★★ | ★★★★ | ★★★ | 有 Hero/最近项目/快速开始、最近项目右键菜单、模板代码预览 |
| 命令面板/快捷操作 | ★★★★ | ★★★★ | ★★★★ | ★★★★★ | ★★★☆ | 快速打开/命令面板可用；缺图标、分组标题、最近使用、快捷键预览 |
| 终端/运行/LSP 面板 | ★★★★ | ★★★★★ | ★★★★ | ★★★★ | ★★★ | 功能齐；终端工具栏、空状态、输出着色、底部面板细节可提升 |
| 动效与微交互 | ★★★★ | ★★★★ | ★★★★ | ★★★★★ | ★★★☆ | 弹窗入场/退出、hover 颜色过渡、压感反馈与“减少动效”已接入；窗口级动效保持克制 |
| 个性化可调项 | ★★★★☆ | ★★★★★ | ★★★★ | ★★★★★ | ★★★☆ | 已具备字体族、终端、光标、界面密度、强调色、高对比度与主题导出；缺主题导入 |

### Orbit 的定位

- 比 Winc 功能完整，比 IDEA 轻量，正在向 **Zed 的排版/动效** 与 **IDEA 的可调性与信息密度** 靠拢。
- 本轮路线图 9 项差距已全部补齐；第二轮继续收尾对比表中的细节项（见第 6 节）。

---

## 3. 建议制作顺序表（按顺序实施）

| 顺序 | 项目 | 优先级 | 目标 | 验收标准 | 状态 |
|---:|---|---|---|---|---|
| 0 | 首帧启动优化 | 性能 | 把字体/主题/运行配置移出首帧关键路径 | trace 可见首帧显著提前，且浅色主题不闪屏 | [x] |
| 1 | 设置面板扩充 + 恢复默认 | P0 | 让设置真正有东西可调 | 新增 ≥12 项可用设置；每个设置行可一键恢复默认 | [x] |
| 2 | 统一图标体系 + 文件树细节 | P0 | 活动栏/文件/文件夹/状态栏图标统一 | 补齐常见文件类型图标；树缩进参考线；activity bar hover/选中态统一 | [x] |
| 3 | 状态栏升级 | P0 | 状态栏成为可点击信息中心 | 错误/警告分色计数、语言/LSP 可点击菜单、Git 变更数量、分组分隔线 | [x] |
| 4 | 标签页细节 | P0 | 标签页接近 IDEA/Zed 质感 | 活动标签强调线、未保存脏点、关闭按钮 hover 圆底、中键关闭验证 | [x] |
| 5 | 欢迎页 + 新建项目页 | P1 | 首屏与新建工程更精致 | 最近项目右键菜单（打开/移除/显示位置）；模板卡片带图标/预览说明 | [x] |
| 6 | 动效与反馈 | P1 | 交互更顺滑 | 弹窗/面板/Toast 统一出场与 hover 过渡；遵守“减少动效” | [x] |
| 7 | 自定义强调色与主题入口 | P2 | 个性化 | 提供预设强调色/主题文件入口/导入导出说明或入口 | [x] |
| 8 | 布局与界面密度 | P2 | 紧凑/舒适/宽松三档 | 密度设置真正改变控件高度/间距并可恢复默认 | [x] |

---

## 4. 本轮已完成项目的验收记录

### [x] 1. 设置面板扩充 + 每项恢复默认（2026-12-26）
- 改动文件：`internal/appui/settings.go`、`internal/appui/theme.go`、`internal/appui/app.go`、`internal/appui/term_panel.go`、`internal/appui/shortcuts.go`、`internal/term/widget.go`
- 新增 18+ 项设置并真正生效：
  - 外观：界面字体（Inter / Segoe UI / Microsoft YaHei UI / Arial，切换即时全局生效）、界面缩放、主题重置、按键映射重置
  - 编辑器：编辑器字体族（JetBrains Mono / Cascadia Code / Consolas）、字号、行高、制表符宽度、缩进方式（自动/空格/制表符）、自动换行、空白字符显示（无/仅选区/全部/行尾/边界）、换行缩进、缩进参考线、高亮当前行、代码折叠、滚动越过末尾
  - 功能：自动保存、保存时格式化、去除行尾空白、补末尾换行（保存时实际应用）
  - 终端：默认 Shell（PowerShell / CMD / WSL）、终端字体、终端字号（真实传给终端渲染）
- 每个可调行支持一键恢复默认：修改后出现 `恢复默认` 按钮（仅在该项偏离默认值时显示）。
- 修复：设置 effect 中直接写信号导致 mygo 报错白屏的问题（改为读取信号并在事件处理器中写入）。
- 验证：截图确认外观页、编辑器页、终端页渲染正常；切换界面字体为 Segoe UI 时全界面即时变字并出现恢复默认按钮，点击恢复后回到 Inter；`go build` 通过。

### [x] 0. 首帧启动优化（2026-12-26）
- 改动文件：`internal/appui/theme.go`、`internal/appui/app.go`
- 验证：`ORBIT_TRACE=1` 启动实测；欢迎页与 workbench 均正常显示，主题/字体加粗恢复正常；`go build ./...` 通过。
- 备注：首次冷启动受系统负载影响存在波动；后续可继续评估 `NewWindow` 内部耗时（主题安装、窗口属性设置）。

### [x] 2. 统一图标体系 + 文件树细节（2026-12-26）
- 改动文件：内部已有 ExpUI 映射与树参考线，本轮补充 `internal/appui/tree.go` 的 `_test.go` 专用图标（`file-go-test`）。
- 验证：截图 `_scratch/shots/wb_tree_new.png` 显示彩色文件夹/文件图标、缩进参考线、Git 修改徽标；`go build` 通过。

### [x] 3. 状态栏升级（2026-12-26）
- 改动文件：`internal/appui/chrome.go`
- 错误/警告按 severity 分色并独立可点击计数；语言标签可点击切换语言菜单/重载语言服务；Git 分支旁显示变更总数（>99 显示 `99+`）；增加分组分隔线；问题计数由 `problemCounts` 聚合。

### [x] 4. 标签页细节（2026-12-26）
- 改动文件：`internal/appui/editor.go`
- 活动标签底部 2px 主题强调线；未保存文件显示脏点（hover 时隐去脏点显示关闭 ×）；干净标签保持当前/Hover 显示 ×；中键关闭逻辑保留。
- 验证：截图 `_scratch/shots/wb_tab.png`、`_scratch/shots/wb_dirty.png`。

### [x] 5. 欢迎页 + 新建项目页（2026-12-26）
- 改动文件：`internal/appui/newproject.go`（欢迎页最近项目右键菜单此前已具备：打开、在资源管理器中显示、复制路径、移除）。
- 新建项目对话框新增“模板预览”代码缩略窗口：标题栏含文件图标与“示例代码”，行号+等宽代码前 9 行，支持按类型/示例代码开关动态变化。
- 验证：截图 `_scratch/shots/newproj_preview4.png`（滚动后可见模板预览与“将创建的文件”列表）。

### [x] 6. 动效与反馈（2026-12-26）
- 改动文件：`internal/appui/settings.go`、`internal/appui/tokens.go`
- 设置对话框接入 `dialogMotion` 与 `Enter/Exit`（淡入、轻微上移与缩放）；强调色切换按钮有 `uiMotionFast` 颜色过渡与 hover 缩放反馈；新建项目/通用弹窗已有统一 Enter/Exit 动效；`减少动效` 设置通过 `ui.MotionReduced` 即时生效。

### [x] 7. 自定义强调色与主题入口（2026-12-26）
- 改动文件：`internal/appui/settings.go`、`internal/appui/theme.go`
- 外观设置新增 7 个强调色预设（主题默认/蓝/紫/绿/橙/粉/青），点击立即覆盖 `cAccent/cAccentHover/cAccentPress` 并同步到 mygo 主题、编辑器与工作台；支持恢复默认；持久化 `accentColor`。
- 新增“主题文件”设置行：一键导出当前主题（UI 配色 + 语法高亮色）到 `<用户数据>/themes/<theme>.json`，并可直接打开主题目录；已实测导出 `orbit-dark.json` 成功并弹出 Toast。

### [x] 8. 布局与界面密度（2026-12-26）
- 改动文件：`internal/appui/tokens.go`、`internal/appui/tree.go`、`internal/appui/chrome.go`、`internal/appui/workbench.go`、`internal/appui/settings.go`
- 新增紧凑/舒适/宽松三档界面密度，真实改变资源管理器行高（22/26/30）、标题栏（34/40/46）、状态栏（26/30/34）、面板头（30/34/38）；切换后全局即时重建，可恢复默认并持久化 `density`。
- 验证：截图 `_scratch/shots/wb_compact.png`、`_scratch/shots/settings_p2.png`、`_scratch/shots/settings_accent.png`；`go build` 通过。

### [x] 9. 命令面板图标、分组、最近使用与快捷键预览（2026-12-26）
- 改动文件：`internal/appui/palette.go`、`internal/appui/palette_render.go`、`internal/appui/palette_render_test.go`
- 命令面板改为应用自绘 `ui.Dialog`：按文件/编辑/导航/视图/运行/Git/终端/设置等分组显示标题；每条命令配语义图标、说明与快捷键预览；记录最近 5 条命令并优先展示。
- 验证：截图 `_scratch/shots/palette_new.png`、`_scratch/shots/palette_git.png`；`go test ./internal/appui -run "TestPalette" -count=1 -vet=off` 通过。

### [x] 10. 编辑器标签页溢出下拉菜单（2026-12-26）
- 改动文件：`internal/appui/editor.go`
- 标签宽度不足时自动保留可点击标签并显示 `...` 溢出按钮；下拉列出全部打开标签、活动项勾选、脏标记 `●`，选择后切换。
- 验证：截图 `_scratch/shots/tabs_menu_fixed3.png` 显示 12 个标签溢出菜单正常。

### [x] 11. 资源管理器文件/文件夹节点统计（2026-12-26）
- 改动文件：`internal/appui/tree.go`
- 项目根行右侧显示 `N 文件 · M 目录`，悬停显示完整路径与总数；父级目录可继续展开查看子节点统计。
- 验证：截图 `_scratch/shots/wb_tree_fix2.png`。

### [x] 12. 终端工具栏、空状态、输出层次与底部面板细节（2026-12-26）
- 改动文件：`internal/appui/term_panel.go`、`internal/appui/term_chrome.go`、`internal/appui/term_chrome_test.go`
- 终端工具栏统一为图标按钮（新建、会话菜单、清空、复制、分屏、关闭）；会话标签显示 Shell 与关闭；底部状态区显示运行状态、Shell、工作目录；空状态提供图标、说明与操作入口。
- 验证：截图 `_scratch/shots/term_empty.png`；`go test ./internal/appui -run "TestTermCopyText" -count=1 -vet=off` 通过。

### [x] 13. 图标禁用态与控件边缘/图标粗细统一（2026-12-26）
- 改动文件：`internal/appui/icons.go`、`internal/appui/tokens.go`、`internal/appui/util.go`、`internal/appui/term_chrome.go`
- Lucide 图标统一降为 `stroke-width="1.5"`，减少与 ExpUI 原生图标粗细不一致；禁用态图标按钮改为透明背景、弱文字色、`0.38` 透明度和默认指针；工具栏/终端按钮禁用时图标颜色同步降权。
- 验证：`go build ./...` 通过；截图确认资源管理器与底部面板禁用态不再出现灰底方块。

### [x] 14. 编辑器折叠图标与当前行可调项完善（2026-12-26）
- 改动文件：`internal/appui/settings.go`
- 新增并接入 `keepFoldMarkers` 持久化设置：`常驻折叠标记`，开启后鼠标离开行号槽仍保留折叠区域标记；与 `codeFolding` 联动，关闭代码折叠时自动失效。
- 保留已有 `highlightCurrentLine`、`codeFolding` 设置，`applyEditorSettings` 统一写入 mygo editor `State.NoActiveLine`、`State.NoFolding`、`State.KeepFoldMarkers`。
- 验证：`go build ./...` 通过；设置页外观/编辑器区域可切换并自动保存。

### [x] 15. 主题导入与可视化主题编辑器（2026-12-26）
- 改动文件：`internal/appui/json_config.go`、`internal/appui/theme_editor.go`、`internal/appui/dialogs.go`、`internal/appui/settings.go`
- 主题 JSON 解析扩展：支持 `label`、`base`、`light`、`ui`、`syntax` 以及 VSCode `tokenColors` 常见 scope 映射；自定义主题可更新覆盖，不再因同 ID 已存在而跳过。
- 新增可视化主题编辑器：基础主题选择、主题名称、明暗开关、界面颜色 14 项、语法颜色 14 项、实时预览卡、保存并应用；导入主题后写入用户主题目录并立即应用。
- 设置页“主题文件”新增 `导入主题`、`打开主题编辑器`、`导出当前主题`、`打开主题目录`。
- 验证：`go test ./internal/appui -run TestNothing -count=1 -vet=off` 通过；`go test ./... -count=1` 通过；截图 `_scratch/shots/theme_editor_settings.png` 显示设置页按钮已出现；截图 `_scratch/shots/theme_editor_open2.png` 显示主题编辑器弹窗可打开，包含名称、基础主题、外观开关、界面颜色、语法颜色和预览卡。

### [x] 16. 窗口级动效精细打磨（2026-12-26）
- 改动文件：`internal/appui/visuals.go`、`internal/appui/settings.go`、`internal/appui/palette_render.go`、`internal/appui/workbench.go`、`internal/appui/app.go`
- 统一弹窗动效：`dialogMotion` 扩展为颜色、透明度、圆角、阴影过渡，入场 180ms EaseOut，退出 130ms EaseIn + 10ms 延迟；设置弹窗与命令面板使用一致的 Enter/Exit 曲线。
- 首帧启动阶段关闭面板过渡，真实工作台显示 120ms 后启用 `shellMotionReady`，避免首帧被动画拖慢；面板背景/圆角/阴影变化获得平滑过渡。
- 验证：`go test ./... -count=1` 通过；trace 显示本次启动 `NewWindow done 412ms`、`OnReadyToShow 1075ms`，首帧路径未因动效回退。

### [x] 17. 程序文件图标与任务栏图标统一（2026-12-26）
- 改动文件：`assets/icons/app.ico`、`assets/icons/app.png`、`assets/icons/app-512.png`、`assets/icons/app-1024.png`、`orbit.rc`、`orbit_windows_amd64.syso`、`internal/appui/app.go`
- 使用 `D:\Works\Go\Orbit\ico.svg` 生成 PNG/ICO，运行时通过 `w.SetIcon(png)` 与 `mygo.App.Dock.SetIcon(png)` 设置标题栏/任务栏图标；Windows 资源文件 `orbit.rc` 嵌入 `app.ico`，`windres` 生成 `orbit_windows_amd64.syso`，重新构建 `dist/windows-amd64/Orbit.exe` 后 exe 文件图标也会使用同一标志。
- 验证：任务栏截图 `_scratch/shots/icon_taskbar.png` 与裁剪图 `_scratch/shots/taskbar_icon_crop.png` 已确认新图标；`go build -trimpath -ldflags "-s -w" -o dist/windows-amd64/Orbit.exe .` 通过。

---

## 5. 下一轮开工前检查

1. 先看本文顶部“进度总览”还剩多少 `[ ]`。
2. 按“建议制作顺序表”从最小序号开始做，不跳序。
3. 每完成一项：
   - 把对应 `[ ]` 改为 `[x]`；
   - 更新完成度数字；
   - 在“验收记录”补充改动文件与验证结果。

---

## 6. 第二轮剩余细节收尾（持续更新）

| 序号 | 剩余细节 | 归属 | 状态 |
|---:|---|---|---|
| 9 | 命令面板补齐图标、分组标题、最近使用、快捷键预览 | P1 | [x] |
| 10 | 编辑器标签页溢出下拉菜单 | P1 | [x] |
| 11 | 资源管理器文件/文件夹节点统计 | P2 | [x] |
| 12 | 终端工具栏、空状态、输出层次与底部面板细节 | P2 | [x] |
| 13 | 图标禁用态与控件边缘/图标粗细进一步统一 | P2 | [x] |
| 14 | 编辑器折叠图标、当前行等可调项完善 | P2 | [x] |
| 15 | 主题导入与可视化主题编辑器 | P3 | [x] |
| 16 | 窗口级动效精细打磨（保持克制） | P3 | [x] |
| 17 | 程序文件图标与任务栏图标统一 | P1 | [x] |

> 说明：第二轮任务每完成一项同样把 `[ ]` 改为 `[x]`，并在第 4 节追加验收记录。当前第二轮 13–16 已全部完成，后续建议进入视觉验收、安装包/图标分发和性能回归。
