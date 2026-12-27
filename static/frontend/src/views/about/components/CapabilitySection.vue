<template>
  <section id="skills" class="about-section capability-section">
    <SectionHeader
      index="04"
      eyebrow="Capabilities"
      title="核心能力与技术栈"
      subtitle="多领域技术组合与工程方法论，支撑复杂业务从设计走向落地"
    />

    <div v-if="skills.length" class="skills-grid">
      <div
        v-for="(skill, idx) in skills"
        :key="skill.category"
        v-reveal="(idx % 2) * 80"
        class="skill-card"
      >
        <div class="skill-head">
          <div class="skill-icon">
            <el-icon><component :is="skill.icon" /></el-icon>
          </div>
          <h3 class="skill-title">{{ skill.category }}</h3>
          <span class="skill-no">{{ String(idx + 1).padStart(2, '0') }}</span>
        </div>
        <div class="skill-tags">
          <span v-for="tag in skill.tags" :key="tag" class="skill-tag">{{ tag }}</span>
        </div>
      </div>
    </div>

  </section>
</template>

<script setup>
import SectionHeader from './SectionHeader.vue'
import { vReveal } from '../reveal.js'

defineProps({
  skills: { type: Array, default: () => [] }
})
</script>

<style scoped lang="scss">
.skills-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.skill-card {
  padding: 26px 28px;
  border-radius: 18px;
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  transition: border-color 0.25s ease, transform 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    transform: translateY(-2px);
    border-color: color-mix(in srgb, var(--ab-accent) 32%, var(--ab-line));
    box-shadow: 0 14px 34px rgba(15, 23, 42, 0.06);
  }
}

.skill-head {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 20px;

  .skill-icon {
    width: 44px;
    height: 44px;
    border-radius: 12px;
    background: color-mix(in srgb, var(--ab-accent) 10%, transparent);
    display: grid;
    place-items: center;
    color: var(--ab-accent);
    flex-shrink: 0;

    .el-icon {
      font-size: 22px;
    }
  }

  .skill-title {
    margin: 0;
    font-size: 18px;
    font-weight: 700;
    color: var(--ab-ink);
  }

  .skill-no {
    margin-left: auto;
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 12px;
    color: var(--ab-muted);
    opacity: 0.6;
  }
}

.skill-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;

  .skill-tag {
    padding: 6px 12px;
    border-radius: 8px;
    font-size: 13px;
    font-weight: 500;
    color: var(--ab-ink);
    background: var(--ab-surface-2);
    border: 1px solid transparent;
    transition: color 0.2s ease, border-color 0.2s ease, background 0.2s ease;

    &:hover {
      color: var(--ab-accent);
      background: color-mix(in srgb, var(--ab-accent) 8%, transparent);
      border-color: color-mix(in srgb, var(--ab-accent) 25%, transparent);
    }
  }
}

@media (max-width: 768px) {
  .skills-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }

  .skill-card {
    padding: 22px;
  }
}
</style>
