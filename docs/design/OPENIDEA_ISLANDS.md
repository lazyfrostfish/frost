# OpenIDEA Islands 设计参考（2026-12-25 重做依据）

用户提供的参照工程：`D:\Backup\Downloads\IDEA\openidea-main`（Rust + TypeScript 的 IDEA 复刻）。
其中 `src/styles/tokens.css` 的「Design System: OpenIDEA」注释与 dark 令牌是权威来源：
主题是 **IntelliJ NEW UI 的 Islands 风格**，不是纯平铺的旧版 IntelliJ 深色。

## 结构（从 tokens.css、src/workbench/*.tsx 和参照截图读出）

- 整个窗口是一块灰色画框（Frame `#26282c`）；内容是一块块**圆角岛（radius 10）**浮在画框上，岛与岛间隔 **6px**。
- 最顶 40px 标题栏：左边汉堡主菜单 + 项目徽标 `D Dmoe ⌄` + `版本控制 ⌄`；中间 Run 组件
  `cargo run dmoe (2) ⌄ ▶ 🐞 ⋮`；右边 `✦ 新建任务 ⌄`、搜索、齿轮，以及自绘窗控。
  没有一整行 File/Edit/View 菜单，也没有第二条 38px 工具栏。
- 左右各有一条 **40px 的竖条**（stripe）直接坐在灰框上：左上第一个图标是 Project，蓝底白图标表示选中；
  下方是 Play / Terminal / Problems 等；右条是通知类图标。
- 左边 Project 岛（实测约 269px）与编辑器岛之间留 6px；编辑器岛顶部是 38px 的 tab 条，
  选中 tab 是圆角胶囊 `#233558` + `#2e4d89` 描边；下方直接代码，没有额外的第二 toolbar。
- 底下独立岛是 terminal/problems 抽屉；最底 32px 状态栏直接坐灰框上，无边框、无分栏线。
- 树行高 24、行内 6px 缩进；字段高 28、按钮高 28、tab 28（条 38）、标题栏 40、状态栏 32。

## 关键 dark 令牌

| 用途 | 值 |
|---|---|
| frame | `#26282c` |
| bg-app / island | `#191a1c` |
| bg-elev | `#212326` |
| bg-popup | `#26282c` |
| bg-hover | `#2e2f30` |
| bg-selected | `#2a4371` |
| bg-selected-strong | `#2e4d89` |
| bg-current-line | `#1f2024` |
| border / border-popup / border-strong | `#26282c` / `#33353b` / `#40434a` |
| fg-strong / fg / fg-secondary | `#dfe1e5` / `#d1d3d9` / `#9fa2a8` |
| fg-muted / fg-subtle / fg-faint | `#8c8f95` / `#73767c` / `#5f6269` |
| fg-icon | `#ced0d6` |
| accent / link | `#3871e1` / `#71a1fe` |
| success / warning / danger / info | `#6db083` / `#d59637` / `#f57e84` / `#548af7` |
| bg-tab-selected / border-tab-selected | `#233558` / `#2e4d89` |
| bg-tab-selected-inactive / border | `#26282c` / `#40434a` |
| bg-tab-hover | `#ffffff17` |
| bg-tree-selected / bg-tree-hover | `#2a4371` / `#ffffff10` |
| bg-stripe-hover / bg-stripe-selected | `#ffffff17` / `#ffffff29` |
| bg-stripe-selected-active | `accent`（图标变 `#ffffff`） |
| bg-field | `#191a1c` |
| toolbar-button hover / selected | `#ffffff17` / `#2e4d89` |

字体：UI Inter 13px（small 12 / tiny 11），编辑器 JetBrains Mono 13，行高 22。
圆角：popup 8、dialog 10、island 10、tab 6、toolbar button 6、row/selection/control 4。
尺寸：h-titlebar 40、h-toolwindow-header 41、h-tabbar 38、h-tab 28、h-row 24、h-statusbar 32、
h-navigationbar 26、h-field 28、h-button 28、w-gutter 52、stripe 按钮 30、island-gap 6。

## Orbit 的落地（本轮改动）

- `internal/theme/theme.go`：`Palette` 增加 Frame / Elev / Popup / Field / TabSelected / TabBorder /
  TabInactive / TabInactiveBorder / TreeSelected / TreeHover / StripeHover / StripeSelected，
  并将 `C` 改为上表 Islands dark 的颜色（强调色 `#3871E1`，不再是旧的 Ocean 蓝）。
- `internal/app/view.go`：`View()` 改为 `Frame 底 → titleBar(40) → 2px → [40px activityStripe | Split(sideWidth, sidebarIsland, mainArea) gap6 | 40px rightStripe] → statusBar(32)`；
  `titleBar()` 改成 40px 单行 Islands 标题栏（汉堡菜单、项目/版本控制 widget、居中 run widget、
  右侧 New Task / 搜索 / 设置）；旧 mainToolbar 删除调用（函数保留）；editor tab 改为 38 条 + 28 胶囊；
  mainArea 是圆角 10 的岛；状态栏 32px 无边框。
- `internal/app/sidebar.go`：`sidebarIsland()`（圆角 10 的岛）与 `activityStripe()` 分离；活动项 30x30，
  选中为 accent 圆角 6 底 + 白图标；面板标题改为 13px 常规大小写 + Chevron；Explorer 根行显示项目名和路径。
- `internal/app/bottom.go`：底部抽屉改为岛内背景 `#191a1c`，tab 使用 大小写 的 Problems / Output / Terminal。
- 参照截图实测：标题栏 0–38、stripe 40、sidebar→309（约 269）、gap 6、编辑器岛 315–1325、
  右 stripe 1326–1365、状态栏 693–727（1366×768 窗口）。

旧文档 `INTELLIJ_REFERENCE.md` / `palette.json` 的 expUI 数值只是背景资料；
实际以 `palette.json` 的 `islandsDark` 段与上表为准。`palette.json` 已含 islandsDark 值。
