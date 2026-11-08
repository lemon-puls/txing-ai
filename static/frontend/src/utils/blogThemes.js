// 掘金 Markdown 主题（官方开源主题包 xitu/juejin-markdown-themes）
// 文章页与编辑器预览共用；主题 CSS 按容器 data-theme 作用域注入，避免污染全站。

import juejinThemes from 'juejin-markdown-themes'

import hlGithub from 'highlight.js/styles/github.css?inline'
import hlAtomOneDark from 'highlight.js/styles/atom-one-dark.css?inline'
import hlAtomOneLight from 'highlight.js/styles/atom-one-light.css?inline'
import hlMonokai from 'highlight.js/styles/monokai.css?inline'
import hlSrcery from 'highlight.js/styles/srcery.css?inline'
import hlTomorrowNight from 'highlight.js/styles/base16/tomorrow-night.css?inline'
import hlXcode from 'highlight.js/styles/xcode.css?inline'
import hlAndroidStudio from 'highlight.js/styles/androidstudio.css?inline'
import hlHybrid from 'highlight.js/styles/hybrid.css?inline'

const HIGHLIGHT_CSS = {
  juejin: hlGithub,
  github: hlGithub,
  'github-gist': hlGithub,
  'atom-one-dark': hlAtomOneDark,
  'atom-one-light': hlAtomOneLight,
  monokai: hlMonokai,
  srcery: hlSrcery,
  'base16/tomorrow-night': hlTomorrowNight,
  xcode: hlXcode,
  'atelier-sulphurpool-light': hlAtomOneLight,
  androidstudio: hlAndroidStudio,
  hybrid: hlHybrid
}

// 展示名（未列出的回退到主题 key）
const DISPLAY_NAMES = {
  juejin: '掘金',
  github: 'GitHub',
  smartblue: '智能蓝',
  cyanosis: '青蓝',
  'channing-cyan': '青葱',
  fancy: '花哨',
  hydrogen: '氢',
  'condensed-night-purple': '凝夜紫',
  greenwillow: '绿柳',
  'v-green': 'V 绿',
  'vue-pro': 'Vue Pro',
  'healer-readable': '治愈可读',
  'mk-cute': '可爱',
  jzman: 'Jzman',
  'geek-black': '极客黑',
  'awesome-green': '极客绿',
  'qklhk-chocolate': '巧克力',
  orange: '橙心',
  'scrolls-light': '卷轴',
  'simplicity-green': '极简绿',
  arknights: '明日方舟',
  vuepress: 'VuePress',
  'Chinese-red': '中国红',
  nico: 'Nico',
  'devui-blue': 'DevUI 蓝',
  'serene-rose': '静谧玫瑰',
  'z-blue': 'Z 蓝',
  minimalism: '极简',
  yu: '羽',
  lilsnake: '小蛇',
  keepnice: 'KeepNice'
}

const JJ_KEYS = Object.keys(juejinThemes).filter((key) => {
  const style = juejinThemes[key]?.style
  // 过滤上游损坏的主题（内容为 404 文本）
  return typeof style === 'string' && style.length > 200 && style.includes('.markdown-body')
})

export const JUEJIN_THEMES = JJ_KEYS.map((key) => ({
  key: `jj-${key}`,
  name: DISPLAY_NAMES[key] || key
}))

const BUILT_IN_KEYS = ['minimal', 'editorial', 'technical', 'warm']

// ==================== 主题色圆点（主题面板取色） ====================
// 内置主题的强调色取自 themes.scss 的 --blog-accent（minimal 用站点主色，直接给 CSS 变量）；
// 掘金/自定义主题从主题 CSS 字符串里提取第一个「有饱和度」的 hex 颜色，带缓存。
// Accent dot colors for the theme panel: built-ins are static (minimal uses the site
// primary as a CSS var), juejin/custom themes are extracted from their CSS with memoization.

const BUILT_IN_DOT_COLORS = {
  minimal: 'var(--el-color-primary)',
  editorial: '#8a5a2b',
  technical: '#2563eb',
  warm: '#b45309'
}

// 提不出饱和色的主题（少数自定义主题）给中性灰点
const FALLBACK_DOT_COLOR = '#9ca3af'

const dotColorCache = new Map()

// 跳过近黑白灰（max-min < 40）与过亮/过暗的颜色，取第一个有辨识度的 hex
function pickSaturatedHex(css) {
  if (typeof css !== 'string') return ''
  const re = /#([0-9a-f]{6}|[0-9a-f]{3})(?![0-9a-f])/gi
  let m
  while ((m = re.exec(css)) !== null) {
    let h = m[1]
    if (h.length === 3) h = `${h[0]}${h[0]}${h[1]}${h[1]}${h[2]}${h[2]}`
    const r = parseInt(h.slice(0, 2), 16)
    const g = parseInt(h.slice(2, 4), 16)
    const b = parseInt(h.slice(4, 6), 16)
    if (Math.max(r, g, b) - Math.min(r, g, b) < 40) continue
    const luminance = 0.2126 * r + 0.7152 * g + 0.0722 * b
    if (luminance > 232 || luminance < 24) continue
    return `#${h.toLowerCase()}`
  }
  return ''
}

