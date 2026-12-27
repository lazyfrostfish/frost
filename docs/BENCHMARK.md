# 基准测试说明

## 自动化基准（Phase 0）

```powershell
go test ./internal/core ./internal/orbit -bench . -benchmem -run '^$'
bin\orbit.exe --bench          # 无窗口端到端基准（项目树/搜索/100MB 文件/编辑缓冲）
ORBIT_TRACE=1 bin\orbit.exe --root D:\Works\Go\Orbit   # 启动与首帧时间线（stderr）
```

覆盖：
- `BenchmarkReadFile`：读取并统计一个中等源文件
- `BenchmarkTreeWalk`：遍历项目树
- `BenchmarkSearch`：项目搜索
- `BenchmarkSearchProject1000`：1000 文件项目普通文本搜索（字节快速路径）
- `BenchmarkGitHeadFile`：读取 HEAD 版本（无 .git 时自动跳过）
- `--bench`：1000 文件项目 Bootstrap、搜索（500 命中上限）、100 MiB 文件的前 16 MiB 读取/预览缓冲、缓冲区编辑延迟与堆内存
- `ORBIT_TRACE`：`Run start` / `NewWindow` / `first view built` / `OnReadyToShow` 等启动里程碑

## UI 指标记录（手工/脚本）

| 指标 | 目标 | 当前（2026-12-26） | 说明 |
|---|---|---|---|
| 冷启动 | ≤ 300ms | 约 0.61–1.11s（低负载历史值）；饱和并发下 2.7–3.1s（Run start → OnReadyToShow） | 项目扫描/git 与字体注册均延迟到首帧之后；首帧仅为无文字骨架。剩余耗时来自 mygo 窗口创建、首次 CPU 绘制与 DWM 展示，受 J4025 与并发负载限制，尚未达标 |
| 空项目内存 | ≤ 80MB | 实测约 57.1MB 工作集（Private 70.3MB） | 窗口运行 4s 后 PowerShell 采样 |
| 中等项目内存 | ≤ 200MB | 当前 Orbit 项目实测约 59.9MB 工作集（Private 72.5MB） | 同上 |
| 100MB 文件打开 | ≤ 1s | 约 0.42–0.90s | 只读预览截断至 16MB，`--bench` 读入+预览缓冲 |
| 按键到帧 | ≤ 16ms | 缓冲编辑延迟约 5–10µs/edit | `--bench` 4000 行缓冲区插入+删除 |
| 项目搜索 | ≤ 300ms | 约 0.3–0.6s（1000 文件、500 命中；最佳 419ms） | 字节快速路径 + 整文件预检 + 2×CPU IO 并发；受 Windows Defender 文件打开开销影响 |

记录方式：每次大版本前在相同机器、相同电源模式下复测，把结果追加到本文档。

## 2026-12-25 基线（后端基准，Celeron J4025 / Windows）

- TreeWalk（200 文件项目树遍历）: 5.20 ms/op
- ReadFile（约 18KB Go 文件）: 0.153 ms/op
- Search（200 文件全文搜索，简单 WalkDir 基线）: 34.0 ms/op
- GitHeadFile（无 .git 失败路径）: 118.8 ms/op（主要是一次进程启动开销，尚未优化为跳过非 Git 项目）

## 2026-12-26 复测（Celeron J4025 / Windows，与其它会话并行构建时存在波动）

`bin\orbit-new.exe --bench`（三次范围）：

- Tree/Bootstrap（1000 文件）: 57–112 ms
- Search（1000 文件、返回 500 命中）: 0.52–1.38s（优化前 regex-per-line 为 1.2–3.4s；仍受 Windows 文件打开/杀毒扫描影响）
- 100MB 文件读取: 396–634 ms（截断为 16MB 只读预览后总打开 424–901 ms）
- Heap after project open: +0.4 MB；Heap after 100MB open: +99.9 MB
- 编辑器预览缓冲创建: 88–157 ms；Buffer 编辑延迟: 5–10 µs/edit

`ORBIT_TRACE=1` 启动时间线（首帧）：

- `Run start → WhenReady`: 47–387 ms
- `NewWindow done`: 455–1285 ms
- 首次 `view tree` 构建: 114–1710 ms（波动主要来自其它会话并发占用 CPU；典型 114–304 ms，工作台首个标题栏构建占主要部分）
- 首次首帧可见：约 0.57–2.1s

## 2026-12-26 第二轮优化（搜索与启动）

### 搜索
- `internal/orbit/search.go`：普通查询直接在原始字节上按行扫描，命中前不分配行字符串；先用整文件 `bytes.Index`/`indexFoldASCII` 预检跳过无命中文件；IO 并发调整为 `2×GOMAXPROCS`（上限 8，原为 CPU 核数）。
- `BenchmarkSearchProject1000`：652ms/op（首版）→ 520ms/op（字节扫描+预检）→ 419ms/op（2×CPU 并发）；并发负载下仍有较大波动（0.3–1.3s）。

### 启动与内存
- `internal/appui/app.go`：将 `loadProject` 从 `NewWindow` 之后移到 `OnReadyToShow`，避免项目树扫描/git 子进程与首帧绘制抢占 CPU。
- 三次 `ORBIT_TRACE` 实测：
  - WhenReady 27–140ms，NewWindow done 152–374ms
  - 首次 view 构建 11–35ms（此前 114–1710ms）
  - OnReadyToShow 614–1112ms（此前常见 2.1s+）
