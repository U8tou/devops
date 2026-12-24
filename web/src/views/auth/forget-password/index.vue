<template>
  <div
    class="auth-page--verification flex w-full h-screen"
    :class="{ 'auth-page--drawer': props.drawer }"
  >
    <LoginLeftView v-if="!props.drawer" />
    <div class="relative flex-1">
      <AuthTopBar v-if="!props.drawer" />
      <div class="auth-right-wrap">
        <div class="form">
          <h3 class="title">{{ $t('forgetPassword.title') }}</h3>
          <p v-if="enabled" class="contact-hint">{{ contactHint }}</p>
          <ElSkeleton v-if="pending" class="mt-7.5" :rows="4" animated />
          <div v-else-if="!settings" class="mt-7.5">
            <p>{{ $t('verification.failed') }}</p>
            <ElButton class="mt-4" @click="load">{{ $t('verification.retry') }}</ElButton>
          </div>
          <ElAlert
            v-else-if="!enabled"
            class="mt-7.5"
            type="info"
            show-icon
            :closable="false"
            :title="$t('forgetPassword.contactAdmin')"
          />
          <ElForm
            v-else
            ref="formRef"
            class="mt-7.5"
            :model="form"
            :rules="rules"
            :validate-on-rule-change="false"
            label-position="top"
            @submit.prevent="submit"
          >
            <ElFormItem prop="userName">
              <ElInput
                v-model.trim="form.userName"
                :prefix-icon="User"
                class="custom-height"
                autocomplete="username"
                :placeholder="$t('register.placeholder.username')"
              />
            </ElFormItem>
            <ElFormItem prop="code">
              <VerificationCode
                v-model="form.code"
                purpose="reset"
                :settings="settings"
                :username="form.userName"
                :validate="() => formRef?.validateField('userName')"
                :disabled="loading"
              />
            </ElFormItem>
            <ElFormItem prop="newPassword">
              <ElInput
                v-model.trim="form.newPassword"
                :prefix-icon="Lock"
                class="custom-height"
                type="password"
                autocomplete="new-password"
                show-password
                :placeholder="$t('forgetPassword.password')"
              />
            </ElFormItem>
            <ElFormItem prop="confirm">
              <ElInput
                v-model.trim="form.confirm"
                :prefix-icon="CircleCheck"
                class="custom-height"
                type="password"
                autocomplete="new-password"
                show-password
                :placeholder="$t('forgetPassword.confirm')"
              />
            </ElFormItem>
            <ElButton
              class="w-full custom-height"
              type="primary"
              native-type="submit"
              :loading="loading"
            >
              {{ $t('forgetPassword.submitBtnText') }}
            </ElButton>
          </ElForm>
          <div class="mt-4">
            <ElButton class="w-full custom-height" :disabled="loading" plain @click="toLogin()">
              {{ $t('forgetPassword.backBtnText') }}
            </ElButton>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { useI18n } from 'vue-i18n'
  import type { FormInstance, FormRules } from 'element-plus'
  import { CircleCheck, Lock, User } from '@element-plus/icons-vue'
  import { fetchResetPassword } from '@/api/auth'
  import { useVerification } from '../useVerification'
  import VerificationCode from '../VerificationCode.vue'

  defineOptions({ name: 'ForgetPassword' })
  const props = defineProps<{ drawer?: boolean }>()
  const emit = defineEmits<{ login: [username?: string] }>()
  const router = useRouter()
  const { t } = useI18n()
  const { settings, pending, enabled, load } = useVerification()
  const contactHint = computed(() =>
    settings.value?.notify === 'sms' ? t('forgetPassword.smsHint') : t('forgetPassword.emailHint')
  )
  const loading = ref(false)
  const formRef = ref<FormInstance>()
  const form = reactive({ userName: '', code: '', newPassword: '', confirm: '' })

  const rules = computed<FormRules<typeof form>>(() => ({
    userName: [
      { required: true, max: 30, message: t('register.placeholder.username'), trigger: 'blur' }
    ],
    code: [
      { required: true, pattern: /^\d{6}$/, message: t('verification.invalid'), trigger: 'blur' }
    ],
    newPassword: [
      {
        required: true,
        min: 6,
        max: 20,
        message: t('register.rule.passwordLength'),
        trigger: 'blur'
      }
    ],
    confirm: [
      { required: true, message: t('forgetPassword.confirm'), trigger: 'blur' },
      {
        validator: (_, value) => value === form.newPassword,
        message: t('register.rule.passwordMismatch'),
        trigger: 'blur'
      }
    ]
  }))

  async function submit() {
    if (!formRef.value || !enabled.value || loading.value) return
    if (!(await formRef.value.validate().catch(() => false))) return
    loading.value = true
    const { userName, code, newPassword } = form
    try {
      await fetchResetPassword({ userName, code, newPassword })
      ElMessage.success(t('forgetPassword.success'))
      toLogin(userName)
    } catch {
      // 请求错误由 HTTP 层统一提示，保留表单供用户修正。
    } finally {
      loading.value = false
    }
  }

  function toLogin(username?: string) {
    if (props.drawer) emit('login', username)
    else void router.push({ name: 'Login' })
  }
</script>

<style scoped>
  @import '../login/style.css';

  .contact-hint {
    margin-top: 22px;
    margin-bottom: -8px;
    font-size: 13px;
    line-height: 20px;
    color: var(--el-text-color-secondary);
  }
</style>