// 主题色圆点：themeKey 支持 minimal/editorial/technical/warm 与 jj-*；
// extraCss 供自定义主题传入 API 返回的 css（同 key 结果 memoize，同一会话内复用）
export function getThemeDotColor(themeKey, extraCss = '') {
  const cached = dotColorCache.get(themeKey)
  // 自定义主题首屏（API 未返回）会先算到回落灰；拿到 css 后必须重算，否则永久灰点
  // a fallback grey computed before the custom theme's css arrived must be retried
  if (cached && (cached !== FALLBACK_DOT_COLOR || !extraCss)) return cached
  let color = ''
  if (isBuiltInTheme(themeKey)) color = BUILT_IN_DOT_COLORS[themeKey] || ''
  if (!color && isJuejinTheme(themeKey)) color = pickSaturatedHex(juejinThemes[themeKey.slice(3)]?.style)
  if (!color && extraCss) color = pickSaturatedHex(extraCss)
  const resolved = color || FALLBACK_DOT_COLOR
  // 带 css 仍提不出颜色时不写缓存（避免把「暂不可判」固化成永久灰）
  if (resolved !== FALLBACK_DOT_COLOR || !extraCss) dotColorCache.set(themeKey, resolved)
  return resolved
}

export function isBuiltInTheme(themeKey) {
  return BUILT_IN_KEYS.includes(themeKey)
}

export function isJuejinTheme(themeKey) {
  return typeof themeKey === 'string' && themeKey.startsWith('jj-')
}

// 生成按容器作用域限定的主题 CSS
export function buildJuejinThemeCSS(themeKey) {
  if (!isJuejinTheme(themeKey)) return ''
  const jjKey = themeKey.slice(3)
  const theme = juejinThemes[jjKey]
  if (!theme || typeof theme.style !== 'string' || !theme.style.includes('.markdown-body')) return ''

  const scope = `[data-theme="${themeKey}"]`
  // 上游主题全部以 .markdown-body 为根选择器，直接替换成作用域容器
  let css = theme.style.split('.markdown-body').join(scope)

  // 语法高亮：把 highlight.js 主题包在作用域容器内（原生 CSS 嵌套）
  const highlight = HIGHLIGHT_CSS[theme.highlight] || HIGHLIGHT_CSS.github
  if (highlight) {
    css += `\n${scope} {\n${highlight}\n}`
  }
  return css
}

// ==================== 代码高亮样式（highlight.js 全量样式，按需加载） ====================
// 通过 Vite glob 把 highlight.js 的样式文件变成懒加载模块，选中时才拉取对应 CSS。
const codeThemeLoaders = import.meta.glob('/node_modules/highlight.js/styles/*.css', {
  query: '?inline',
  import: 'default'
})

const codeThemeByKey = new Map()
for (const [path, loader] of Object.entries(codeThemeLoaders)) {
  const key = path.split('/').pop().replace(/\.css$/, '')
  // 跳过 *.min.css，避免同一主题出现重复项
  if (key && !key.endsWith('.min')) codeThemeByKey.set(key, loader)
}

export const CODE_THEMES = [...codeThemeByKey.keys()]
  .sort((a, b) => a.localeCompare(b))
  .map((key) => ({ key, name: key }))

const codeThemeCache = new Map()

// 加载指定 highlight.js 样式的 CSS 文本（带缓存）
export async function loadCodeThemeCSS(key) {
  if (!key) return ''
  if (codeThemeCache.has(key)) return codeThemeCache.get(key)
  const loader = codeThemeByKey.get(key)
  if (!loader) return ''
  const css = await loader()
  codeThemeCache.set(key, css || '')
  return css || ''
}

const injectedStyles = new Map()

// 切换主题时移除其它主题样式，避免旧主题（如青葱的 mac 圆点）残留串味
export function clearJuejinThemeStyles() {
  document.querySelectorAll('style[data-blog-theme]').forEach((el) => {
    el.remove()
    injectedStyles.delete(el.dataset.blogTheme)
  })
}

// 向 document.head 注入一次主题样式（编辑器预览等非 Vue 控制的容器使用）
export function ensureJuejinThemeStyle(themeKey) {
  if (!isJuejinTheme(themeKey)) {
    clearJuejinThemeStyles()
    return
  }
  document.querySelectorAll('style[data-blog-theme]').forEach((el) => {
    if (el.dataset.blogTheme !== themeKey) {
      el.remove()
      injectedStyles.delete(el.dataset.blogTheme)
    }
  })
  if (injectedStyles.has(themeKey)) return
  const css = buildJuejinThemeCSS(themeKey)
  if (!css) return
  const style = document.createElement('style')
  style.dataset.blogTheme = themeKey
  style.textContent = css
  document.head.appendChild(style)
  injectedStyles.set(themeKey, style)
}
