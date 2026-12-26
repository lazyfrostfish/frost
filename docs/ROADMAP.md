# Orbit 改进路线图

目标：保持 Orbit「原生轻量、启动快、中文友好、Islands/IntelliJ 工作流」的定位，分阶段补齐与 Winc / Zed / OpenIDEA 的差距。

## Phase 0：基线与回归（已完成，冷启动受硬件限制）
- 度量项：冷启动、空项目/中等项目内存、打开 100MB 文件、搜索、按键响应。
- 目标：冷启动 ≤ 300ms，100MB 文件打开 ≤ 1s，按键到帧 ≤ 16ms。
- 基准：`internal/orbit/bench_test.go` 与 `search_perf_test.go`（后端读文件、搜索、树遍历、1000 文件搜索），`bin\orbit.exe --bench` 端到端无窗口基准；UI 指标按 `docs/BENCHMARK.md` 记录；`ORBIT_TRACE=1` 输出启动/首帧时间线。
- 回归：`go build ./... && go vet ./... && go test ./...`。
- 已实现：超过 8MB 文件标记为 Large，超过 16MB 仅保留 16MB 只读预览并跳过诊断/LSP/DiffBase；`ReadFile` 一次性读取并带编码检测；普通文本搜索新增字节快速路径（按字节直接逐行扫描、整文件预检、IO 并发 2×CPU；1000 文件/500 命中约 0.3–0.6s，最佳 419ms，此前 1.2–3.4s）；100MB 打开约 0.42–0.90s（达标）；编辑缓冲延迟 5–10µs/edit（达标）；完整项目加载延迟到 `OnReadyToShow` 之后；项目窗口首帧改为无文字/无图标的 `bootShell` 骨架，字体注册也延后到首帧之后，首次 view 构建降至 22–398ms（此前 1.2–1.9s）；冷启动到首帧显示低负载历史值约 0.61–1.11s，饱和并发下 2.7–3.1s（仍高于 300ms 目标）。
- 内存实测（PowerShell 工作集）：空项目约 57MB（目标 ≤80MB，达标），当前 Orbit 项目约 60MB（目标 ≤200MB，达标）。
- 已知差距：首帧冷启动目标 ≤300ms 尚未达标，当前 Celeron J4025 上受 mygo 原生窗口创建、首次 CPU 绘制与 DWM 展示路径限制，已在 `docs/BENCHMARK.md` 如实记录；需在空闲机器/更快 CPU 复测或从 mygo 层优化窗口展示。

## Phase 1：编辑手感（已完成）
- 命令系统：命令面板覆盖编辑器命令；快捷键与菜单统一。
- 真实 Keymap：`default` / `vscode` / `idea` / `vim` 作用于 `editor.State.Bindings` 与输入层，而不仅是设置项。
- 多光标：`Ctrl+D` 下一个匹配、`Alt+Click`、`Ctrl+Alt+↑/↓` 上下加光标（mygo 内置命令）。
- 查找/替换：编辑器内 `Ctrl+F` / `Ctrl+H`（正则、大小写、全词、替换全部）。
- 快速打开：`Ctrl+P` 输入文件名跳转。
- 基础 Vim：Normal/Insert 模式、`hjkl`、`w/b`、`0/$`、`gg/G`、`i/a/I/A/o/O`、`x/dd`、`u`、`/`。
- 编辑器行为：自动缩进、括号补全、注释切换、保存格式化（由设置项与 mygo 命令驱动）。
- 分屏编辑、每个 tab 的视口状态恢复、Vim 可视模式与更多操作符：已完成。

## Phase 2：LSP 与代码洞察（已完成）
- inlay hints、code actions、签名帮助、workspace symbols、保存格式化、诊断实时刷新、多语言 server 管理。

## Phase 3：UI/交互精修（已完成）
- 组件规范、动效系统、设置搜索与快捷键编辑、布局持久化、高 DPI 与可访问性。

## Phase 4：Git / 终端 / 工作区（已完成）
- 并排 Diff、词级高亮、Hunk 暂存、Blame、提交图；终端分屏/标签组；`.orbit/run.json` 任务配置。

## Phase 5：预览与生态（已完成）
- Markdown、图片/SVG/PDF 预览；JSON 主题/键位/语言配置；插件协议与插件管理。

