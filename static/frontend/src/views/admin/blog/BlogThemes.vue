<template>
  <div class="page-container">
    <div class="page-header">
      <h2>博客主题</h2>
      <el-button rounded @click="$router.push('/admin/blog')">返回文章</el-button>
    </div>
    <el-card class="table-card" shadow="never">
      <el-empty description="主题管理建设中" />
    </el-card>
  </div>
</template>

<script setup>
defineOptions({ name: 'AdminBlogThemes' })
</script>

<style scoped>
.page-container {
  padding: 24px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
  color: var(--el-text-color-primary);
}

.table-card {
  border-radius: 14px;
}
</style>
