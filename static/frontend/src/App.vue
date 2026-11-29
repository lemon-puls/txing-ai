<template>
  <!-- EP 组件按需后，locale 由 config-provider 提供（原 app.use(ElementPlus, {locale})）：
       中文文案供 ElMessageBox / ElDatePicker 等内置文案使用 -->
  <el-config-provider :locale="zhCn">
    <router-view />
    <!-- 全局登录弹窗：登录失效时由 api 层（handle401Error）自动唤起，登录成功广播 tick 让页面自刷新 -->
    <!-- Global login dialog: auto-raised by the api layer on session expiry; login success broadcasts a tick so pages can refetch -->
    <AuthDialog v-model="authVisible" @login-success="notifyAuthResolved" />
  </el-config-provider>
</template>

<script setup>
import { computed } from 'vue'
// 中文 locale：否则 ElMessageBox 等内置文案回退英文（Cancel / OK）
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import AuthDialog from '@/components/AuthDialog.vue'
import { authDialogVisible, notifyAuthResolved } from '@/utils/authPrompt'

// imported ref 经 computed 中转，保证 v-model 双向绑定可靠
// route the imported ref through a computed for a reliable v-model
const authVisible = computed({
  get: () => authDialogVisible.value,
  set: (v) => { authDialogVisible.value = v }
})
</script>

<style>
#app {
  width: 100%;
  /* 不设置 overflow：任何非 visible 值都会让 #app 成为 sticky 的 scrollport，
     导致文章页目录的 position:sticky 失效；document 滚动本身不产生幻影滚动条
     no overflow: any non-visible value makes #app the sticky scrollport and breaks
     the article TOC's position:sticky; document scrolling needs no helper */
}
</style>
