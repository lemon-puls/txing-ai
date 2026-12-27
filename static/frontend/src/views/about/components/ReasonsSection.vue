<template>
  <section id="why" class="about-section reasons-section">
    <SectionHeader
      index="02"
      eyebrow="Why Me · 用人痛点自检"
      title="为什么选择我"
      subtitle="先说你担心的用人问题，再看我拿什么解决——你的顾虑，正是我的底气"
    />

    <div v-if="reasons.length" class="reasons-grid">
      <div
        v-for="(reason, idx) in reasons"
        :key="reason.id ?? idx"
        v-reveal
        class="reason-card"
        :style="{ '--qi': idx }"
      >
        <!-- 第一幕：痛点提问（荧光笔划重点动画引导视线） -->
        <div v-if="hasQuestion(reason)" class="pain-quote">
          <span class="pain-tag">Q{{ idx + 1 }}</span>
          <p class="pain-question">
            {{ reason.question.pre }}<span class="pain-hl">{{ reason.question.hl }}</span>{{ reason.question.post }}
          </p>
        </div>

        <!-- 提问到答案的引导桥 -->
        <div class="answer-bridge" aria-hidden="true">
          <span class="bridge-line"></span>
          <span class="bridge-label">
            我的答案
            <el-icon><ArrowDown /></el-icon>
          </span>
          <span class="bridge-line"></span>
        </div>

        <!-- 第二幕：我的过人之处与可量化证明 -->
        <div class="answer-body">
          <h3 class="answer-title">{{ reason.title }}</h3>
          <p v-if="reason.desc" class="reason-desc">{{ reason.desc }}</p>

          <template v-if="(reason.points || []).length">
            <p class="points-label">实战案例</p>
            <ul class="points-list">
              <li v-for="(p, pi) in reason.points" :key="pi">{{ p }}</li>
            </ul>
          </template>

          <div v-if="reason.stats.length" class="reason-stats">
            <div v-for="stat in reason.stats" :key="stat.label" class="stat-item">
              <span class="stat-value">{{ stat.value }}</span>
              <span class="stat-label">{{ stat.label }}</span>
            </div>
          </div>

          <div v-if="(reason.tags || []).length" class="reason-tags">
            <span v-for="tag in reason.tags" :key="tag">{{ tag }}</span>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ArrowDown } from '@element-plus/icons-vue'
import SectionHeader from './SectionHeader.vue'
import { vReveal } from '../reveal.js'

defineProps({
  reasons: { type: Array, default: () => [] }
})

const hasQuestion = (r) => {
  const q = r?.question
  return !!(q && (q.pre || q.hl || q.post))
}
</script>

<style scoped lang="scss">
.reasons-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
}

// 四宫格卡片：上痛点提问 → 中间引导桥 ↓ → 下答案与证据（同行等高、数据框底边对齐）
.reason-card {
  display: flex;
  flex-direction: column;
  padding: 26px 28px;
  border-radius: 20px;
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  transition: border-color 0.3s ease, box-shadow 0.3s ease;

  &:hover {
    border-color: color-mix(in srgb, var(--ab-accent) 38%, var(--ab-line));
    box-shadow: 0 18px 44px color-mix(in srgb, var(--ab-accent) 10%, transparent);

    .pain-quote {
      border-color: color-mix(in srgb, var(--ab-accent) 32%, transparent);
    }

    .bridge-label .el-icon {
      transform: translateY(3px);
    }
  }
}

// 第一幕：痛点提问气泡（入场弹性浮入）
.pain-quote {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 16px 18px;
  border-radius: 14px;
  background: var(--ab-surface-2);
  border: 1px solid var(--ab-line);
  opacity: 0;
  transform: translateY(14px) scale(0.985);
  transition:
    opacity 0.55s cubic-bezier(0.22, 1, 0.36, 1) calc(0.1s + var(--qi, 0) * 0.1s),
    transform 0.6s cubic-bezier(0.22, 1.25, 0.36, 1) calc(0.1s + var(--qi, 0) * 0.1s),
    background 0.3s ease,
    border-color 0.3s ease;

  .pain-tag {
    flex-shrink: 0;
    margin-top: 1px;
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
    font-size: 12px;
    font-weight: 800;
    letter-spacing: 0.02em;
    padding: 3px 8px;
    border-radius: 7px;
    color: #ffffff;
    background: var(--ab-accent);
    box-shadow: 0 3px 10px color-mix(in srgb, var(--ab-accent) 30%, transparent);
  }

  .pain-question {
    margin: 0;
    font-size: 15.5px;
    font-weight: 600;
    line-height: 1.68;
    color: var(--ab-ink);
  }

  // 荧光笔划重点：随卡片入场依次横扫高亮关键痛点词
  .pain-hl {
    font-weight: 800;
    padding: 1px 3px;
    margin: 0 -1px;
    border-radius: 4px;
    color: var(--ab-ink);
    background-image: linear-gradient(95deg, rgba(253, 224, 71, 0.62), rgba(251, 191, 36, 0.5));
    background-repeat: no-repeat;
    background-position: 0 64%;
    background-size: 0% 52%;
    -webkit-box-decoration-break: clone;
    box-decoration-break: clone;
    transition: background-size 0.95s cubic-bezier(0.22, 1, 0.36, 1) calc(0.42s + var(--qi, 0) * 0.16s);
  }

  html.dark & .pain-hl {
    background-image: linear-gradient(95deg, rgba(250, 204, 21, 0.28), rgba(234, 179, 8, 0.22));
    color: #fef08a;
  }

  html.dark & .pain-tag {
    color: #0a0f1c;
  }
}

