<template>
  <svg
    class="arrow-icon"
    :class="{ 'is-left': isLeft }"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
  >
    <g class="arrow-icon-flip">
      <path
        d="M9 18l6-6-6-6"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </g>
  </svg>
</template>

<script setup>
import { computed } from 'vue'

// 通用 UI 箭头图标：替代模板里的文本箭头（→ / ←）。
// - 造型为无横线的 chevron（›），避免与字符箭头同形，一眼可辨是图标
// - stroke: currentColor → 颜色随文字继承，链接 hover 变 accent 时箭头同步变色
// - 方向 left 用内层 g 的 scaleX(-1) 翻转实现，与父级设置在根元素上的 hover 平移互不干扰
// - 父级 hover 平移微动效（±3px）由各使用处在「顶层」写规则（scoped 嵌套 :deep 编译成
//   `.parent [data-v] .child` 命中不了子组件根元素）：
//     `.xxx:hover .arrow-icon { transform: translateX(3px) }`（左箭头用 -3px）
defineOptions({ name: 'ArrowIcon' })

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
.arrow-icon {
  flex-shrink: 0;
  display: inline-block;
  vertical-align: -0.12em;
  overflow: visible;
  /* 根元素只负责父级 hover 平移的过渡；翻转在内层 g，避免 transform 覆盖 */
  transition: transform 200ms ease-out;
}

.arrow-icon-flip {
  transform-origin: center;
}

.arrow-icon.is-left .arrow-icon-flip {
  transform: scaleX(-1);
}
</style>
