# Orbit 测试与验证

本文档说明如何运行自动化测试、无窗口基准、启动 trace 与手动截图冒烟测试。

## 1. 自动化测试

```powershell
go test ./... -count=1
go vet ./...
```

- `-count=1` 禁用测试结果缓存，确保实际执行。
- 只跑某个包或某个测试：

```powershell
go test ./internal/appui -count=1
go test ./internal/appui -run "TestPalette" -count=1 -vet=off
go test ./internal/orbit -run "TestEncoding" -count=1
```

- 编码相关：`internal/textenc` 与 `internal/orbit/encoding_test.go` 覆盖 UTF-8/BOM、UTF-16、GBK 等检测、解码、保存与重开。
- 浏览器/UI 纯函数测试：`internal/appui/*_test.go`（调色板、终端 chrome、gutter 运行、预览、Vim/Helix 等）。

## 2. 无窗口基准

```powershell
go run . --bench

# 或使用已构建的二进制
bin\orbit.exe --bench
```

输出包含：1000 文件项目 Bootstrap、普通文本搜索（500 命中上限）、100 MiB 文件的前 16 MiB 读取与只读预览缓冲、编辑缓冲延迟（`us/edit`）与堆内存。后端 Go 基准：

```powershell
go test ./internal/core ./internal/orbit -bench . -benchmem -run '^$'
```

指标目标与历史数据见 `docs/BENCHMARK.md`。

## 3. 启动 trace

```powershell
$env:ORBIT_TRACE = "1"
go run . --root D:\Works\Go\Orbit
# 或
bin\orbit.exe --root D:\Works\Go\Orbit
```

`ORBIT_TRACE=1` 时启动里程碑（`Run start`、`NewWindow done`、`first view built`、`OnReadyToShow` 等）输出到 **stderr**，用于定位首帧延迟；启动阶段单次首帧构建超过 16ms 会告警。PowerShell 中可重定向：`bin\orbit.exe 2> trace.log`，日志文件已被 `.gitignore` 忽略。

## 4. 手动截图冒烟测试

本地临时脚本与截图放在 `_scratch/`（已被 `.gitignore` 忽略，**不入库**，不要提交）。`_scratch/shot.ps1` 等脚本仅在本机存在，可按以下步骤手工完成等价验证：

1. 构建：`go build -o bin\orbit.exe .`。
2. 用脚本或手动启动：运行 `bin\orbit.exe --root <测试项目>`，等待主窗口出现（欢迎页或工作台）。
3. 用 PowerShell 截取当前窗口/屏幕到 `_scratch/shots/<名称>.png`（截图脚本可用 `System.Drawing` 的 `CopyFromScreen`，或复用本地 `_scratch/shot.ps1`）。
4. 依次检查关键页面并截图留档：
   - 欢迎页 / 工作台（项目树、编辑器、底部面板、状态栏、右侧栏）；
   - 打开文件触发 LSP：状态栏是否显示运行中服务器、底部是否出现索引进度条；
   - 输入触发代码补全：弹窗无标题、图标与前缀高亮、右侧文档面板、底部状态栏；无 LSP 时显示内置离线候选；
   - 可执行文件行号 gutter ▶ 按钮，点击打开运行控制台并直接键入交互；
   - 双击 `Shift` 全局搜索、输入模板缩写按 `Tab` 展开、`Ctrl+滚轮` 缩放；
   - Markdown 预览（分栏 / TOC / 工具栏）、图片 / SVG / PDF / 二进制预览；
   - 设置：语言服务页（左右分栏 + 搜索 + 自定义命令/参数）、外观（字体选择器、背景图片、玻璃效果、界面密度、强调色）、编码切换。
5. 观察 `go test ./... -count=1` 与 `go vet ./...` 无失败；查看 `_scratch/*.log`（若有）确认无 panic 堆栈。

## 5. CI 中的运行方式

仓库在 `.github/workflows/` 下提供 CI/发布工作流（若该目录不存在，则以本地命令为准）：

- **CI**：`go build ./...`、`go vet ./...`、`go test ./... -count=1 -vet=off`，Linux/Windows 矩阵；不启动 GUI 窗口。
- **Release**：`scripts/build-all.ps1` / `scripts/build-all.sh` 或 GoReleaser 生成 `dist/` 下 exe、zip 与 `checksums.txt` 并发布。
- 测试脚本均为纯 Go 测试与 `--bench` 无窗口路径，无需显示器或桌面会话。
