# IntelliJ IDEA "New UI" — design reference for Orbit

Research note for Orbit's shell design (task-3, `design-ref`). It records how the real
IntelliJ IDEA New UI looks and measures so Orbit's chrome can feel native rather than toy-like.
Sizes are logical px at 100% zoom. Values cited `[S6]` come from community pixel-parity notes
that read JetBrains' own theme keys; everything else is from JetBrains (S1–S5).

## Sources

| Ref | Source | Used for |
|---|---|---|
| S1 | [JetBrains Help — New UI (IDEA 2026.3)](https://www.jetbrains.com/help/idea/new-ui.html) | layout behaviour, tool windows, compact mode, themes |
| S2 | [Platform SDK — Typography](https://plugins.jetbrains.com/docs/intellij/typography.html) | UI font sizes and type styles |
| S3 | [expUI dark theme JSON (intellij-community)](https://github.com/JetBrains/intellij-community/blob/master/platform/platform-resources/src/themes/expUI/expUI_dark.theme.json) | the authoritative "Dark" palette + theme keys |
| S4 | [New UI icon palette (intellij-community)](https://github.com/jetbrains/intellij-community/blob/880c9767005a721720fd439352d8f33adef459b8/.agents/skills/icons/palette.md) | icon colours, icon sizes |
| S5 | [JetBrains UI Guidelines](https://plugins.jetbrains.com/docs/intellij/ui-guidelines-welcome.html) | general rules |
| S6 | OpenIDEA pixel-parity notes: [#7794](https://github.com/l0ng-ai/openidea/issues/7794), [#7821](https://github.com/l0ng-ai/openidea/issues/7821), [PR #7806](https://github.com/l0ng-ai/openidea/pull/7806), [PR #7829](https://github.com/l0ng-ai/openidea/pull/7829), [tokens.css](https://cdn.jsdelivr.net/gh/l0ng-ai/openidea@main/src/styles/tokens.css) | measured metrics, Islands tokens |

Caveat: JetBrains ships two dark looks. The original New UI theme **Dark** is `expUI_dark.theme.json`
(background `#1E1F22`, panel `#2B2D30`) — the palette used throughout this note. The newer
"**Islands Dark**" (WebStorm/PyCharm 2025+) is a rounded-islands restyle (frame `#26282C`,
island `#191A1C`, accent `#3871E1`) — see §2.4. Where they differ, both are listed.

## 1. Layout anatomy

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ 40 px window header:  ≡ menu │ Project ▾ │ main ▾ │ ▶ Run ▾ │ … │ 🔍 ⚙        │  ← one row
├────────┬─────────────────────────────────────────────────────────────────────┤
│ 40 px  │  editor tab strip 38 px  (tab 28 px)                                │
│ stripe │  ──────────────────────────────────────────────────────────────     │
│ 30×30  │  editor  bg #1E1F22                                                 │
│ buttons│  breadcrumbs 26 px (lives in the status bar in New UI)              │
│        ├─────────────────────────────────────────────────────────────────────┤
│        │  status bar  34 px   widget text 13 px  foreground #9DA0A8           │
└────────┴─────────────────────────────────────────────────────────────────────┘
```

| Region | Size | Placement / behaviour |
|---|---|---|
| Window header / title bar | **40 px** (compact 32) | One merged row: menu (Win/Linux), **Project widget, VCS branch widget, Run widget**; window buttons 40×40 (compact 40×30). A "simplified main toolbar". [S1][S6] |
| Main toolbar | sits inside that 40 px header | Icon buttons have insets 6,5,4,5 → **10 px gap, 40 px pitch**; buttons sit 1 px below the bar centre. Dropdown borderInsets 5,10,5,6. [S3][S6] |
| Tool window stripes (left/right/bottom) | button **30×30**, **40 px pitch**; icon art **20×20** (16×16 base variant also exists) | Big icon-only buttons; the name appears on hover tooltip (Show Tool Window Names widens the stripe to a 58 px label, 11 px text). Upper icons on the side bars open vertical left/right windows; lower icons open horizontal bottom windows. There is a "More tool windows" button. [S1][S4][S6] |
| Tool window header | **41 px** (compact 32) | `ToolWindow.defaultHeaderHeight()` = 41, no Islands override; first tree row starts 45 px below the island top. [S6] |
| Editor tab strip | tab **27–28 px**, strip **38 px** | Tab inline padding 8 px (`tabInsets -6,8,-6,8`), radius 6 px; path→× gap 11 px; active tab has a **4 px underline** (`underlineHeight 4`, `underlineArc 4`, colour = `underlineColor` Blue6), inactive tabs `unselectedAlpha 0.75`. [S3][S6] |
| Navigation bar / breadcrumbs | **26 px** | In New UI the navigation bar was **moved into the status bar** (it can be put back as a separate bar). `Breadcrumbs.foreground` Gray9 → hover Gray12. [S1][S3][S6] |
| Status bar | **34 px** (compact 24; was 30 before the parity fix) | Text widgets `widgetInsets 6,8`, hover insets 3,4,1,4 → ~16 px between widgets; text colour Gray9 `#9DA0A8`; hover Gray12. [S6] |
| Tree / list rows | **24 px** (compact 22) | Tree border 4,12,4,12 (compact 2,8,2,8); indent 18 px per level; selection radius 4. [S3][S6] |
| Islands (Islands theme) | island gap **6 px**, radius **10 px**, inset **3 px** | `Island.borderWidth 6` painted at half → 3 px (compact 2). Frame `#26282C`, island `#191A1C`. [S6] |
| Compact mode | titlebar 32, header 32, tab 24, row 22, statusbar 24, stripe button 24, `fs-chrome` 12 | "reduced toolbar and tool-window-header heights, smaller icons and buttons". [S1][S6] |
| Control heights | field 28, button 28, control 24 (small 20) | 4 px spacing grid: 2 / 4 / 6 / 8 / 12 / 16. [S6] |

Other New UI behaviours worth copying: breakpoints are drawn **over** line numbers (no separate
gutter column), folding icons appear on hover, editor tabs got more space and a bigger font,
tool window names are hidden by default. [S1]

## 2. Colour palette

### 2.1 Core roles — "Dark" New UI theme (expUI Dark)

| Role | Token | Hex |
|---|---|---:|
| App / editor background | Gray1 | `#1E1F22` |
| Panel, toolbar, tool window | Gray2 | `#2B2D30` |
| Hover / raised control | Gray3 | `#393B40` |
| Selected (inactive) / strong divider | Gray4 | `#43454A` |
| Control outline / button border | Gray5 | `#4E5157` |
| Disabled text | Gray6 | `#5A5D63` |
| Muted text, secondary icon | Gray7 | `#6F737A` |
| Secondary text (status bar), icon | Gray9 | `#9DA0A8` |
| Primary text | Gray12 | `#DFE1E5` |
| Strong text / tooltip text | Gray13 / Gray14 | `#F0F1F2` / `#FFFFFF` |
| **Accent blue** (focus ring, default button) | Blue6 | `#3574F0` |
| Accent hover | Blue7 / Blue8 | `#467FF2` / `#548AF7` |
| Selection background | Blue2 | `#2E436E` |
| Link / active link | Blue9 | `#6B9BFA` |
| Error | Red7 | `#DB5C5C` |
| Warning text | Yellow5 | `#BA9752` |
| Success / run green | Green6 | `#57965C` |
| Run button background (running) | Green6 | `#57965C` |

### 2.2 Ramps (verbatim from `expUI_dark.theme.json`)

- **Gray**: 1 `#1E1F22` · 2 `#2B2D30` · 3 `#393B40` · 4 `#43454A` · 5 `#4E5157` · 6 `#5A5D63` ·
  7 `#6F737A` · 8 `#868A91` · 9 `#9DA0A8` · 10 `#B4B8BF` · 11 `#CED0D6` · 12 `#DFE1E5` ·
  13 `#F0F1F2` · 14 `#FFFFFF`
- **Blue**: 1 `#25324D` · 2 `#2E436E` · 3 `#35538F` · 4 `#375FAD` · 5 `#366ACE` · 6 `#3574F0` ·
  7 `#467FF2` · 8 `#548AF7` · 9 `#6B9BFA` · 10 `#83ACFC` · 11 `#99BBFF` · 12 `#B5CEFF` · 13 `#D1E0FF`
- **Green**: 1 `#253627` · 6 `#57965C` · 7 `#5FAD65` · 8 `#73BD79` · 12 `#D4FAD7`
- **Yellow**: 1 `#3D3223` · 5 `#BA9752` · 6 `#D6AE58` · 7 `#F2C55C` · 11 `#FFF6BD`
- **Red**: 1 `#402929` · 3 `#5E3838` · 6 `#BD5757` · 7 `#DB5C5C` · 8 `#E37774` · 12 `#FAE3DE`
- **Orange** 6 `#E08855` · **Purple** 7 `#955AE0` · **Teal** 7 `#24A394`

### 2.3 Semantic assignments in the theme JSON

- `*`: foreground Gray12; background Gray2; borderColor Gray1; disabledText Gray6; selectionBackground
  Blue2; hoverBackground Gray3; selectionInactiveBackground Gray4; focusColor & underlineColor Blue6;
  separatorColor Gray3.
- `EditorTabs`: background Gray1; `underTabsBorderColor` Gray3; `underlineHeight` 4; `underlineArc` 4;
  `unselectedAlpha` 0.75; hoverBackground transparent.
- `ToolWindow`: `Header.inactiveBackground` Gray2; `HeaderTab.hoverInactiveBackground` Gray3;
  `Button.foreground` Gray9; `Button.selectedForeground` Gray14; `Button.selectedBackground` Blue6;
  `Stripe.separatorColor` Gray4.
- `MainToolbar`: background Gray2; separatorColor Gray4; Dropdown maxWidth 350, hover `#FFFFFF1A`.
- `StatusBar`: Widget.foreground Gray9; hoverForeground Gray12; pressedBackground Gray4.
- `Popup` borderColor Gray4; `ToolTip` background Gray3 / border Gray4 / foreground Gray13.
- `RunWidget`: runningBackground Green6 `#57965C`; foreground Gray12.
- `Notification`: background Gray3, border Gray4; errorBackground Red3, warningBackground Yellow1.
- `Button`: arc 8, minimumSize "72,28", default start/end background Blue6, regular border Gray5.
- `TabbedPane.tabHeight` 40 is the generic pane, not the editor tab (27–28 px).

### 2.4 Islands Dark (2025+ restyle, optional lane)

Frame `#26282C`, island/app `#191A1C`, elevated `#212326`, popup `#26282C`, hover `#2E2F30`,
selected `#2A4371`, selected strong `#2E4D89`, current line `#1F2024`; border `#26282C` / `#33353B` /
`#40434A`; text strong `#DFE1E5`, body `#D1D3D9`, secondary `#9FA2A8`, subtle `#73767C`, icon `#CED0D6`;
accent `#3871E1`, link `#71A1FE`; danger `#F57E84`, warning `#D59637`, success `#6DB083`, info `#548AF7`;
tab selected `#233558` / border `#2E4D89`; tree selected `#2A4371`; hover wash `#FFFFFF17`, pressed
`#FFFFFF29`; scrollbar `#FFFFFF33`; editor selection `#214283`, caret `#CED0D6`, editor text `#BCBEC4`,
line number `#4B5059`; syntax keyword `#CF8E6D`, string `#6AAB73`, function `#56A8F5`, number `#2AACB8`,
comment `#7A7E85`, annotation `#B3AE60`. [S6 tokens.css]

## 3. Typography and spacing

- UI font **Inter**, default size **13 px** on all OSes. Editor font **JetBrains Mono**, 13 px,
  line-height **22 px** (`--lh-code`). [S2]
- Type styles (offsets from default): H1 default+5 bold; H2 default+3 bold; Paragraph line height
  default+3; Medium default−1 (help text); Medium semibold default−1 (group headers);
  Small default−1 for line numbers/editor. Use the font API's default ± constant, don't hardcode. [S2]
- Sizes: `--fs-ui` 13, `--fs-small` 12, `--fs-tiny` 11, `--fs-input-large` 15; stripe labels 11 px.
- 4 px spacing grid: 2 / 4 / 6 / 8 / 12 / 16 px; toolbar item gap 10 px; tab padding 8 px; tree
  border 12 px; control height 28 px (small 24 / 20 px).
- Radii: control & selection 4 px; tab and toolbar button 6 px; popup 8 px; dialog & island 10 px;
  tooltip 6 px; underline arc 4 px.
- Elevation: popup shadow `0 6px 20px rgba(0,0,0,.45)`; tooltip `0 4px 12px rgba(0,0,0,.4)`.
  Chrome (header, stripes, tabs) has **no shadows**.

## 4. Iconography

- Sizes: action icons **16×16**; tool-window stripe icons **20×20** (`name@20x20(_dark).svg`) plus a
  16×16 base used in Search Everywhere, menus, etc. New UI icons live under `expui/` with a `_dark`
  palette swap only — geometry identical between themes. [S4]
- Monochrome line icons from the New UI palette: primary stroke/fill `#CED0D6`; secondary `#6F737A`;
  tertiary `#9DA0A8`; disabled `#43454A`; background plate `#5A5D63` / `#1E1F22`.
- Accent only for active/highlight: blue `#548AF7` (light `#3574F0`), soft fill `#25324D`.
  Red `#DB5C5C` (soft `#402929`), green `#57965C` (soft `#253627`), orange `#C77D55`,
  yellow `#F2C55C`, purple `#B589EC`.
- The icon engine recolours by exact-string match — only use palette values, never ad-hoc hexes. [S4]
- Stripes show icons only (no always-on text label); a label appears on hover or when
  "Show Tool Window Names" is on.

## 5. Design rules to copy (15)

1. **One top row.** Merge menu + Project + VCS + Run into a single 40 px window header — not two
   stacked toolbars. [S1]
2. **Flat chrome.** 1 px low-contrast separators (Gray3 `#393B40`, Gray4 `#43454A`); almost no box
   borders. Shadows only on popups/tooltips. [S3]
3. **Three-step surface ladder:** background `#1E1F22` → panel/toolbar `#2B2D30` → hover `#393B40`.
   Hover changes surface, not outline.
4. **Selection is a blue tint** (`#2E436E`), not a loud highlight; inactive selection `#43454A`.
5. **Reduce noise:** icon-only tool-window stripes with hover tooltips; only four header widgets.
6. **Accent only for active/focus/default action** (`#3574F0`); everything else is grey
   (`#9DA0A8` / `#6F737A`).
7. **Quiet status bar:** 34 px, text `#9DA0A8`, 6,8 padding, breadcrumbs moved there. [S1]
8. **Active tab = 4 px rounded underline** (`underlineArc` 4), not a filled pill; inactive tabs at
   0.75 alpha. [S3]
9. **Dense comfortable rows:** 24 px (compact 22) lists and trees.
10. **4 px spacing grid**, control height 28 px; small controls 24/20 px.
11. **Type:** Inter 13 UI, JetBrains Mono 13 / 22 line-height; hierarchy by weight, few sizes. [S2]
12. **Small radii:** 4 px controls, 6 px tabs/buttons, 8–10 px popups, 10 px islands.
13. **Tinted status fills:** warning `#3D3223` / red `#402929` / green `#253627` backgrounds with
    a matching border, not saturated bars.
14. **Islands look (if adopted):** 6 px gap, 10 px radius, 3 px inset, frame `#26282C`, island
    `#191A1C`. [S6]
15. **Translucent white wash on chrome:** hover `#FFFFFF17`, pressed `#FFFFFF29` (Islands); text
    `#DFE1E5` on `#1E1F22` (≈13:1) — never pure white body text.

## 6. Where Orbit may add its own accent

The user allows Orbit its own accent colour. Keep the neutral grey ladder and the semantic
red/yellow/green locked to the reference; override **only the accent layer**:

- recommended slots: focus ring, active tab underline, selected tool-window stripe, link, default
  button, run glyph (currently Blue6 `#3574F0` / Blue9 `#6B9BFA`).
- derive siblings from the chosen accent: hover = mix(accent, `#DFE1E5`, 86%); selection tint =
  accent at ~16% alpha; selected background = a Blue3-like `#35538F`; keep text ≥ 4.5:1 on `#1E1F22`.
- do **not** reuse the accent for error/warning/success; do **not** tint large surfaces.
- one accent, used on < 5% of pixels is the New UI proportion: selected-stripe, active tab, focus.

## Open points / follow-ups

- JetBrains does not publish a single public "metrics" page — the px numbers above are [S6]
  (measured from theme keys); treat ±1–2 px as tolerance.
- ExpUI "Dark" and "Islands Dark" disagree (e.g. background `#1E1F22` vs `#191A1C`, accent
  `#3574F0` vs `#3871E1`). Orbit should pick one lane; this note uses expUI Dark.
- `palette.json` beside this file is the machine-readable subset of §2.1 / §2.2 + §3 numbers.
