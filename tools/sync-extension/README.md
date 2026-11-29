# Txing 博客 · 平台凭据同步扩展

后台部署在云端、作者在本地浏览器登录 CSDN / 掘金时，用本扩展把 Cookie **自动**同步到云端，避免每次过期手动粘贴。

## 安装

1. Chrome 打开 `chrome://extensions`，右上角开启「开发者模式」。
2. 点「加载已解压的扩展程序」，选择本目录 `tools/sync-extension`。
3. 点扩展图标 →「打开设置」，填写：
   - 服务器地址：后台的对外地址，例如 `https://your-domain.com`
   - 接入令牌：到后台「同步平台 → 账号卡 → 扩展接入」生成并复制
4. 保存后点「立即同步」验证；之后扩展会在 Cookie 变化时自动同步（每 30 分钟兜底一次）。

## 权限说明

- `cookies`：读取 `*.csdn.net` / `*.juejin.cn` 的 Cookie（含 HttpOnly）。
- `storage`：保存服务器地址、令牌与最近同步状态（仅本机）。
- `alarms`：30 分钟兜底同步。
- 不注入任何页面脚本，不读取网页内容。

## 安全

- 接入令牌只允许调用 `POST /api/blog/sync/agent/credential` 写入凭据，可在后台随时吊销。
- 凭据在服务端 AES-GCM 加密落库，接口不回传明文。
