<template>
  <div class="blog-page">
    <div class="blog-container">
      <header class="blog-hero">
        <h1>博客</h1>
        <p>AI 原生写作、知识沉淀与阅读伴侣</p>
        <nav class="blog-nav">
          <router-link to="/blog/archive">归档</router-link>
        </nav>
      </header>
      <el-empty description="内容建设中，敬请期待" />
    </div>
  </div>
</template>

<script setup>
defineOptions({ name: 'BlogList' })
</script>

<style scoped>
.blog-page {
  flex: 1;
  padding: 56px 24px 96px;
}

.blog-container {
  max-width: 1080px;
  margin: 0 auto;
}

.blog-hero h1 {
  margin: 0;
  font-size: 44px;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
}

.blog-hero p {
  margin: 12px 0 0;
  color: var(--el-text-color-secondary);
}

.blog-nav {
  margin-top: 16px;
}

.blog-nav a {
  color: var(--el-color-primary);
  text-decoration: none;
}
</style>
