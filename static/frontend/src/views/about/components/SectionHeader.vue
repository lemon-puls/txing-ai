<template>
  <div class="section-head" v-reveal>
    <div class="section-head-main">
      <p class="section-eyebrow">
        <span class="eyebrow-index">{{ index }}</span>
        <span class="eyebrow-slash">/</span>
        <span class="eyebrow-label">{{ eyebrow }}</span>
      </p>
      <h2 class="section-title">{{ title }}</h2>
      <p v-if="subtitle" class="section-subtitle">{{ subtitle }}</p>
    </div>
    <div v-if="$slots.extra" class="section-head-extra">
      <slot name="extra" />
    </div>
  </div>
</template>

<script setup>
import { vReveal } from '../reveal.js'

defineProps({
  index: { type: String, required: true },
  eyebrow: { type: String, required: true },
  title: { type: String, required: true },
  subtitle: { type: String, default: '' }
})
</script>

<style scoped lang="scss">
.section-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 24px;
  margin-bottom: 44px;
}

.section-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 12px;
  font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, 'Liberation Mono', monospace;
  font-size: 12.5px;
  font-weight: 600;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--ab-accent);

  .eyebrow-slash {
    color: var(--ab-muted);
    opacity: 0.5;
  }

  .eyebrow-label {
    color: var(--ab-muted);
    font-weight: 500;
  }
}

.section-title {
  margin: 0;
  font-size: clamp(28px, 3.2vw, 38px);
  font-weight: 800;
  line-height: 1.2;
  letter-spacing: -0.025em;
  color: var(--ab-ink);
}

.section-subtitle {
  margin: 12px 0 0;
  font-size: 15px;
  line-height: 1.7;
  color: var(--ab-muted);
  max-width: 620px;
}

.section-head-extra {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

@media (max-width: 768px) {
  .section-head {
    margin-bottom: 28px;
    gap: 18px;
  }
}
</style>
