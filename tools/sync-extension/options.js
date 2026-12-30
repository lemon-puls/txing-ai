async function load() {
  const { backendUrl = '', token = '' } = await chrome.storage.local.get(['backendUrl', 'token'])
  document.getElementById('backendUrl').value = backendUrl
  document.getElementById('token').value = token
  refreshStatus()
}

async function refreshStatus() {
  const res = await chrome.runtime.sendMessage({ type: 'status' })
  const el = document.getElementById('status')
  if (!res) { el.textContent = '扩展尚未就绪'; return }
  if (!res.configured) { el.textContent = '尚未配置服务器地址或令牌'; return }
  const lines = Object.entries(res.lastPush || {}).map(([k, v]) => {
    const t = v.at ? new Date(v.at).toLocaleString() : '—'
    return `${k}: ${v.ok ? '同步成功' : '同步失败' + (v.msg ? ' - ' + v.msg : '')}（${t}）`
  })
  el.textContent = lines.length ? lines.join('\n') : '已配置，等待首次同步'
}

document.getElementById('save').addEventListener('click', async () => {
  const backendUrl = document.getElementById('backendUrl').value.trim().replace(/\/$/, '')
  const token = document.getElementById('token').value.trim()
  if (backendUrl) {
    try {
      const origin = new URL(backendUrl).origin + '/*'
      // 申请访问该服务器域名 + 平台 Cookie 域名的权限（必须在用户点击手势里调用）
      const cookieOrigins = [
        'https://blog.csdn.net/*',
        'https://*.csdn.net/*',
        'https://csdn.net/*',
        'https://juejin.cn/*',
        'https://*.juejin.cn/*'
      ]
      const granted = await chrome.permissions.request({ origins: [origin, ...cookieOrigins] })
      if (!granted) {
        document.getElementById('status').textContent = '未授权访问该服务器/平台域名，无法同步'
        return
      }
    } catch {
      document.getElementById('status').textContent = '服务器地址格式不正确'
      return
    }
  }
  await chrome.storage.local.set({ backendUrl, token })
  refreshStatus()
})

document.getElementById('sync').addEventListener('click', async () => {
  document.getElementById('status').textContent = '正在同步…'
  await chrome.runtime.sendMessage({ type: 'sync-now' })
  setTimeout(refreshStatus, 800)
})

load()