## Phase 6：远程与专业能力（已完成）
- SSH/WSL、DAP 调试、数据库/HTTP 客户端、自动更新与跨平台打包。
  - 远程会话对话框：检测 WSL 发行版与 `~/.ssh/config` 主机，手动 `user@host` 连接；新增 `wsl:<发行版>` 终端。
  - DAP 调试：内置 `dlv dap` 启动器、DAP 客户端（断点/继续/单步/调用栈/变量/输出）、`ORBIT_UPDATE_URL` 之外无需额外服务；工具栏断点切换按当前行。
  - HTTP 客户端：方法/URL/请求头/请求体，JSON 自动美化，状态/耗时/大小/响应头，最近 20 条历史。
  - 数据库客户端：通过本机 `sqlite3` / `psql` / `mysql` CLI 执行 SQL（避免引入内置驱动依赖）。
  - 自动更新：`ORBIT_UPDATE_URL` 清单（version/url/sha256/notes），校验下载并替换（Windows 保存 `.new`）。
  - 跨平台打包：`.goreleaser.yaml`、`scripts/build-all.sh`、`scripts/build-all.ps1`，版本可通过 `-X orbit/internal/orbit.Version=...` 注入。
  - 终端平台：Windows 使用 ConPTY 完整终端；Linux/macOS 提供管道会话回退（可执行 shell 命令，无伪终端窗口调整）。

## Phase 7：审计与质量收尾（已完成）
- README 重写为原生 Go + mygo 架构说明与真实命令（移除废弃的 TS/React 前端描述）。
- 状态栏缩进菜单改为真实生效的按 tab 覆盖（缩进宽度 / 制表符 / 空格 / 显示参考线）。
- 文件编码真实实现：`internal/textenc` 支持 UTF-8、UTF-8 with BOM、UTF-16 LE/BE、GBK、GB18030、Big5、Shift_JIS、ISO-8859-1、Windows-1252 的检测、解码与保存；打开/保存/重载均保持编码。
- 非 Windows 终端不再是 stub；`--bench` 使用 4000 行缓冲区；新增编码与 PTY 相关测试。
- 已清理废弃的 TypeScript/React 原型与构建链：删除 `src/`、`public/`、`index.html`、`package.json`、`package-lock.json`、`tsconfig.json`、`vite.config.ts`、`mygo.config.ts`、`node_modules/` 与旧前端 `dist/` 产物；仓库为纯 Go 项目。

## Phase 8：稳定性、测试与发布（2026-12-27，已完成）
- [x] panic 恢复与错误日志：运行时关键路径（终端会话/PTY 回调、运行控制台读循环、主题读取）加入 `recover` 保护，错误写入日志而非直接崩溃。
- [x] 运行控制台 ConPTY 直接交互：运行面板使用真实 ConPTY 伪终端，启动程序后直接键入交互，保留输出滚动与停止。
- [x] gutter 运行按钮：编辑器行号 gutter 对可执行文件显示 ▶ 运行按钮，按文件类型（Go / Python / Rust / Node / Shell 等）选择运行命令。
- [x] 启动崩溃修复：`ui.Current` 在无窗口场景（如设置/主题加载或测试）会 panic，改为带 `recover` 的安全读取路径。
- [x] LSP 启动竞态修复：请求先注册到 pending 再发送（避免响应丢失）、初始化超时提升到 120s、无锁合并并发启动请求。
- [x] 语言服务设置页重做：左右分栏（语言列表 + 详情）+ 搜索框，可为单个服务器自定义可执行文件与启动参数。
- [x] 补全弹窗重做：无标题、图标与前缀高亮、右侧文档面板、底部状态栏（匹配数 + 按键提示），LSP 未就绪时使用离线内置候选（109 种语言）。
- [x] 其他界面：语言服务状态面板仅显示运行中/启动中/失败服务器、底部 LSP 索引进度条、代码补全内联问题诊断气泡、双击 Shift 全局搜索、实时模板 Tab 展开、Ctrl+滚轮缩放、字体选择器、Markdown 预览/分栏/TOC/工具栏、图片/SVG/PDF/二进制预览与内容嗅探、背景图片/玻璃效果、编码设置、Windows 系统集成（HKCU）。
- [x] CI/发布流程/文档：新增 `docs/TESTING.md`（测试、基准、trace、手动冒烟、CI 说明），更新 README、ROADMAP、.gitignore（忽略临时截图/日志/stackdump 等，保留 `orbit_windows_amd64.syso` 与资源文件）。
