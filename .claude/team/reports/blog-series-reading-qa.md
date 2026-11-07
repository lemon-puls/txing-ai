# QA 报告：系列连载阅读体验（blog-series-reading）

> QA：`blog-qa-verifier`；日期：2026-11-07
> 实施提交：`d481999`（仅改 `static/frontend/src/views/blog/Detail.vue` + 技能包/截图）
> Spec：`.claude/team/specs/blog-series-reading.md` 第 4 节 7 条验收 + 任务补充的交互回归与边况

## 结论

**通过**（7/7 验收 PASS，交互回归 PASS，边况 PASS）。无 P0/P1 缺陷；2 条 P2 观察（均为非本轮引入的现状行为，附建议）；1 条环境限制说明（非缺陷）。

## 环境

| 项 | 值 |
|---|---|
| 后端 | `/tmp/txing-blog-test -port 8083`（d481999 代码，`/api/blog/series` 开工时为空 `[]`） |
| 前端 | Vite `http://localhost:5174`（feat-blog 工作区 = d481999） |
| 浏览器 | Windows Chrome 156，CDP `http://127.0.0.1:9223`（browser-use，`BU_CDP_URL`） |
| 数据库 | MySQL `txing_ai`（localhost:3306） |
| 构建 | `go build ./...` OK；`pnpm build` OK（32.67s，仅 chunk 体积警告） |

## 测试数据（全部临时，已完整恢复）

- 系列 `910100 qa-sr-main-1107`：3 篇 public 文章 `910101/910102/910103`（slug `qa-sr-ch1/2/3-1107`，order 1/2/3，含多级标题供 TOC）
- 系列 `910200 qa-sr-solo-1107`：唯一成员 `910104`（published + password，密码 `qa-series-pass-2026`，PBKDF2-SHA512 hash 与生产 `utils.EncryptPasswd` 同格式）
- 长系列场景：临时补插 15 篇扩充篇（`910111-910127`，共 18 篇成员）验证目录溢出滚动，用完即删
- 密码篇场景：`910102` 临时 `UPDATE visibility='password' + password_hash`，测完恢复 `public + NULL`

### 数据恢复核对（前后对照）

| 状态 | blog_articles | blog_series | blog_views(910xxx) |
|---|---|---|---|
| QA 前 | id=8 真实文章存活；id=11-21 历史 QA 软删残留 | id=1 软删（11-01） | — |
| QA 后 | **与 QA 前逐行一致**（910xxx 全部硬删，id=8 未动） | **与 QA 前一致**（仅 id=1 软删行） | 0 |
| API 核对 | `GET /api/blog/articles` total=1（仅 id=8）；`qa-sr-*` 详情 404 | `GET /api/blog/series` = `[]` | — |

浏览器侧同步清理：QA 期间写入的 `blog_theme:qa-sr-*`、`blog_access:qa-sr-*` localStorage/sessionStorage key 已删；`theme` 恢复 light。

## 逐项验收结果

### 验收 #1：三块 UI 出现性/指向性 + 无系列基线一致 — PASS

- 有系列（`/blog/qa-sr-ch1-1107`，1440 亮色）：
  - 顶部系列卡：`《QA 系列连载测试主系列》` + `第 1 / 3 篇` + `查看系列 →`，整卡 href=`/blog/series/qa-sr-main-1107`，进度条 33% ✓
  - 桌面右侧系列目录：3 项按 `series_order` 排序，href 分别指向 ch1/ch2/ch3，序号 1/2/3 ✓
  - 文末 prev/next：见验收 #2 ✓
- 无系列（id=8 Docker 文章，1440 亮色）：`.series-card`/`.series-nav`/`.series-toc` 计数全 0；aside 仅文章目录（5 项）✓
- 与 `d481999^` 基线一致性：代码层——旧版 aside 条件 `v-if="toc.length"`，新版 `v-if="toc.length || seriesOutline.length"`，无系列文章时 `seriesOutline=[]` 条件严格退化为基线；`seriesCardVisible`/`seriesNavVisible` 均以 `Boolean(article.series)` 为前置，无系列恒 false。DOM 层——无系列文章页面无任何新增节点（三块计数 0）。截图 `series-qa-no-series-1440-light.png` 作为 1440 回归基准。
- 注：同一浏览器无法并跑两个前端版本做像素 diff，一致性由「逻辑等价 + DOM 零新增 + 截图基准」证明。

