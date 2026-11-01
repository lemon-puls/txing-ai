<template>
  <div class="blog-page">
    <div class="blog-container">
      <h1>归档</h1>
      <el-empty description="归档建设中" />
    </div>
  </div>
</template>

<script setup>
defineOptions({ name: 'BlogArchive' })
</script>

<style scoped>
.blog-page {
  flex: 1;
  padding: 56px 24px 96px;
}

.blog-container {
  max-width: 960px;
  margin: 0 auto;
}

h1 {
  margin: 0 0 24px;
  font-size: 36px;
  color: var(--el-text-color-primary);
}
</style>