.reason-card.is-revealed .pain-quote {
  opacity: 1;
  transform: translateY(0) scale(1);
}

.reason-card.is-revealed .pain-hl {
  background-size: 100% 52%;
}

// 提问 → 答案 过渡桥（横向：「我的答案 ↓」）
.answer-bridge {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 4px 14px;

  .bridge-line {
    flex: 1;
    height: 1px;
    background: linear-gradient(90deg, transparent, color-mix(in srgb, var(--ab-accent) 35%, transparent));
  }

  .bridge-line:last-child {
    background: linear-gradient(90deg, color-mix(in srgb, var(--ab-accent) 35%, transparent), transparent);
  }

  .bridge-label {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.08em;
    color: var(--ab-accent);
    white-space: nowrap;

    .el-icon {
      font-size: 12px;
      animation: nudgeDown 2.6s ease-in-out infinite;
      transition: transform 0.25s ease;
    }
  }
}

.answer-body {
  flex: 1;
  display: flex;
  flex-direction: column;

  .answer-title {
    margin: 0;
    font-size: 19px;
    font-weight: 800;
    letter-spacing: -0.015em;
    color: var(--ab-accent);
  }

  .reason-desc {
    margin: 9px 0 0;
    font-size: 14px;
    line-height: 1.75;
    color: var(--ab-muted);
  }

  .points-label {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    margin: 14px 0 9px;
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.08em;
    color: var(--ab-muted);

    &::before {
      content: '';
      width: 16px;
      height: 1px;
      background: var(--ab-accent);
    }
  }

  .points-list {
    list-style: none;
    margin: 0 0 20px;
    padding: 0;
    display: grid;
    gap: 7px;

    li {
      position: relative;
      padding-left: 16px;
      font-size: 13.5px;
      line-height: 1.68;
      color: var(--ab-ink);

      &::before {
        content: '+';
        position: absolute;
        left: 1px;
        top: 0;
        font-family: 'JetBrains Mono', Consolas, monospace;
        font-size: 14px;
        font-weight: 700;
        color: var(--ab-accent);
      }
    }
  }

  .reason-stats {
    margin-top: auto;
    display: flex;
    flex-wrap: wrap;
    gap: 12px 28px;
    padding: 15px 18px;
    border-radius: 12px;
    background: color-mix(in srgb, var(--ab-accent) 6%, transparent);
    border: 1px solid color-mix(in srgb, var(--ab-accent) 12%, transparent);

    .stat-item {
      display: flex;
      flex-direction: column;
      gap: 3px;
    }

    .stat-value {
      font-size: 28px;
      font-weight: 800;
      letter-spacing: -0.03em;
      color: var(--ab-accent);
      line-height: 1.15;
      font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
    }

    .stat-label {
      font-size: 12px;
      color: var(--ab-muted);
    }
  }

  .reason-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 13px;
    // 无数据框的卡片把标签沉到底部，与同排卡片底边对齐
    margin-top: auto;
    padding-top: 16px;
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 12px;
    color: var(--ab-muted);

    span::before {
      content: '#';
      margin-right: 2px;
      color: var(--ab-accent);
      opacity: 0.65;
    }
  }

  // 有数据框时标签紧跟其后（不要额外 auto 间距）
  .reason-stats + .reason-tags {
    margin-top: 16px;
    padding-top: 0;
  }
}

@keyframes nudgeDown {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(2.5px); }
}

@media (max-width: 900px) {
  .reasons-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
  }
}

@media (max-width: 768px) {
  .reason-card {
    padding: 20px;
  }

  .pain-quote {
    padding: 14px;

    .pain-question {
      font-size: 14.5px;
    }
  }

  .answer-body {
    .reason-stats {
      gap: 12px 22px;

      .stat-value {
        font-size: 25px;
      }
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .pain-quote {
    opacity: 1 !important;
    transform: none !important;
    transition: none !important;
  }

  .pain-hl {
    background-size: 100% 52% !important;
    transition: none !important;
  }

  .bridge-label .el-icon {
    animation: none !important;
  }
}
</style>