### 验收 #2：首/中/末篇 prev-next 形态 — PASS

| 篇 | 形态 | 实测 |
|---|---|---|
| 首篇 ch1 | 仅下一篇卡，居中 | `navSingle=true`、`justify-content: center`、卡「下一篇 → QA 连载第二章：航行 第 2/3 篇」href 正确 |
| 中间 ch2 | 双卡齐全 | `navSingle=false`；「← 上一篇 第 1/3 篇」+「下一篇 → 第 3/3 篇」均指向正确 |
| 末篇 ch3 | 仅上一篇卡，居中 | `navSingle=true`、`justify-content: center`、卡「← 上一篇 第 2/3 篇」；进度条 100% |

证据：`series-qa-ch1-nav-1440-light.png`、`series-qa-ch3-nav-1440-light.png`、`series-qa-ch2-nav-1440-dark.png`。

### 验收 #3：密码篇实测（实施方遗留未测项）— PASS

数据操作：`910102`（系列第 2 篇）临时设为 password；公开列表随之只剩 2 篇（`total=2`，API 确认）。

- 锁定态（无令牌）：显示密码表单（`.password-card`），无系列卡/目录（详情接口 code=6 `blog password required`，`article=null` 不渲染详情）✓
- UI 输入正确密码解锁后：
  - 系列卡显示「**共 2 篇**」（非「第 ? / 2」），进度条不渲染 ✓
  - prev/next 整块不渲染（`.series-nav` 计数 0）✓
  - 系列目录正常显示 2 项（ch1、ch3），**密码篇不出现在目录中**，无当前项高亮（`currentIndex=-1`）✓
  - 文章目录正常、正文完整渲染、`window.__qaErrs` 为空（0 JS 错误）✓
- 错误密码路径（API 级）：code=7 `blog password invalid` ✓
- 测完恢复 `visibility='public', password_hash=NULL`，公开列表回到 total=3 ✓

证据：`series-qa-password-unlocked-1440.png`（可见「共 2 篇」+ 目录 2 项无高亮 + 无 prev/next）。

### 验收 #4：目录高亮 + scrollIntoView + 点击跳转 — PASS

- 当前篇高亮：任意篇进入时 `.series-toc-item.is-current` 有且仅有 1 个，指向当前 slug ✓
- scrollIntoView（长系列）：补插扩充篇至 18 篇成员后，直接深链打开末篇（第 18 项）：容器 `max-height:405px`（=min(420px,45vh)@900 视口）、`scrollHeight 601 > clientHeight 405` 可滚动、`scrollTop=196`（=601-405 最大滚动值），当前项贴底完全可见 ✓（断言时注意 getBoundingClientRect 浮点：curBottom 与容器底差 0.0002px 需容差比较）
- 点击跳转：
  - 系列目录项：真实 CDP 点击第 2 项 → SPA 路由切到 ch2，系列卡/双卡/高亮/TOC 全部随篇刷新 ✓
  - prev/next 卡：router-link href 正确；点击经由元素 `.click()`（走 router-link 真实 click handler，`defaultPrevented=true` 证明 Vue Router 接管）验证 ch1⇄ch2 双向跳转成功 ✓
  - 环境说明见「环境限制」：CDP 合成鼠标事件在本 QA 后台 tab 上不派发，故 prev/next 卡用 `.click()` 完成验证；两者与目录项为同一 router-link 模式（目录项已用真实点击证明该模式可点）。

### 验收 #6：暗色 — PASS

`localStorage.theme='dark'` + reload 后取色（primary=#409EFF）：

| 元素 | 实测 | 判定 |
|---|---|---|
| 系列卡背景 | `color(srgb 0.085 0.100 0.115)` ≈ #141414 混 primary 4%（随 `--el-bg-color` 反转） | 无白底 ✓ |
| 卡片左竖条/标题/进度填充 | `rgb(64,158,255)` primary | ✓ |
| 卡片 meta 文字 | `rgb(163,166,173)`（暗色 secondary） | ✓ |
| 进度槽 | primary 12% 透明 | ✓ |
| 目录当前项 | 背景 primary 10% 透明、文字 primary | ✓ |
| prev/next 卡 | 背景同系列卡暗底、描边 `rgb(54,54,55)`=#363637、标题白字 `rgb(255,255,255)`、方向文字暗灰 | 无白底白字 ✓ |

