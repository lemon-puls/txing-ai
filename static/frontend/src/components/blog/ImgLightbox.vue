<template>
  <Teleport to="body">
    <Transition name="blog-lightbox-fade">
      <div
        v-if="visible"
        class="blog-lightbox"
        role="dialog"
        aria-modal="true"
        :aria-label="currentAlt ? `图片预览：${currentAlt}` : '图片预览'"
        @click="handleOverlayClick"
      >
        <img :src="currentSrc" :alt="currentAlt" class="blog-lightbox-img" draggable="false" @click.stop />

        <button
          v-if="index > 0"
          type="button"
          class="blog-lightbox-nav is-prev"
          aria-label="上一张图片"
          @click.stop="go(-1)"
        >
          <el-icon :size="22"><ArrowLeft /></el-icon>
        </button>
        <button
          v-if="index < images.length - 1"
          type="button"
          class="blog-lightbox-nav is-next"
          aria-label="下一张图片"
          @click.stop="go(1)"
        >
          <el-icon :size="22"><ArrowRight /></el-icon>
        </button>

        <button
          ref="closeBtnRef"
          type="button"
          class="blog-lightbox-close"
          aria-label="关闭图片预览"
          @click="emitClose"
        >
          <el-icon :size="18"><Close /></el-icon>
        </button>

        <div v-if="images.length > 1" class="blog-lightbox-counter" aria-live="polite">
          {{ index + 1 }} / {{ images.length }}
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
// 博客正文图片灯箱：全屏遮罩 + contain 居中 + 多图翻页（MVP，不做缩放手势）
// 仅由 Detail.vue 的正文点击委托打开；不依赖 Element Plus 弹层，滚动锁自行管理
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  // [{ src, alt }]
  images: { type: Array, default: () => [] },
  index: { type: Number, default: 0 }
})
const emit = defineEmits(['close', 'update:index'])

const closeBtnRef = ref(null)

const currentSrc = computed(() => props.images[props.index]?.src || '')
const currentAlt = computed(() => props.images[props.index]?.alt || '')

function emitClose() {
  emit('close')
}

function go(delta) {
  const next = props.index + delta
  if (next < 0 || next >= props.images.length) return
  emit('update:index', next)
}

// 点图片/箭头/计数不关闭；点遮罩其余区域关闭
function handleOverlayClick(e) {
  if (e.target instanceof Element && e.target.closest('.blog-lightbox-img, .blog-lightbox-nav, .blog-lightbox-close, .blog-lightbox-counter')) return
  emitClose()
}

function onKeydown(e) {
  if (e.key === 'Escape') {
    emitClose()
    return
  }
  // 键盘可操作：左右方向键翻页（端点为 no-op）
  if (e.key === 'ArrowLeft') go(-1)
  if (e.key === 'ArrowRight') go(1)
}

// body 滚动锁：保存/复位原值（不写空串），关闭与卸载双路径兜底
let prevBodyOverflow = ''
let prevBodyPaddingRight = ''

function restoreBody() {
  document.body.style.overflow = prevBodyOverflow
  document.body.style.paddingRight = prevBodyPaddingRight
  prevBodyOverflow = ''
  prevBodyPaddingRight = ''
}

watch(() => props.visible, async (open) => {
  if (open) {
    prevBodyOverflow = document.body.style.overflow
    prevBodyPaddingRight = document.body.style.paddingRight
    const gap = window.innerWidth - document.documentElement.clientWidth
    document.body.style.overflow = 'hidden'
    if (gap > 0) document.body.style.paddingRight = `${gap}px`
    window.addEventListener('keydown', onKeydown)
    await nextTick()
    closeBtnRef.value?.focus()
  } else {
    restoreBody()
    window.removeEventListener('keydown', onKeydown)
  }
})

onBeforeUnmount(() => {
  restoreBody()
  window.removeEventListener('keydown', onKeydown)
})
</script>

<style scoped>
/* 遮罩纯色深底，亮暗主题通用；z-index 高于 EP 弹层（2000+） */
.blog-lightbox {
  position: fixed;
  inset: 0;
  z-index: 3000;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.86);
}

.blog-lightbox-img {
  max-width: 92vw;
  max-height: 88vh;
  object-fit: contain;
  border-radius: 4px;
  user-select: none;
}

.blog-lightbox-close {
  position: absolute;
  top: 16px;
  right: 16px;
  width: 40px;
  height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 1px solid rgba(255, 255, 255, 0.25);
  border-radius: 999px;
  cursor: pointer;
  color: #fff;
  background: rgba(255, 255, 255, 0.12);
  transition: background 0.2s ease;
}

.blog-lightbox-close:hover {
  background: rgba(255, 255, 255, 0.24);
}

.blog-lightbox-nav {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 42px;
  height: 42px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 1px solid rgba(255, 255, 255, 0.25);
  border-radius: 999px;
  cursor: pointer;
  color: #fff;
  background: rgba(255, 255, 255, 0.12);
  transition: background 0.2s ease;
}

.blog-lightbox-nav:hover {
  background: rgba(255, 255, 255, 0.24);
}

.blog-lightbox-nav.is-prev {
  left: 16px;
}

.blog-lightbox-nav.is-next {
  right: 16px;
}

.blog-lightbox-counter {
  position: absolute;
  bottom: 20px;
  left: 50%;
  transform: translateX(-50%);
  padding: 4px 14px;
  border-radius: 999px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.9);
  background: rgba(255, 255, 255, 0.14);
  font-variant-numeric: tabular-nums;
}

.blog-lightbox-close:focus-visible,
.blog-lightbox-nav:focus-visible {
  outline: 2px solid #fff;
  outline-offset: 2px;
}

/* opacity 淡入淡出：纯色遮罩无 backdrop-filter，正常过渡即可 */
.blog-lightbox-fade-enter-active,
.blog-lightbox-fade-leave-active {
  transition: opacity 0.22s ease;
}

.blog-lightbox-fade-enter-from,
.blog-lightbox-fade-leave-to {
  opacity: 0;
}
</style>
