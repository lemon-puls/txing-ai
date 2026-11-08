<template>
  <header class="bp-page-header" :class="{ 'has-glow': glow, 'is-dense': dense }">
    <div class="bp-header-main">
      <div v-if="eyebrow" class="bp-eyebrow">{{ eyebrow }}</div>
      <h1 class="bp-title" :class="{ 'is-display': size === 'display' }">
        <slot name="title">{{ title }}</slot>
      </h1>
      <p v-if="description" class="bp-desc">{{ description }}</p>
      <slot name="description" />
      <div v-if="stats && stats.length && !dense" class="bp-stats">
        <span v-for="(item, index) in stats" :key="index" class="bp-stat">
          <span class="bp-stat-value">{{ item.value }}</span>
          <span class="bp-stat-label">{{ item.label }}</span>
        </span>
      </div>
      <slot />
    </div>
    <div v-if="$slots.actions || (dense && stats && stats.length)" class="bp-header-actions">
      <!-- dense：统计移到右侧，与操作链接同一行，压缩头部高度 -->
      <!-- dense: stats sit on the right, sharing the row with the action links -->
      <div v-if="dense && stats && stats.length" class="bp-stats bp-stats--inline">
        <span v-for="(item, index) in stats" :key="index" class="bp-stat">
          <span class="bp-stat-value">{{ item.value }}</span>
          <span class="bp-stat-label">{{ item.label }}</span>
        </span>
      </div>
      <slot name="actions" />
    </div>
  </header>
</template>

<script setup>
defineProps({
  eyebrow: { type: String, default: '' },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  /** [{ value, label }] —— 等宽统计，如 12 篇文章 / 3 系列 */
  stats: { type: Array, default: () => [] },
  /** display = 首页 Hero（56/40），page = 系列/标签/归档（40/30） */
  size: { type: String, default: 'page' },
  /** 紧凑模式：小标题 + 描述与标题同行 + 统计移到右侧（首页用，压缩首屏高度） */
  /** compact mode: smaller title, inline description, stats on the right */
  dense: { type: Boolean, default: false },
  /** 首页微光晕：仅桌面显示，不遮挡文字 */
  glow: { type: Boolean, default: false }
})
</script>

<style scoped>
.bp-page-header {
  position: relative;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--bp-space-8);
  padding-bottom: var(--bp-space-8);
  border-bottom: 1px solid var(--bp-line);
  margin-bottom: var(--bp-space-12);
}

.bp-header-main {
  min-width: 0;
}

.bp-eyebrow {
  font-family: var(--bp-mono);
  font-size: 12px;
  font-weight: 500;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--bp-text-muted);
}

.bp-title {
  margin: var(--bp-space-3) 0 0;
  font-family: var(--bp-sans);
  font-size: clamp(30px, 4.4vw, 40px);
  line-height: 1.1;
  font-weight: 680;
  letter-spacing: -0.02em;
  color: var(--bp-text);
  overflow-wrap: anywhere;
}

.bp-title.is-display {
  font-size: clamp(40px, 6.6vw, 56px);
  line-height: 1;
  letter-spacing: -0.035em;
}

.bp-desc {
  margin: var(--bp-space-4) 0 0;
  max-width: 560px;
  font-size: 16px;
  line-height: 1.7;
  color: var(--bp-text-muted);
}

.bp-stats {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--bp-space-2) var(--bp-space-6);
  margin-top: var(--bp-space-6);
}

.bp-stat {
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
  font-family: var(--bp-mono);
  font-variant-numeric: tabular-nums;
}

.bp-stat-value {
  font-size: 14px;
  font-weight: 600;
  color: var(--bp-text);
}

.bp-stat-label {
  font-size: 12px;
  letter-spacing: 0.06em;
  color: var(--bp-text-muted);
}

.bp-header-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-3);
  flex-shrink: 0;
  padding-bottom: 4px;
}

/* --- dense：紧凑头部（首页） --- */
/* --- dense: compact header (home) --- */
.bp-page-header.is-dense {
  align-items: center;
  gap: var(--bp-space-4);
  padding-bottom: var(--bp-space-4);
  margin-bottom: var(--bp-space-6);
}

.is-dense .bp-header-main {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  align-items: baseline;
  column-gap: var(--bp-space-3);
  row-gap: var(--bp-space-1);
}

.is-dense .bp-eyebrow {
  width: 100%;
  font-size: 11px;
}

.is-dense .bp-title {
  margin: 0;
  font-size: clamp(26px, 3vw, 32px);
}

.is-dense .bp-desc {
  margin: 0;
  font-size: 14px;
}

.bp-stats--inline {
  margin-top: 0;
  gap: var(--bp-space-2) var(--bp-space-4);
}

/* 首页微光晕：绝对定位在头部后方，不拦截交互、不遮挡文字 */
.has-glow::before {
  content: '';
  position: absolute;
  top: -160px;
  left: -8%;
  width: 620px;
  height: 460px;
  background: var(--bp-glow);
  pointer-events: none;
  z-index: 0;
}

.has-glow .bp-header-main,
.has-glow .bp-header-actions {
  position: relative;
  z-index: 1;
}

@media (max-width: 720px) {
  .bp-page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: var(--bp-space-4);
    padding-bottom: var(--bp-space-6);
    margin-bottom: var(--bp-space-8);
  }

  .bp-title {
    font-size: 30px;
  }

  .bp-title.is-display {
    font-size: 40px;
  }

  .bp-desc {
    margin-top: var(--bp-space-3);
    font-size: 15px;
  }

  .bp-stats {
    margin-top: var(--bp-space-4);
    gap: var(--bp-space-1) var(--bp-space-4);
  }

  .bp-header-actions {
    padding-bottom: 0;
  }

  .has-glow::before {
    top: -120px;
    left: -30%;
    width: 420px;
    height: 320px;
  }
}

@media (min-width: 721px) and (max-width: 1024px) {
  .has-glow::before {
    width: 480px;
    left: -4%;
  }
}

/* 微光晕是桌面装饰：平板/手机隐藏，避免与内容挤在一起（媒体查询顺序放在最后保证覆盖） */
/* the glow is a desktop flourish; hide it on tablet/phone */
@media (max-width: 768px) {
  .has-glow::before {
    display: none;
  }
}
</style>