390 暗色抽查：卡片暗底 + 零溢出 ✓。证据：`series-qa-ch1-top-1440-dark.png`、`series-qa-ch2-nav-1440-dark.png`、`series-qa-ch1-top-390-dark.png`。

### 验收 #7：三档视口 + 控制台 + 构建 — PASS

- 溢出（390/768/1440 亮色，ch2 页）：`documentElement`/`body`/`.article-main`/`.detail-container` 四级 `scrollWidth - clientWidth` 全部 0；390 下 nav 变 `flex-direction: column` 单列（卡宽 358<390）、aside 正确隐藏；768 双卡 352×2 正常；1440 aside 显示 ✓
- 1440 无系列回归：`series-qa-no-series-1440-light.png` 外观与基线一致（见验收 #1）✓
- 控制台：全程探针（`Page.addScriptToEvaluateOnNewDocument` 注入 console.error/unhandledrejection/window.onerror 收集器，跨 reload）累计 0 条非预期 error ✓
- 构建：`pnpm build` 通过（32.67s）；`go build ./...` 通过 ✓

### 任务补充 7：交互回归 — PASS（附观察）

- 系列内切篇后 TOC 重新生成：ch1→ch2 后文章目录正确变为 ch2 的 4 项（第二章要点/2.1/2.2/本章小结）✓
- 阅读进度条：监听与计算逻辑正确——滚动到底时 `99.8857%` 与 `349.6/350` 精确吻合，回到顶部 dispatch 后归零 `0%` ✓（本环境后台 tab 不派发程序化 scroll 事件，用 `dispatchEvent(new Event('scroll'))` 完成双向断言，见环境限制）
- 系列接口失败降级：`Network.setBlockedURLs ['*series=*']` 拦截后 reload——系列卡/prev/next/系列目录全部不渲染，正文与文章目录完全正常，console.error **恰好 1 条**（`[blog] load series outline failed`），解除拦截后恢复 ✓
- 主题切换保持：见 P2 观察 O2（现状为每文章独立记忆）

### 任务补充 8：边况——系列下唯一文章为密码篇 — PASS（处理合理）

`qa-sr-solo-1107`（唯一成员为 password 篇）解锁进入后：系列卡/prev/next/系列目录全部不渲染，aside 仅剩文章目录（1 项），正文正常渲染，0 JS 错误。

合理性判定：**认可实施方的最小惊讶处理**。公开列表为空时渲染「共 0 篇」卡片是负信息（读者视角无任何可展示的系列上下文）；不渲染使该文章退化为普通文章页，无报错无布局残缺。后端侧系列公开列表/系列页本就只统计 public 成员（`visibility=public` JOIN 条件），前后端语义一致。

## 缺陷分级

### P0 / P1

无。

### P2

**O1 系列接口失败时全局错误 toast 打破「静默降级」体感**
- 现象：`*series=*` 拦截降级时，除 1 条 console.error 外，api 层全局 `handle401Error` 非 401 分支会 `ElMessage.error(error.message)` 弹红色 toast（文案可能是英文 `Failed to fetch`）。
- 复现：CDP `Network.setBlockedURLs ['*series=*']` → reload 任一系列文章详情。
- 根因：`static/frontend/src/api/auth.js` 的全局错误分支对所有接口失败弹 toast；`loadSeriesOutline` 的静默降级只覆盖了自身 UI 与 console，无法约束 api 层。
- 影响：与 spec「静默降级、不影响正文阅读」的用户感知有出入（toast 打扰）。真实触发面窄：需「series 查询失败而同资源详情查询正常」，多为后端该查询分支异常时出现。
- 建议（不修，交回总监）：api 层支持静默标记（如 `call(..., {silent: true})`）供 `loadSeriesOutline` 使用。

**O2 阅读主题不跨篇保持（现状行为，系列动线放大感知）**
- 现象：主题记忆 key 为 `blog_theme:<slug>`（每文章独立）。在 ch2 选择「青葱」后切到 ch1/ch3，主题回落到目标文章自身记忆或 themeKey（无则极简）。
- 根因：`Detail.vue` `storageKey = computed(() => 'blog_theme:' + route.params.slug)`；本轮未改此逻辑，属基线行为。
- 影响：系列连读（prev/next 连续切篇）时读者改过的主题会「丢失」，连载动线放大了这个感知。
- 建议：后续迭代改全局 key 或在系列内继承上一篇选择；需与「单篇文章独立主题」的既有产品语义权衡。

