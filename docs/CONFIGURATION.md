# 配置与插件

Orbit 读取两处配置目录：

- 用户级：`~/.orbit/`
- 项目级：`<项目根>/.orbit/`（打开项目时加载）

## 主题 `themes/*.json` 或 `theme.json`

```json
{
  "name": "My Theme",
  "base": "islands-dark",
  "background": "#101418",
  "panel": "#171c22",
  "border": "#2a313a",
  "text": "#e6ebf1",
  "textMuted": "#8b96a5",
  "accent": "#4c9aff",
  "colors": {
    "success": "#3fb950",
    "warning": "#d29922",
    "danger": "#f85149",
    "folder": "#8aa7c7"
  }
}
```

- `base` 可为 `islands-dark` / `islands-light` / 其他内置主题 ID；也可用 `"light": true|false`。
- 自定义主题会以 `custom-<slug>` 的 ID 出现在主题列表中。

## 键位映射 `keymaps/*.json` 或 `keymap.json`

```json
{
  "name": "My Keymap",
  "bindings": [
    { "key": "d", "mods": "ctrl", "command": "duplicateLinesDown" },
    { "key": "k", "mods": "ctrl+shift", "command": "delete-line" }
  ],
  "shortcuts": {
    "Alt+J": "moveLinesDown"
  }
}
```

- `command` 使用 mygo 编辑器命令名，支持 camelCase 或 kebab-case / snake_case。
- `mods` 支持 `ctrl`、`shift`、`alt`、`cmd`/`meta`。
- 自定义键位会出现在设置「按键映射」与齿轮菜单的映射列表中。

### 内置键位预设

`default`、`vscode`、`idea`、`vim`、`neovim`、`helix` 可在设置 → 外观、欢迎页或齿轮菜单中切换。

- **Neovim**：在 Vim 基础上提供 `<Space>` leader 映射：`<Space>f` 文件查找器、`<Space>e` 项目、
  `<Space>s` / `<Space>/` 搜索、`<Space>w` 保存、`<Space>q` 关闭标签页/窗口、`<Space>t` 终端、
  `<Space>d` 问题面板、`<Space>c` 代码操作、`<Space>r` 重命名、`<Space>p` 命令面板；`gd` 跳转定义、`K` 悬浮提示。
- **Helix**：选择优先的 Normal / Select / Insert 模式。`w/e/b` 选择词，`x` 选择行，`%` 全选，
  `d/c/y/p/P` 删除/修改/复制/粘贴，`i/a/I/A/o/O` 进入插入模式，`v` 选择模式，`u/U` 撤销/重做，
  `g` 指令（`gg`/`ge`/`gh`/`gl`/`gd`/`gc`），`mm` 匹配括号，`f/F/t/T` 行内查找字符；
  `<Space>` leader：`f` 文件查找器、`e` 项目、`/` 搜索、`s` 工作区符号、`d` 问题、`t` 终端、
  `w` 保存、`q` 关闭、`b` 命令面板、`c` 代码操作、`r` 重命名、`g` Git、`a` AI 助手。

## 语言定义 `languages.json` 或 `languages/*.json`

支持数组、`{"languages": [...]}` 或单个对象：

```json
{
  "languages": [
    {
      "name": "TinyLang",
      "extensions": ["tiny", ".tl"],
      "filenames": ["Tinyfile"],
      "lineComment": "//",
      "blockComment": ["/*", "*/"],
      "keywords": ["let", "fn"],
      "operators": "+-*/",
      "tabSize": 2,
      "hardTabs": false
    }
  ]
}
```

- 打开文件时优先匹配自定义语言，其次使用内置语言。
- 定义了关键字或注释规则时，会使用 `editor.NewLexer` 自动生成高亮器。

## 插件 `plugins/<目录>/plugin.json`

插件目录位于 `~/.orbit/plugins/`（用户级）和 `<项目>/.orbit/plugins/`（项目级）。

```json
{
  "id": "formatter",
  "name": "Formatter",
  "version": "1.0.0",
  "description": "运行格式化命令",
  "author": "Orbit",
  "enabled": true,
  "onActivate": "echo activated",
  "commands": [
    {
      "id": "run",
      "title": "格式化当前文件",
      "description": "执行 gofmt",
      "command": "gofmt -w ."
    }
  ]
}
```

- `commands[].command` 在项目根目录下通过系统 shell 执行（Windows 使用 PowerShell，其他系统使用 `sh -c`）；`args` 可直接指定可执行文件与参数（绕过 shell）。
- 启用插件的命令会注册到命令面板（`plugin.<插件ID>.<命令ID>`）。
- 停用/启用状态保存在 `~/.orbit/plugin_state.json`。
- 设置 → 插件 页面支持查看、启用、停用、单独重新加载与全部重新加载，并可直接运行插件命令。

