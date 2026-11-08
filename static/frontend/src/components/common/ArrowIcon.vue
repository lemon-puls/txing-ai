<template>
  <svg
    class="blog-arrow"
    :class="{ 'is-left': isLeft }"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
  >
    <g class="blog-arrow-flip">
      <path
        d="M4 12h15"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <path
        d="m13 6 6 6-6 6"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </g>
  </svg>
</template>

<script setup>
import { computed } from 'vue'

// UI 箭头图标：替代博客公开页模板里的文本箭头（→ / ←）。
// - stroke: currentColor → 颜色随文字继承，链接 hover 变 accent 时箭头同步变色
// - 方向 left 用内层 g 的 scaleX(-1) 翻转实现，与父级设置在根元素上的 hover 平移互不干扰
// - 父级 hover 平移微动效（±3px）由各使用处在「顶层」写规则（scoped 嵌套 :deep 编译成
//   `.parent [data-v] .child` 命中不了子组件根元素）：
//     `.xxx:hover .blog-arrow { transform: translateX(3px) }`（左箭头用 -3px）
defineOptions({ name: 'BlogArrow' })

const props = defineProps({
  direction: {
    type: String,
    default: 'right',
    validator: (v) => ['left', 'right'].includes(v)
  },
  size: { type: Number, default: 14 }
})

const isLeft = computed(() => props.direction === 'left')
</script>

<style scoped>
.blog-arrow {
  flex-shrink: 0;
  display: inline-block;
  vertical-align: -0.12em;
  overflow: visible;
  /* 根元素只负责父级 hover 平移的过渡；翻转在内层 g，避免 transform 覆盖 */
  transition: transform 200ms ease-out;
}

.blog-arrow-flip {
  transform-origin: center;
}

.blog-arrow.is-left .blog-arrow-flip {
  transform: scaleX(-1);
}
</style>
