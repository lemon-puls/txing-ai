<template>
  <section id="contact" class="contact-wrap">
    <div class="contact-panel" v-reveal>
      <div class="contact-grid-bg" aria-hidden="true"></div>
      <div class="contact-glow" aria-hidden="true"></div>

      <div class="contact-content">
        <p class="contact-eyebrow">06 / LET'S BUILD TOGETHER</p>
        <h2 class="contact-title">{{ contact.title }}</h2>
        <p v-if="contact.desc" class="contact-desc">{{ contact.desc }}</p>

        <div v-if="contact.links.length" class="contact-links">
          <a
            v-for="(link, idx) in contact.links"
            :key="idx"
            :href="link.url"
            :target="isExternal(link.url) ? '_blank' : undefined"
            :rel="isExternal(link.url) ? 'noopener noreferrer' : undefined"
            class="contact-link"
            :class="{ primary: isMail(link.url) }"
          >
            <el-icon><component :is="link.icon" /></el-icon>
            <span>{{ link.label }}</span>
            <el-icon v-if="isExternal(link.url)" class="link-ext"><TopRight /></el-icon>
          </a>

          <button v-if="emailAddress" type="button" class="copy-email-btn" @click="copyEmail">
            <el-icon><CopyDocument /></el-icon>
            <span>{{ copied ? '已复制邮箱' : '复制邮箱地址' }}</span>
          </button>
        </div>
      </div>
    </div>

    <footer class="about-footer">
      <span class="footer-copy">© {{ year }} {{ name }} · Crafted with code &amp; curiosity</span>
      <button type="button" class="back-top-btn" @click="backToTop">
        <span>回到顶部</span>
        <el-icon><Top /></el-icon>
      </button>
    </footer>
  </section>
</template>

<script setup>
import { computed, ref } from 'vue'
import { Top, TopRight, CopyDocument } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { vReveal } from '../reveal.js'

const props = defineProps({
  contact: { type: Object, default: () => ({ title: '', desc: '', links: [] }) },
  name: { type: String, default: '' }
})

const year = new Date().getFullYear()
const isMail = (url = '') => url.startsWith('mailto:')
const isExternal = (url = '') => /^https?:\/\//i.test(url)

const emailAddress = computed(() => {
  const mail = (props.contact.links || []).find((l) => isMail(l.url))
  return mail ? mail.url.replace(/^mailto:/, '').split('?')[0] : ''
})

const copied = ref(false)
let copiedTimer = null

const copyEmail = async () => {
  const text = emailAddress.value
  if (!text) return
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const ta = document.createElement('textarea')
      ta.value = text
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    copied.value = true
    ElMessage.success(`邮箱地址已复制：${text}`)
    clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => { copied.value = false }, 2000)
  } catch {
    ElMessage.info(`邮箱地址：${text}`)
  }
}

const backToTop = () => window.scrollTo({ top: 0, behavior: 'smooth' })
</script>

<style scoped lang="scss">
.contact-wrap {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 32px 40px;
  scroll-margin-top: 80px;
}

.contact-panel {
  position: relative;
  overflow: hidden;
  isolation: isolate;
  border-radius: 26px;
  padding: 72px 56px;
  color: #f4f7ff;
  background: linear-gradient(135deg, #070d1f 0%, #0c1836 55%, #102450 100%);
  border: 1px solid rgba(110, 160, 255, 0.2);
  box-shadow: 0 30px 70px rgba(8, 16, 40, 0.28);
}

.contact-grid-bg {
  position: absolute;
  inset: 0;
  z-index: -1;
  background-image:
    linear-gradient(rgba(120, 166, 255, 0.07) 1px, transparent 1px),
    linear-gradient(90deg, rgba(120, 166, 255, 0.07) 1px, transparent 1px);
  background-size: 40px 40px;
  -webkit-mask-image: radial-gradient(ellipse at 80% 20%, #000 10%, transparent 75%);
  mask-image: radial-gradient(ellipse at 80% 20%, #000 10%, transparent 75%);
}

.contact-glow {
  position: absolute;
  top: -120px;
  right: -80px;
  width: 420px;
  height: 420px;
  border-radius: 50%;
  z-index: -1;
  background: radial-gradient(circle, rgba(59, 130, 246, 0.32) 0%, rgba(14, 165, 233, 0.12) 45%, transparent 70%);
  filter: blur(20px);
  pointer-events: none;
}

.contact-content {
  position: relative;
  max-width: 760px;
}

.contact-eyebrow {
  margin: 0 0 16px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.16em;
  color: #7dd3fc;
}

.contact-title {
  margin: 0;
  font-size: clamp(28px, 3.6vw, 42px);
  font-weight: 800;
  line-height: 1.2;
  letter-spacing: -0.025em;
}

.contact-desc {
  margin: 16px 0 0;
  font-size: 16px;
  line-height: 1.75;
  color: #b3c3e2;
  max-width: 600px;
}

.contact-links {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 36px;
}

.contact-link,
.copy-email-btn {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 13px 24px;
  border-radius: 12px;
  font-family: inherit;
  font-size: 14.5px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  color: #e5eeff;
  background: rgba(255, 255, 255, 0.07);
  border: 1px solid rgba(255, 255, 255, 0.16);
  backdrop-filter: blur(10px);
  transition: transform 0.25s ease, background 0.25s ease, border-color 0.25s ease;

  &:hover {
    transform: translateY(-2px);
    background: rgba(255, 255, 255, 0.13);
    border-color: rgba(125, 211, 252, 0.55);
  }

  &.primary {
    background: #3b82f6;
    border-color: rgba(147, 197, 253, 0.5);
    color: #fff;
    box-shadow: 0 10px 28px rgba(37, 99, 235, 0.38);

    &:hover {
      background: #2563eb;
      border-color: #93c5fd;
    }
  }

  .link-ext {
    font-size: 13px;
    opacity: 0.7;
  }
}

.copy-email-btn {
  border-style: dashed;
  background: transparent;
  color: #b9cdf5;

  &:hover {
    background: rgba(255, 255, 255, 0.06);
  }
}

.about-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 28px 8px 8px;
  font-size: 13px;
  color: var(--ab-muted);
}

.back-top-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--ab-muted);
  font-family: inherit;
  font-size: 13px;
  cursor: pointer;
  transition: color 0.2s ease, border-color 0.2s ease;

  &:hover {
    color: var(--ab-accent);
    border-color: var(--ab-line);
  }
}

@media (max-width: 768px) {
  .contact-wrap {
    padding: 0 20px 32px;
  }

  .contact-panel {
    padding: 44px 24px;
    border-radius: 20px;
  }

  .contact-links {
    flex-direction: column;
    align-items: stretch;

    .contact-link,
    .copy-email-btn {
      justify-content: center;
    }
  }
}
</style>
