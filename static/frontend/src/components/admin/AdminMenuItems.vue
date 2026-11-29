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
        <!-- 菜单红点（如：热点任务失败/部分失败提醒）；侧栏与抽屉共用同一份 badge -->
        <span v-if="badge.includes(child.path)" class="menu-alert-dot" aria-hidden="true"></span>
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
  items: { type: Array, required: true },
  /** 需要显示红点的菜单 path 列表（如热点任务 failed/partial 提醒） */
  badge: { type: Array, default: () => [] }
})
</script>

<style scoped>
.menu-alert-dot {
  position: absolute;
  right: 14px;
  top: 50%;
  width: 8px;
  height: 8px;
  margin-top: -4px;
  border-radius: 50%;
  background: var(--el-color-danger);
  box-shadow: 0 0 6px color-mix(in srgb, var(--el-color-danger) 55%, transparent);
}
</style>
