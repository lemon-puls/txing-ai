<template>
  <SectionCard
    id="section-hero"
    title="Hero 顶部"
    icon="UserFilled"
    description="前台首屏：头像、状态徽标、姓名与副标题（支持打字机效果）"
  >
    <div v-loading="saving" class="hero-layout">
      <el-form :model="form" label-width="90px" class="hero-form">
        <el-form-item label="头像图片">
          <!-- 上传后持久化 COS key（form.avatarImage），预览用签名 URL（avatarPreview） -->
          <!-- persist the COS key; the preview keeps the signed URL -->
          <MediaUploader
            v-model="avatarPreview"
            media-type="image"
            key-prefix="avatar"
            :width="120"
            :height="120"
            placeholder="上传头像"
            :max-size="10"
            @change="(info) => (form.avatarImage = info.key)"
          />
        </el-form-item>
        <el-form-item label=" ">
          <el-button round text type="danger" :disabled="!form.avatarImage" @click="clearAvatar">清除图片，改用文字占位</el-button>
        </el-form-item>
        <el-form-item label="头像文字">
          <el-input v-model="form.avatarText" maxlength="5" show-word-limit placeholder="如 T，未上传图片时展示在圆形头像中心" class="hero-input" />
        </el-form-item>
        <el-form-item label="状态徽标">
          <el-input v-model="form.statusText" placeholder="如 Ready for New Challenges，头像下方胶囊" class="hero-input" />
        </el-form-item>
        <el-form-item label="主标题姓名">
          <el-input v-model="form.name" placeholder="如 Txing，前台以打字机+霓虹效果展示" class="hero-input" />
        </el-form-item>
        <el-form-item label="副标题">
          <el-input v-model="form.subtitle" placeholder="姓名下方打字机逐字输出的副标题" type="textarea" :rows="2" class="hero-input" />
        </el-form-item>
        <el-form-item label="快捷提问">
          <TagsInput v-model="form.quickQuestions" placeholder="输入问题后回车，如 他做过最有挑战的项目？" />
        </el-form-item>
        <el-form-item>
          <el-button round type="primary" :loading="saving" @click="save">保存</el-button>
          <span class="form-tip">保存后前台立即生效</span>
        </el-form-item>
      </el-form>

      <!-- 右侧实时预览卡：纯 CSS 复刻前台 Hero 视觉，随输入即时变化 -->
      <!-- live preview card: pure-CSS replica of the front hero, updates as you type -->
      <div class="hero-preview">
        <div class="hp-avatar">
          <span class="hp-ring hp-ring--1" />
          <span class="hp-ring hp-ring--2" />
          <div class="hp-avatar-circle">
            <img v-if="avatarPreview" :src="avatarPreview" class="hp-avatar-img" alt="" />
            <template v-else>{{ form.avatarText || 'T' }}</template>
            <!-- 复刻前台：右下角在线绿点 -->
            <!-- mirrors the front: presence dot at the bottom-right -->
            <span v-if="form.statusText" class="hp-badge" />
          </div>
        </div>
        <transition name="hp-fade" mode="out-in">
          <div v-if="form.statusText" :key="form.statusText" class="hp-status">
            {{ form.statusText }}
          </div>
        </transition>
        <div class="hp-name">你好，我是 {{ form.name || '...' }}</div>
        <div class="hp-subtitle">{{ form.subtitle || '副标题将在这里逐字打出' }}</div>
      </div>
    </div>
  </SectionCard>
</template>

