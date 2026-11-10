<template>
  <template v-for="item in items" :key="item.path">
    <el-sub-menu v-if="item.children?.length" :index="item.path">
      <template #title>
        <el-icon><component :is="item.icon" /></el-icon>
        <span>{{ item.title }}</span>
      </template>
      <el-menu-item v-for="child in item.children" :key="child.path" :index="child.path">
        <el-icon><component :is="child.icon" /></el-icon>
        <template #title>{{ child.title }}</template>
      </el-menu-item>
    </el-sub-menu>
    <el-menu-item v-else :index="item.path">
      <el-icon><component :is="item.icon" /></el-icon>
      <template #title>{{ item.title }}</template>
    </el-menu-item>
  </template>
</template>

<script setup>
defineOptions({ name: 'AdminMenuItems' })

defineProps({
  items: { type: Array, required: true }
})
</script>
