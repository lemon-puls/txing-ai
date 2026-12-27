<template>
  <section id="journey" class="about-section timeline-section">
    <SectionHeader
      index="05"
      eyebrow="Career Journey"
      title="成长轨迹"
      subtitle="一步一个脚印，在真实业务场景中持续精进"
    />

    <div v-if="timeline.length" class="timeline-list">
      <div
        v-for="(item, index) in timeline"
        :key="`${item.time}-${index}`"
        v-reveal="index * 50"
        class="timeline-row"
        :class="{ latest: index === timeline.length - 1 }"
      >
        <div class="timeline-time-col">
          <span class="timeline-time">{{ item.time }}</span>
        </div>

        <div class="timeline-rail" aria-hidden="true">
          <span class="rail-line"></span>
          <span class="rail-dot"></span>
        </div>

        <div class="timeline-content">
          <h3 class="timeline-title">{{ item.title }}</h3>
          <p class="timeline-desc">{{ item.desc }}</p>
          <div v-if="item.tags && item.tags.length" class="timeline-tags">
            <span v-for="tag in item.tags" :key="tag" class="timeline-tag">{{ tag }}</span>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import SectionHeader from './SectionHeader.vue'
import { vReveal } from '../reveal.js'

defineProps({
  timeline: { type: Array, default: () => [] }
})
</script>

<style scoped lang="scss">
.timeline-list {
  max-width: 980px;
}

.timeline-row {
  display: grid;
  grid-template-columns: 180px 36px minmax(0, 1fr);

  &:last-child .rail-line {
    display: none;
  }
}

.timeline-time-col {
  padding-top: 28px;
  text-align: right;
  padding-right: 4px;

  .timeline-time {
    display: inline-block;
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
    font-size: 13px;
    font-weight: 600;
    color: var(--ab-muted);
    line-height: 1.5;
  }
}

.timeline-rail {
  position: relative;
  display: flex;
  justify-content: center;

  .rail-line {
    position: absolute;
    top: 38px;
    bottom: 0;
    width: 1px;
    background: var(--ab-line);
  }

  .rail-dot {
    position: relative;
    z-index: 1;
    margin-top: 32px;
    width: 11px;
    height: 11px;
    border-radius: 50%;
    background: var(--ab-bg);
    border: 2px solid var(--ab-muted);
  }

  .latest & .rail-dot {
    border-color: var(--ab-accent);
    background: var(--ab-accent);
    box-shadow: 0 0 0 5px color-mix(in srgb, var(--ab-accent) 15%, transparent);
  }
}

.timeline-row.latest .timeline-time {
  color: var(--ab-accent);
}

.timeline-content {
  margin-bottom: 22px;
  padding: 24px 28px;
  border-radius: 16px;
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  transition: border-color 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    border-color: color-mix(in srgb, var(--ab-accent) 30%, var(--ab-line));
    box-shadow: 0 12px 30px rgba(15, 23, 42, 0.05);
  }

  .timeline-title {
    margin: 0 0 10px;
    font-size: 18px;
    font-weight: 750;
    color: var(--ab-ink);
  }

  .timeline-desc {
    margin: 0;
    font-size: 14px;
    line-height: 1.75;
    color: var(--ab-muted);
  }

  .timeline-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 16px;
  }

  .timeline-tag {
    padding: 4px 10px;
    border-radius: 6px;
    font-size: 12px;
    color: var(--ab-muted);
    background: var(--ab-surface-2);
  }
}

@media (max-width: 768px) {
  .timeline-row {
    grid-template-columns: 26px minmax(0, 1fr);
  }

  .timeline-time-col {
    grid-column: 2;
    text-align: left;
    padding: 0 0 8px 4px;

    .timeline-time {
      color: var(--ab-accent);
    }
  }

  .timeline-rail {
    grid-column: 1;
    grid-row: 1 / span 2;
  }

  .timeline-rail .rail-line {
    top: 12px;
  }

  .timeline-rail .rail-dot {
    margin-top: 6px;
  }

  .timeline-content {
    grid-column: 2;
    padding: 20px;
    margin-bottom: 20px;
  }
}
</style>
