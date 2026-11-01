<template>
  <div ref="rootRef" class="blog-article md-body" :class="themeClass" :data-theme="theme" v-html="html"></div>
</template>

<script setup>
// 博客正文渲染器：统一 marked/hljs/mermaid/KaTeX 渲染入口与主题容器
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { renderBlogMarkdown, enhanceBlogMarkdown, buildToc } from '@/utils/blogMarkdown'
import '@/styles/blog/themes.scss'

const props = defineProps({
  content: { type: String, default: '' },
  theme: { type: String, default: 'minimal' }
})
const emit = defineEmits(['toc'])

const rootRef = ref(null)
const html = computed(() => renderBlogMarkdown(props.content))
const themeClass = computed(() => `blog-theme-${props.theme || 'minimal'}`)

async function refresh() {
  await nextTick()
  if (!rootRef.value) return
  emit('toc', buildToc(rootRef.value))
  await enhanceBlogMarkdown(rootRef.value)
}

watch(() => props.content, refresh)
onMounted(refresh)
</script>