- 内存（Windows 进程工作集，启动 4s 后采样）：空项目 57.1MB / Private 70.3MB；当前 Orbit 项目 59.9MB / Private 72.5MB。

### Phase 0 优化要点
- 超过 8MB 的文件标记为 `Large`；超过 16MB 的编辑缓冲仅保留前 16MB 只读预览，并跳过诊断、LSP didOpen、DiffBase 刷新与语言解析。
- `ReadFile` 改为先 `os.Stat` 限制大小、再一次性读取原始字节；小文件走 `internal/textenc` 编码检测，大文件跳过逐行统计与解码；`--version` 输出版本号。
- 普通文本搜索改走字节索引快速路径（大小写不敏感时 ASCII 折叠且保持字节偏移），正则/全词/非 ASCII 查询保留 regexp 路径。
- 启动过程按 `ORBIT_TRACE` 分阶段记录，首帧构建超过 16ms 会告警，便于继续优化标题栏/图标初始化开销。

## 2026-12-26 质量收尾
- `internal/appui/benchcmd.go`：编辑延迟基准使用 4000 行缓冲，100 次插入 + 100 次删除，输出 `us/edit`。
- `internal/textenc`：新增编码检测/转换与测试；`internal/orbit/encoding_test.go` 覆盖 GBK 打开、UTF-16 LE 保存与重开。
- `internal/core/pty_other.go`：非 Windows 终端从 stub 改为管道 shell 回退，避免 Linux/macOS 构建中终端完全不可用。
- 状态栏缩进/编码菜单改为真实功能；README 重写为当前 Go/mygo 架构与命令说明。

## 2026-12-26 第三轮优化（冷启动骨架首帧）

### 变更
- `internal/appui/app.go`、`internal/appui/workbench.go`：新增 `App.fullShell *ui.Signal[bool]` 与 `bootShell()`。项目窗口首帧只绘制无文字、无图标、无字体排版的 workbench 骨架（标题栏、左侧栏、编辑器岛屿与骨架行、右侧栏、状态栏）；`OnReadyToShow` 后才切换到完整工作台。
- `internal/appui/app.go`、`internal/appui/theme.go`：项目窗口不再在 `Run` 开头/`initTheme` 中注册字体；基础字体在首帧可见后由 `OnReadyToShow` 注册，字体就绪后再切完整工作台；Medium/SemiBold/Bold 进一步延后到工作台显示后。欢迎页仍提前注册基础字体（其首帧直接渲染文字）。
- `internal/appui/app.go`：修复 `trace("SetIcon: " + err.Error())` 的非常量格式串（`go vet`）。

### 实测（Celeron J4025 / Windows，环境存在其它会话约占满 100% CPU）
- `Run start → New(svc)`：15–85ms；`loadSettings`：33–97ms；`Run start → WhenReady`：98ms–1.75s（受调度影响）。
- 首次 view 构建：22–398ms（完整 workbench 时为 1.2–1.9s）；`settingsEffects`/`children show` ≤2.5ms。
- 本轮 `MYGO_FRAME_STATS=1` 观察：骨架首帧 layout 0ms、paint 387–641ms、present 254ms（CPU 绘制，首次初始化开销），第二帧仅 13.6ms。
- 可见首帧（`OnReadyToShow`）2.7–3.1s；一次 8s 运行的进程总 CPU 仅 0.547s，wall 时间主要被系统调度与 DWM 合成等待拉长，8s 内尚未收到 `OnReadyToShow`。当前机器无法在低于 100% 并发负载下取得可信的冷启动 wall 数值。
- 结论：可控制部分（项目加载、字体、完整 UI 构建）已全部移出首帧前；剩余耗时集中在 mygo 的 `NewWindow` 原生窗口创建、首次 CPU 绘制与 `internal/windows/surface.go` 的 DWM `awaitComposition`/uncloak 展示路径，不属于 Orbit 业务代码。冷启动 ≤300ms 目标在当前 Celeron J4025 + 高并发环境下仍未达标，需在空闲机器/更快 CPU 上复测，或从 mygo 层优化窗口展示路径。

## 2026-12-27 搜索与大文件预览（NixOS，Ryzen 5 5600U）

使用 Go 1.27.4、`CGO_ENABLED=0` 对比本地提交 `1ff560c` 与优化后的工作树。下表取优化前 3 次、优化后 5 次运行的中位数。耗时包含临时目录中的文件读取，受文件系统缓存和负载影响。

| 基准 | 优化前 | 优化后 | 每次分配字节数（前 → 后） |
|---|---:|---:|---:|
| BenchmarkSearchProject1000（1000 个文件，最多 500 条） | 5.18 ms | 2.14 ms | 4,470,960 → 444,913 |
| BenchmarkServiceSearch（100 个文件，100 条） | 2.15 ms | 0.70 ms | 2,003,254 → 384,564 |

```bash
go test ./internal/core ./internal/orbit -run '^$' -bench 'SearchProject1000|ServiceSearch' -benchmem -count=5
go run . --bench
```

编辑器打开 100 MiB 文件时最多读取前 16 MiB，截断时优先保留完整行。完整读取仍由 `Service.ReadFile` 提供。
本机一次 `--bench` 运行中，读取和生成预览文本用时 8.1 ms，建立编辑器缓冲用时 7.8 ms。此项计时包含预览文本处理，堆采样时保留编辑器缓冲的引用。