<script setup>
// Hero 单例区块：表单 + 前台视觉预览
// Hero singleton section: form + front-style visual preview
import { ref, reactive, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { defaultApi } from '@/api'
import SectionCard from './SectionCard.vue'
import MediaUploader from '@/components/common/MediaUploader.vue'
import TagsInput from './editors/TagsInput.vue'

const props = defineProps({
  data: { type: Object, default: null }
})
const emit = defineEmits(['changed'])

const form = reactive({ avatarText: '', avatarImage: '', statusText: '', name: '', subtitle: '', quickQuestions: [] })
// 头像图片预览 URL（签名地址，仅展示用；落库的是 form.avatarImage 里的 COS key）
// avatar image preview URL (signed, display only; the COS key persisted is form.avatarImage)
const avatarPreview = ref('')
const saving = ref(false)

// 父组件加载完成后回填（仅已知字段，避免带入多余属性）
// backfill from parent load (known fields only)
watch(
  () => props.data,
  (v) => {
    if (!v) return
    form.avatarText = v.avatarText || ''
    form.avatarImage = v.avatarImageKey || ''
    avatarPreview.value = v.avatarImage || ''
    form.statusText = v.statusText || ''
    form.name = v.name || ''
    form.subtitle = v.subtitle || ''
    form.quickQuestions = [...(v.quickQuestions || [])]
  },
  { immediate: true }
)

const clearAvatar = () => {
  form.avatarImage = ''
  avatarPreview.value = ''
}

const save = async () => {
  saving.value = true
  try {
    const payload = {
      avatarText: form.avatarText,
      avatarImage: form.avatarImage,
      statusText: form.statusText,
      name: form.name,
      subtitle: form.subtitle,
      quickQuestions: form.quickQuestions
    }
    const res = await defaultApi.apiAdminAboutHeroPut(payload)
    if (res?.code === 0) {
      ElMessage.success('保存成功')
      emit('changed')
    } else {
      ElMessage.error(res?.msg || '保存失败')
    }
  } catch (e) {
    ElMessage.error('保存失败：' + (e?.body?.msg || e.message))
  } finally {
    saving.value = false
  }
}
</script>

<style lang="scss" scoped>
.hero-layout {
  display: grid;
  grid-template-columns: minmax(320px, 1fr) minmax(300px, 380px);
  gap: 24px;
  align-items: start;

  @media (max-width: 900px) {
    grid-template-columns: 1fr;
  }
}

.hero-form {
  .hero-input {
    max-width: 420px;
  }

  .form-tip {
    margin-left: 12px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

// ===== 前台视觉预览卡 =====
.hero-preview {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  padding: 36px 24px;
  border-radius: 16px;
  color: #fff;
  text-align: center;
  background: linear-gradient(135deg, var(--el-color-primary), #6366f1);
  box-shadow: 0 10px 30px var(--el-color-primary-light-7);
  overflow: hidden;

  .hp-avatar {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;

    .hp-avatar-circle {
      position: relative;
      z-index: 1; // 压住下方铭牌上缘，复刻前台"铭牌塞进圆底后面"
      width: 96px;
      height: 96px;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 40px;
      font-weight: 900;
      color: #fff;
      background: rgb(255 255 255 / 18%);
      border: 2px solid rgb(255 255 255 / 35%);
      backdrop-filter: blur(6px);
      // 不能用 overflow:hidden 裁图：会把头像右下角的在线绿点一起裁掉；
      // 改为图片自身圆角（前台头像也是这个做法）
      // no overflow:hidden here — it would clip the presence dot; round the image itself
      overflow: visible;

      .hp-avatar-img {
        width: 100%;
        height: 100%;
        object-fit: cover;
        border-radius: 50%;
      }

      // 复刻前台：头像右下角在线绿点
      // mirrors the front presence dot
      .hp-badge {
        position: absolute;
        right: 6px;
        bottom: 6px;
        width: 13px;
        height: 13px;
        border-radius: 50%;
        background: radial-gradient(circle at 32% 30%, #4ade80, #16a34a);
        border: 2px solid rgb(255 255 255 / 96%);
        box-shadow: 0 1px 6px rgb(22 163 74 / 45%);
        z-index: 3;
      }
    }

    // 双层扩散环，复刻前台 pulse-ring
    // double pulse rings, echoing the front hero
    .hp-ring {
      position: absolute;
      inset: 0;
      margin: auto;
      width: 96px;
      height: 96px;
      border-radius: 50%;
      border: 1px solid rgb(255 255 255 / 45%);
      animation: hp-pulse 2.4s ease-out infinite;

      &--2 {
        animation-delay: 1.2s;
      }
    }
  }

  // 复刻前台状态文案：无容器的 eyebrow 小字，在线语义交给头像角标
  // mirrors the front eyebrow: plain small text, presence handled by the avatar dot
  .hp-status {
    font-size: 11px;
    font-weight: 500;
    letter-spacing: 0.1em;
    color: rgb(255 255 255 / 82%);
  }

  .hp-name {
    font-size: 24px;
    font-weight: 800;
    letter-spacing: 0.5px;
  }

  .hp-subtitle {
    font-size: 13px;
    opacity: 0.85;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

@keyframes hp-pulse {
  0% {
    transform: scale(1);
    opacity: 0.7;
  }

  100% {
    transform: scale(1.55);
    opacity: 0;
  }
}

.hp-fade-enter-active,
.hp-fade-leave-active {
  transition: opacity 0.2s ease;
}

.hp-fade-enter-from,
.hp-fade-leave-to {
  opacity: 0;
}
</style>
