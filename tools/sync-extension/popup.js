async function refresh() {
  const res = await chrome.runtime.sendMessage({ type: 'status' })
  const el = document.getElementById('status')
  if (!res?.configured) { el.textContent = '尚未配置，请点「打开设置」填写服务器与令牌'; return }
  const items = Object.entries(res.lastPush || {}).map(([k, v]) => `${k}：${v.ok ? '正常' : '失败'}`)
  el.textContent = items.length ? items.join('\n') : '等待首次同步'
}
document.getElementById('sync').addEventListener('click', async () => {
  document.getElementById('status').textContent = '同步中…'
  await chrome.runtime.sendMessage({ type: 'sync-now' })
  setTimeout(refresh, 800)
})
document.getElementById('open').addEventListener('click', () => chrome.runtime.openOptionsPage())
refresh()
