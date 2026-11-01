<template>
  <div class="editor-container">
    <el-card shadow="never" class="editor-card">
      <el-empty description="博客编辑器建设中" />
    </el-card>
  </div>
</template>

<script setup>
defineOptions({ name: 'AdminBlogEditor' })
</script>

<style scoped>
.editor-container {
  min-height: 100vh;
  padding: 24px;
  box-sizing: border-box;
  background: var(--el-bg-color-page);
}

.editor-card {
  border-radius: 14px;
}
</style>
