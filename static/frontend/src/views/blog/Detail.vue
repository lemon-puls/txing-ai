<template>
  <div class="blog-page">
    <div class="blog-container">
      <el-empty description="文章详情建设中" />
    </div>
  </div>
</template>

<script setup>
import { useRoute } from 'vue-router'

defineOptions({ name: 'BlogDetail' })
const route = useRoute()
</script>

<style scoped>
.blog-page {
  flex: 1;
  padding: 56px 24px 96px;
}

.blog-container {
  max-width: 760px;
  margin: 0 auto;
}
</style>
