// 博客通用格式化工具

export function formatDate(value, withTime = false) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value).slice(0, 10)
  const pad = (n) => String(n).padStart(2, '0')
  const base = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
  return withTime ? `${base} ${pad(date.getHours())}:${pad(date.getMinutes())}` : base
}

export function formatViews(views) {
  const n = Number(views || 0)
  if (n >= 10000) return `${(n / 10000).toFixed(1)}w`
  if (n >= 1000) return `${(n / 1000).toFixed(1)}k`
  return String(n)
}

export const BUILT_IN_THEMES = [
  { key: 'minimal', name: '极简' },
  { key: 'editorial', name: '编辑' },
  { key: 'technical', name: '技术' },
  { key: 'warm', name: '暖调' }
]
