<template>
  <!-- 纯展示：不监听滚动、不读写存储、不参与焦点与命中测试 -->
  <div class="reading-buddy" aria-hidden="true">
    <div class="rb-rail">
      <span class="rb-rail-base"></span>
      <span class="rb-rail-fill" :style="{ height: `${pct}%` }"></span>
      <span class="rb-glow" :style="{ top: `${pct}%` }"></span>

      <span class="rb-worm" :style="{ top: `${pct}%` }">
        <span class="rb-sway" :class="{ 'is-done': done }">
          <svg
            class="rb-svg"
            viewBox="0 0 22 34"
            width="22"
            height="34"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
            focusable="false"
          >
            <!-- 完成态星星（静止时隐藏，到 100% 闪一下） -->
            <g transform="translate(17.4 5)">
              <path class="rb-star rb-star-1" :d="STAR_PATH" fill="var(--rb-star)" />
            </g>
            <g transform="translate(3.4 11.4)">
              <path class="rb-star rb-star-2" :d="STAR_PATH" fill="var(--rb-star)" />
            </g>
            <g transform="translate(17.6 17.6)">
              <path class="rb-star rb-star-3" :d="STAR_PATH" fill="var(--rb-star)" />
            </g>

            <!-- 头顶小植物：茎 + 两片叶 + 完成时开花 -->
            <path
              d="M11 6.4 V2.9"
              stroke="var(--rb-leaf-dark)"
              stroke-width="1"
              stroke-linecap="round"
            />
            <path
              d="M11 4.9 C9.7 5 8.5 4.2 8.1 2.9 C9.7 2.8 10.9 3.6 11 4.9 Z"
              fill="var(--rb-leaf)"
              stroke="var(--rb-leaf-dark)"
              stroke-width="0.5"
              stroke-linejoin="round"
            />
            <path
              d="M11 4.1 C12.1 4.1 12.9 3.5 13.2 2.6 C12.1 2.5 11.2 3.1 11 4.1 Z"
              fill="var(--rb-leaf)"
              opacity="0.85"
            />
            <g transform="translate(11 2)">
              <g class="rb-flower">
                <circle cx="0" cy="-1.2" r="0.8" fill="var(--rb-flower)" />
                <circle cx="1.14" cy="-0.37" r="0.8" fill="var(--rb-flower)" />
                <circle cx="0.71" cy="0.97" r="0.8" fill="var(--rb-flower)" />
                <circle cx="-0.71" cy="0.97" r="0.8" fill="var(--rb-flower)" />
                <circle cx="-1.14" cy="-0.37" r="0.8" fill="var(--rb-flower)" />
                <circle cx="0" cy="0" r="0.62" fill="var(--rb-star)" />
              </g>
            </g>

            <!-- 身体：尾巴在上、头朝下；逐节覆盖形成分节线 -->
            <ellipse cx="11" cy="8.4" rx="3.05" ry="3.25" fill="var(--rb-body)" stroke="var(--rb-line)" stroke-width="1.1" />
            <ellipse cx="11" cy="12.7" rx="3.6" ry="3.7" fill="var(--rb-body)" stroke="var(--rb-line)" stroke-width="1.1" />
            <ellipse cx="11" cy="17.3" rx="4.15" ry="4.15" fill="var(--rb-body)" stroke="var(--rb-line)" stroke-width="1.1" />
            <ellipse cx="11" cy="23.4" rx="5.5" ry="5.6" fill="var(--rb-body)" stroke="var(--rb-line)" stroke-width="1.1" />

            <!-- 头部高光 -->
            <ellipse cx="9.3" cy="20.7" rx="1.7" ry="1" fill="var(--rb-glint)" opacity="0.6" />

            <!-- 腮红 -->
            <ellipse cx="6.9" cy="25.2" rx="1.45" ry="0.92" fill="var(--rb-blush)" opacity="0.8" />
            <ellipse cx="15.1" cy="25.2" rx="1.45" ry="0.92" fill="var(--rb-blush)" opacity="0.8" />

            <!-- 完成笑脸 -->
            <path
              class="rb-mouth"
              d="M9.6 25.5 Q11 26.8 12.4 25.5"
              stroke="var(--rb-eye)"
              stroke-width="1.1"
              stroke-linecap="round"
            />

            <!-- 眨眼：整组眼睛纵向压缩 -->
            <g class="rb-eyes">
              <circle cx="9" cy="22.6" r="1.18" fill="var(--rb-eye)" />
              <circle cx="13" cy="22.6" r="1.18" fill="var(--rb-eye)" />
              <circle cx="9.35" cy="22.18" r="0.36" fill="var(--rb-glint)" />
              <circle cx="13.35" cy="22.18" r="0.36" fill="var(--rb-glint)" />
            </g>
          </svg>
        </span>
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  progress: { type: Number, default: 0 }
})