### 环境限制（非缺陷，影响证据方式）

QA 所用 Windows Chrome 处于后台/遮挡状态时：CDP 合成鼠标事件（含 `click_at_xy` 与裸 `Input.dispatchMouseEvent`）不派发到页面（document 级 capture 监听 0 事件），程序化 `window.scrollTo` 不派发 scroll 事件；页面恢复前台亦不恢复。应对：交互验证改用 `element.click()`（走真实 click handler，`defaultPrevented=true` 验证 Vue Router 接管），进度条用 `dispatchEvent(new Event('scroll'))` 断言。目录项曾用真实 CDP 点击成功（tab 前台时），证明该类 router-link 可点性。

## 已知限制

- 验收 #5（>50 篇翻页拉全）未造 51+ 篇实测（spec 允许逻辑路径验证）：18 篇实测单页拉全 + 目录完整渲染 + 溢出滚动；翻页循环代码审查通过（`page≤40` 兜底、`records.length>=total || batch.length===0` 双停条件、`fetchSeq` 丢弃过期响应）。
- 无系列基线一致性由「代码逻辑等价 + DOM 零新增节点 + 截图基准」证明，未做跨版本像素 diff（单浏览器无法并跑两个前端版本）。

## 证据清单（`.claude/team/reports/evidence/`）

| 文件 | 内容 |
|---|---|
| series-qa-no-series-1440-light.png | 无系列文章 1440 亮色（基线一致性基准） |
| series-qa-ch1-top-1440-light.png | 首篇顶部：系列卡 1/3 + 进度条 + 双目录 |
| series-qa-ch1-nav-1440-light.png | 首篇文末：仅下一篇卡居中 |
| series-qa-ch3-nav-1440-light.png | 末篇文末：仅上一篇卡居中 |
| series-qa-password-unlocked-1440.png | 密码篇解锁后：共 2 篇、无 prev/next、目录 2 项无高亮 |
| series-qa-solo-password-1440.png | 唯一密码篇系列：三块全不渲染 |
| series-qa-ch1-top-1440-dark.png | 暗色首篇：系列卡/目录高亮 |
| series-qa-ch2-top-1440-dark.png | 暗色中间篇顶部 |
| series-qa-ch2-nav-1440-dark.png | 暗色双卡 |
| series-qa-ch1-top-390-dark.png | 暗色 390 |
| series-qa-ch2-top-390-light.png | 亮色 390 顶部 |
| series-qa-ch2-nav-390-light.png | 亮色 390 单列导航 |

## 观察项修复与复验（2026-11-07，director，commit `3f844d0`）

O1/O2 均已修复，浏览器实测通过：

**O1 静默降级**
- `blogApi.call` 支持调用级 `silent`（第 13 参数 `{silent:true}` → config.js 给 error 打 `__silent` → auth.js 非 401 分支跳过全局 `ElMessage.error`）。
- 复验：`Network.setBlockedURLs ['*series=*']` 拦截系列列表——红 toast 0 条、`console.error` 恰 1 条、正文完整渲染、错误对象带 `__silent:true`；解除拦截后系列卡/目录/导航恢复正常。

**O2 读者主题全局记忆**
- 主题偏好改全局 key `blog_theme`：在任一文章显式换主题后带到其它文章（系列连读不再跳变）；旧版按文章 key 仅作迁移期读取兜底，不再写入。
- 关键实现约束：**持久化只挂在选择器的 `@change`**，不能挂 `watch(theme)`——load() 按文章 themeKey 初始化赋值会触发 watcher，把作者主题写进读者全局偏好，读者访问任何文章都会污染全局选择（实测曾复现：init 后 `blog_theme=jj-channing-cyan` 被自动写入）。
- 复验：清空 key 后打开文章 B（themeKey=青葱）→ `blog_theme` 保持 null；显式选「极简」→ `blog_theme=minimal`；跳文章 8（themeKey 同为青葱）→ 主题「极简」生效（`data-theme=minimal`）；删测试数据后文章 8 恢复作者主题「青葱」。

**数据清理**：临时文章 910128、系列 910201 已删（API）；文章总数回到 1（仅 id=8）、系列列表 `[]`；浏览器 `blog_*` localStorage 全清；文章 8 主题恢复「青葱」。构建 `pnpm build` 44.60s 通过。