## FileFinder 与 Television 文件查找

- **FileFinder（内置）**：`Ctrl+P` 打开「文件查找器 (FileFinder)」，同时按相对路径与文件名进行模糊匹配并排序，文件名命中优先于深层路径；回车在编辑器中打开。
- **Television 集成**：安装 [Television](https://alexpasmantier.github.io/television/) 并确保 `tv` 在 `PATH` 中（或设置 `ORBIT_TV_PATH` 指向 `tv` 可执行文件）。
  通过命令面板「Television 查找文件…」、`Ctrl+Alt+P` 或终端面板的新建菜单启动 `tv files`；Television 在终端内显示 TUI，按 Enter 选择后 Orbit 会在编辑器中打开所选文件。选择多个文件（Tab）时会依次打开。

## 预览

支持 Markdown、PNG/JPEG/GIF、SVG 与 PDF：
- 资源树双击图片/PDF 直接打开预览，其他文件右键菜单有「预览」。
- 编辑器面包屑与命令面板「预览当前文件」也可打开预览。
- Markdown 支持标题、段落、列表、代码块、引用、表格与行内粗体/斜体/代码/链接。
- PDF 显示页数与可提取文本。


## 远程会话（SSH / WSL）

- 终端标签的新建菜单 →「远程会话（SSH / WSL）…」，或命令面板「新建远程会话…」。
- Windows 下自动枚举 `wsl.exe -l -q` 的发行版；选择后启动 `wsl.exe -d <发行版>`。
- 自动读取 `~/.ssh/config` 中不含通配符的 `Host` 条目；手动输入 `user@host` 也可连接（实际执行 `ssh <target>`）。
- 终端命令格式：`wsl`、`wsl:<发行版>`、`ssh:<目标>`；通过环境变量 `ORBIT_UPDATE_URL` 配置更新源（见下）。

## DAP 调试

- 依赖本机安装 Delve：`go install github.com/go-delve/delve/cmd/dlv@latest`。
- 命令面板「启动调试」在项目根目录启动 `dlv dap --listen 127.0.0.1:<随机端口>`，随后 `initialize/launch/setBreakpoints/configurationDone`。
- 调试面板：继续、单步跳过/进入/跳出、停止、切换当前行断点；暂停时显示调用栈与局部变量，底部显示调试输出。
- 支持 Windows / Linux / macOS 的 `dlv`（通过 PATH 查找）。

## HTTP 与数据库客户端

- HTTP 工具窗口：支持 GET/POST/PUT/PATCH/DELETE/HEAD/OPTIONS，自定义请求头（每行 `Name: value`）与请求体；响应显示状态码、耗时、大小、响应头与正文（JSON 自动缩进），保留最近 20 条历史。
- 数据库工具窗口：类型选择 SQLite / PostgreSQL / MySQL，目标分别为数据库文件路径、连接串（`postgres://...`）或 `mysql://...`；通过本机对应 CLI（`sqlite3`、`psql`、`mysql`）执行 SQL 并显示结果。MySQL 密码通过 `MYSQL_PWD` 环境变量传入，不出现在命令行参数中。

## 自动更新

- 设置环境变量 `ORBIT_UPDATE_URL` 指向一个发布清单 JSON，例如：

```json
{
  "version": "1.2.0",
  "url": "https://example.com/orbit-1.2.0-windows-amd64.zip",
  "sha256": "<可选，下载校验>",
  "notes": "更新说明",
  "asset": "orbit.exe"
}
```

- 命令面板「检查更新」比较语义版本，发现有新版本后弹出对话框；下载到可执行文件同目录并校验 SHA-256。
- Windows 下无法替换正在运行的程序，会保存为 `orbit.exe.new.exe`，提示关闭 Orbit 后替换；类 Unix 系统直接原子替换并 `chmod +x`，重启后生效。

## 跨平台打包

- GoReleaser：`goreleaser release --clean`（配置见 `.goreleaser.yaml`），产物包含 windows/linux/darwin 的 amd64/arm64 压缩包与 `checksums.txt`。
- 脚本：`scripts/build-all.sh`（sh）或 `scripts/build-all.ps1`（PowerShell），输出到 `dist/`；可通过 `VERSION` 环境变量或 `-Version` 参数覆盖版本。
- 版本号通过链接参数注入：`-ldflags "-X orbit/internal/orbit.Version=<版本>"`。