// 四角星路径（相对原点，外层 g 用 transform 定位，动画只作用在内层 path）
const STAR_PATH =
  'M0,-2.4 C0.3,-0.8 0.8,-0.3 2.4,0 C0.8,0.3 0.3,0.8 0,2.4 ' +
  'C-0.3,0.8 -0.8,0.3 -2.4,0 C-0.8,-0.3 -0.3,-0.8 0,-2.4 Z'

const pct = computed(() => {
  const n = Number(props.progress)
  if (!Number.isFinite(n)) return 0
  return Math.min(100, Math.max(0, n))
})

const done = computed(() => pct.value >= 99.5)
</script>

<style scoped>
/* 左侧固定轨道 + 小书虫。只占左侧 padding 区，不接收指针事件。 */
.reading-buddy {
  --rb-accent: var(--bp-accent, var(--el-color-primary));
  /* 浅色轨道底对比度约 2:1（审计 P3-4）：点缀线条要能撑住“进度”语义，而不只是装饰 */
  --rb-track: color-mix(in srgb, var(--el-text-color-secondary, #909399) 68%, transparent);
  --rb-line: color-mix(in srgb, var(--rb-accent) 46%, #5b6472);
  --rb-body: #fffaf0;
  --rb-glint: #ffffff;
  --rb-eye: #26303b;
  --rb-blush: #f7a3b6;
  --rb-leaf: #5fb56b;
  --rb-leaf-dark: #3f8f4d;
  --rb-flower: #ffd9e4;
  --rb-star: #ffd166;
  --rb-fill-top: color-mix(in srgb, var(--rb-accent) 42%, #ffffff);
  --rb-fill-mid: var(--rb-accent);
  --rb-fill-end: color-mix(in srgb, var(--rb-accent) 68%, #1e3a5f);

  position: fixed;
  left: clamp(10px, 3vw, 36px);
  top: 18vh;
  width: 3px;
  height: 56vh;
  z-index: 9;
  pointer-events: none;
}

/* 暗色：轨道/身体/描边全部换成可辨的 EP 反转色 */
html.dark .reading-buddy {
  --rb-track: color-mix(in srgb, var(--el-text-color-secondary, #a3a6ad) 50%, transparent);
  --rb-line: color-mix(in srgb, var(--rb-accent) 66%, #cbd5e1);
  --rb-body: #242a33;
  --rb-glint: #e8f1ff;
  --rb-eye: #eef4ff;
  --rb-blush: #f08fa8;
  --rb-leaf: #7ed08a;
  --rb-leaf-dark: #4f9e58;
  --rb-flower: #ffd1e0;
  --rb-star: #ffd666;
  --rb-fill-top: color-mix(in srgb, var(--rb-accent) 72%, #ffffff);
  --rb-fill-mid: var(--rb-accent);
  --rb-fill-end: color-mix(in srgb, var(--rb-accent) 74%, #0b1220);
}

.rb-rail {
  position: relative;
  width: 3px;
  height: 100%;
}

/* 轨道底：缝线感点线 */
.rb-rail-base {
  position: absolute;
  inset: 0;
  border-radius: 999px;
  background-image: repeating-linear-gradient(
    to bottom,
    var(--rb-track) 0 3px,
    transparent 3px 8px
  );
}

/* 进度填充：主色渐变，末端柔和 */
.rb-rail-fill {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  min-height: 0;
  border-radius: 999px;
  background: linear-gradient(
    to bottom,
    var(--rb-fill-top) 0%,
    var(--rb-fill-mid) 55%,
    var(--rb-fill-end) 100%
  );
  transition: height 140ms linear;
}

/* 填充末端的柔光 */
.rb-glow {
  position: absolute;
  left: 50%;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  transform: translate(-50%, -50%);
  background: radial-gradient(
    circle,
    color-mix(in srgb, var(--rb-accent) 52%, transparent) 0%,
    transparent 70%
  );
  filter: blur(1.5px);
  opacity: 0.9;
  transition: top 140ms linear;
}

/* 跟随位置的锚点 */
.rb-worm {
  position: absolute;
  left: 50%;
  width: 22px;
  height: 34px;
  transform: translate(-50%, -50%);
  transition: top 140ms linear;
}

.rb-sway {
  display: block;
  width: 100%;
  height: 100%;
  transform-origin: 50% 72%;
  animation: rb-sway 2.4s ease-in-out infinite;
}

.rb-svg {
  display: block;
  width: 100%;
  height: 100%;
  overflow: visible;
  filter: drop-shadow(0 2px 3px rgba(15, 23, 42, 0.18));
}

html.dark .rb-svg {
  filter: drop-shadow(0 2px 4px rgba(0, 0, 0, 0.55));
}

/* 眨眼：每 ~4s 一次，快速闭合再打开 */
.rb-eyes {
  transform-box: fill-box;
  transform-origin: center;
  animation: rb-blink 4.2s linear infinite;
}

.rb-star {
  opacity: 0;
  transform-box: fill-box;
  transform-origin: center;
}

.rb-flower {
  opacity: 0;
  transform-box: fill-box;
  transform-origin: center;
}

.rb-mouth {
  opacity: 0;
  transition: opacity 0.25s ease;
}

/* 完成态：开花 + 笑脸 + 星星闪一下 */
.rb-sway.is-done .rb-flower {
  animation: rb-bloom 0.8s cubic-bezier(0.34, 1.56, 0.64, 1) forwards;
}

.rb-sway.is-done .rb-mouth {
  opacity: 1;
}

.rb-sway.is-done .rb-star {
  animation: rb-star-pop 1.2s ease-out both;
}

.rb-sway.is-done .rb-star-1 {
  animation-delay: 0.08s;
}

.rb-sway.is-done .rb-star-2 {
  animation-delay: 0.24s;
}

.rb-sway.is-done .rb-star-3 {
  animation-delay: 0.4s;
}

@keyframes rb-sway {
  0%,
  100% {
    transform: rotate(-3deg);
  }
  50% {
    transform: rotate(3deg);
  }
}

@keyframes rb-sway-narrow {
  0%,
  100% {
    transform: rotate(-2deg);
  }
  50% {
    transform: rotate(2deg);
  }
}

@keyframes rb-blink {
  0%,
  90%,
  100% {
    transform: scaleY(1);
  }
  93%,
  96% {
    transform: scaleY(0.12);
  }
  98% {
    transform: scaleY(1);
  }
}

@keyframes rb-bloom {
  from {
    opacity: 0;
    transform: scale(0.2) rotate(-25deg);
  }
  to {
    opacity: 1;
    transform: scale(1) rotate(0deg);
  }
}

@keyframes rb-star-pop {
  0% {
    opacity: 0;
    transform: scale(0.2);
  }
  30% {
    opacity: 1;
    transform: scale(1.15);
  }
  60% {
    opacity: 1;
    transform: scale(0.9);
  }
  100% {
    opacity: 0;
    transform: scale(0.2);
  }
}

/* 窄屏：左侧留给正文的 padding 只有 16px，缩小整体并贴住左缘，避免压到首字。
   ≤720 按 spec 缩放 0.85 并下移；721–820 正文两侧没有余量，也缩一档。 */
@media (max-width: 820px) {
  .reading-buddy {
    left: 9px;
    transform: scale(0.85);
    transform-origin: left top;
  }
}

@media (max-width: 820px) and (min-width: 721px) {
  .reading-buddy {
    left: 8px;
    transform: scale(0.82);
  }
}

@media (max-width: 720px) {
  .reading-buddy {
    left: 8px;
    top: 22vh;
    height: 48vh;
    transform: scale(0.85);
  }

  /* 窄屏左槽只有 16px：摇摆收到 ±2°，避免摆动时越过卡片左缘造成贴边错觉 */
  .rb-sway {
    animation-name: rb-sway-narrow;
  }
}

/* 1440 大屏放大一档（审计 §4）：左槽 219px 足够，22×34 → 28×42 才看得出是进度 */
@media (min-width: 1200px) {
  .reading-buddy,
  .rb-rail {
    width: 4px;
  }

  .rb-rail-base {
    background-image: repeating-linear-gradient(
      to bottom,
      var(--rb-track) 0 4px,
      transparent 4px 10px
    );
  }

  .rb-worm {
    width: 28px;
    height: 42px;
  }
}

/* 1025–1100：桌面 TOC 侧栏出现，正文改为左对齐后左槽只剩 24px；
   默认轨道 left 为 clamp(10px, 3vw, 36px)（此区间约 31–33px）会压首字与封面左缘。
   与 721–820 同策略：贴左缘并缩小，1101+ 正文重新居中、保持默认布局。 */
@media (min-width: 1025px) and (max-width: 1100px) {
  .reading-buddy {
    left: 8px;
    transform: scale(0.82);
    transform-origin: left top;
  }
}

/* 减少动态：关闭摇摆/眨眼/星星与位置过渡，保留静态完成态 */
@media (prefers-reduced-motion: reduce) {
  .rb-sway,
  .rb-eyes,
  .rb-sway.is-done .rb-star {
    animation: none !important;
  }

  .rb-worm,
  .rb-rail-fill,
  .rb-glow {
    transition: none;
  }

  .rb-sway.is-done .rb-flower {
    animation: none;
    opacity: 1;
    transform: none;
  }
}
</style>
