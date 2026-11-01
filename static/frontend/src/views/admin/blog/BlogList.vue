<template>
  <div class="page-container">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="page-icon"><Document /></el-icon>
        <div>
          <h2>博客管理</h2>
          <p>Markdown 文章、系列与主题管理</p>
        </div>
      </div>
      <div class="header-actions">
        <el-button rounded @click="$router.push('/admin/blog/series')">系列管理</el-button>
        <el-button rounded @click="$router.push('/admin/blog/themes')">主题管理</el-button>
        <el-button type="primary" rounded @click="$router.push('/admin/blog/editor')">新建文章</el-button>
      </div>
    </div>

    <el-card class="table-card" shadow="never">
      <el-empty description="文章管理建设中" />
    </el-card>
  </div>
</template>

<script setup>
defineOptions({ name: 'AdminBlogList' })
</script>

<style scoped>
.page-container {
  padding: 24px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.page-icon {
  font-size: 32px;
  color: var(--el-color-primary);
}

.header-left h2 {
  margin: 0;
  font-size: 22px;
  color: var(--el-text-color-primary);
}

.header-left p {
  margin: 4px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.table-card {
  border-radius: 14px;
  box-shadow: 0 6px 24px rgba(0, 0, 0, 0.04);
}
</style>
