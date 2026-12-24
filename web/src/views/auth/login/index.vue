<!-- 登录页面 -->
<template>
  <div class="flex w-full h-screen" :class="{ 'auth-page--drawer': props.drawer }">
    <LoginLeftView v-if="!props.drawer" />

    <div class="relative flex-1">
      <AuthTopBar v-if="!props.drawer" />

      <div class="auth-right-wrap">
        <div class="form">
          <h3 class="title">{{ $t('login.title') }}</h3>
          <p class="sub-title">{{ $t('login.subTitle') }}</p>
          <ElForm
            ref="formRef"
            :model="formData"
            :rules="rules"
            :validate-on-rule-change="false"
            :key="formKey"
            @keyup.enter="handleSubmit"
            style="margin-top: 25px"
          >
            <ElFormItem prop="username">
              <ElInput
                class="custom-height"
                :prefix-icon="User"
                :placeholder="$t('login.placeholder.username')"
                v-model.trim="formData.username"
              />
            </ElFormItem>
            <ElFormItem prop="password">
              <ElInput
                class="custom-height"
                :prefix-icon="Lock"
                :placeholder="$t('login.placeholder.password')"
                v-model.trim="formData.password"
                type="password"
                autocomplete="off"
                show-password
              />
            </ElFormItem>

            <ElFormItem v-if="captchaEnabled" prop="captchaCode" class="captcha-form-item">
              <div class="captcha-row">
                <ElInput
                  v-model.trim="formData.captchaCode"
                  class="custom-height min-w-0 flex-1"
                  :prefix-icon="Picture"
                  :placeholder="$t('login.placeholder.captcha')"
                  autocomplete="off"
                  maxlength="4"
                />
                <button
                  type="button"
                  class="captcha-image"
                  :class="{ 'captcha-image--busy': captchaRefreshing || captchaRefreshFailed }"
                  :disabled="captchaLoading || captchaRefreshing"
                  :aria-label="$t('login.captchaRefresh')"
                  @click="refreshCaptcha"
                >
                  <img v-if="captchaImage" :src="captchaImage" :alt="$t('login.captchaRefresh')" />
                  <span v-else>{{ $t('login.captchaLoading') }}</span>
                  <span v-if="captchaRefreshing" class="captcha-image__overlay">
                    {{ $t('login.captchaLoading') }}
                  </span>
                  <span v-else-if="captchaRefreshFailed" class="captcha-image__overlay">
                    {{ $t('verification.retry') }}
                  </span>
                </button>
              </div>
            </ElFormItem>
            <div v-else-if="captchaLoading" class="mt-6 text-sm text-g-600">
              {{ $t('login.captchaLoading') }}
            </div>
            <div v-else-if="captchaLoadFailed" class="mt-6 flex items-center gap-3">
              <span class="text-sm text-[#f56c6c]">{{ $t('login.captchaFailed') }}</span>
              <ElButton text type="primary" @click="refreshCaptcha">
                {{ $t('verification.retry') }}
              </ElButton>
            </div>

            <div class="flex-cb mt-2 text-sm">
              <ElCheckbox v-model="formData.rememberPassword">{{
                $t('login.rememberPwd')
              }}</ElCheckbox>
              <button
                v-if="props.drawer"
                type="button"
                class="c-p text-theme"
                :disabled="loading"
                @click="emit('forgot-password')"
              >
                {{ $t('login.forgetPwd') }}
              </button>
              <RouterLink v-else class="text-theme" :to="{ name: 'ForgetPassword' }">{{
                $t('login.forgetPwd')
              }}</RouterLink>
            </div>

            <div style="margin-top: 30px">
              <ElButton
                class="w-full custom-height"
                type="primary"
                @click="handleSubmit"
                :loading="loading"
                :disabled="
                  captchaLoading ||
                  captchaRefreshing ||
                  captchaRefreshFailed ||
                  captchaLoadFailed ||
                  captchaEnabled === null
                "
                v-ripple
              >
                {{ $t('login.btnText') }}
              </ElButton>
            </div>

            <div v-if="settings?.allowRegister" class="mt-5 flex-c gap-1 text-sm text-g-600">
              <span>{{ $t('login.noAccount') }}</span>
              <button
                v-if="props.drawer"
                type="button"
                class="c-p text-theme"
                :disabled="loading"
                @click="emit('register')"
              >
                {{ $t('login.register') }}
              </button>
              <RouterLink v-else class="text-theme" :to="{ name: 'Register' }">{{
                $t('login.register')
              }}</RouterLink>
            </div>
          </ElForm>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { useUserStore } from '@/store/modules/user'
  import { useI18n } from 'vue-i18n'
  import { HttpError } from '@/utils/http/error'
  import { fetchLogin, fetchLoginCaptcha } from '@/api/auth'
  import { useVerification } from '../useVerification'
  import { type FormInstance, type FormRules } from 'element-plus'
  import { Lock, Picture, User } from '@element-plus/icons-vue'
  import { initializeRoutesAfterLogin } from '@/router/guards/beforeEach'
  import { navigateAfterLogin } from '@/utils/navigation/route'

  defineOptions({ name: 'Login' })

  const props = withDefaults(defineProps<{ drawer?: boolean; initialUsername?: string }>(), {
    drawer: false
  })
  const emit = defineEmits<{
    (event: 'register'): void
    (event: 'forgot-password'): void
  }>()

  const { t, locale } = useI18n()
  const { settings } = useVerification()
  const formKey = ref(0)

  // 监听语言切换，重置表单
  watch(locale, () => {
    formKey.value++
  })

  export interface Account {
    label: string
    userName: string
    password: string
    roles: string[]
  }

  const userStore = useUserStore()
  const router = useRouter()
  const captchaEnabled = ref<boolean | null>(null)
  const captchaLoading = ref(true)
  const captchaRefreshing = ref(false)
  const captchaRefreshFailed = ref(false)
  const captchaLoadFailed = ref(false)
  const captchaId = ref('')
  const captchaImage = ref('')

  const formRef = ref<FormInstance>()

  const formData = reactive({
    username: props.initialUsername || 'super',
    password: props.initialUsername ? '' : '123456',
    captchaCode: '',
    rememberPassword: true
  })

  const rules = computed<FormRules>(() => ({
    username: [{ required: true, message: t('login.placeholder.username'), trigger: 'blur' }],
    password: [{ required: true, message: t('login.placeholder.password'), trigger: 'blur' }],
    captchaCode: captchaEnabled.value
      ? [
          { required: true, message: t('login.placeholder.captcha'), trigger: 'blur' },
          {
            min: 4,
            max: 4,
            pattern: /^[A-Za-z0-9]{4}$/,
            message: t('login.placeholder.captcha'),
            trigger: 'blur'
          }
        ]
      : []
  }))

  const loading = ref(false)
  onMounted(() => void refreshCaptcha())

  async function refreshCaptcha() {
    const initialLoad = captchaEnabled.value !== true
    if (initialLoad) {
      captchaLoading.value = true
      captchaLoadFailed.value = false
      captchaEnabled.value = null
    } else {
      captchaRefreshing.value = true
      captchaRefreshFailed.value = false
    }

    try {
      const result = await fetchLoginCaptcha()
      const nextCaptchaId = result.codeId || ''
      const nextCaptchaImage = result.image || ''
      if (result.enabled && (!nextCaptchaId || !nextCaptchaImage)) {
        if (initialLoad) {
          captchaEnabled.value = null
          captchaLoadFailed.value = true
        } else {
          captchaRefreshFailed.value = true
        }
        return
      }

      captchaEnabled.value = result.enabled
      captchaId.value = nextCaptchaId
      captchaImage.value = nextCaptchaImage
      formData.captchaCode = ''
    } catch {
      if (initialLoad) captchaLoadFailed.value = true
      else captchaRefreshFailed.value = true
    } finally {
      if (initialLoad) captchaLoading.value = false
      else captchaRefreshing.value = false
    }
  }

  // 登录
  const handleSubmit = async () => {
    if (
      !formRef.value ||
      loading.value ||
      captchaLoading.value ||
      captchaLoadFailed.value ||
      captchaEnabled.value === null
    ) {
      return
    }

    let requestStarted = false
    let loginSucceeded = false
    try {
      // 表单验证
      const valid = await formRef.value.validate()
      if (!valid) return

      loading.value = true
      requestStarted = true

      // 登录请求
      const { username, password } = formData
      const loginParams: Api.Auth.LoginParams = { userName: username, password }
      if (captchaEnabled.value) {
        loginParams.code = formData.captchaCode.trim()
        loginParams.codeId = captchaId.value
      }

      const { token, refreshToken } = await fetchLogin(loginParams)

      // 验证token
      if (!token) {
        throw new Error('Login failed - no token received')
      }

      // 存储 token 和登录状态
      userStore.setToken(token, refreshToken)
      userStore.setLoginStatus(true)

      // 登录完成后立即加载用户菜单和动态路由，跳转页面时复用已注册的路由树。
      await initializeRoutesAfterLogin()

      // 菜单加载期间抽屉可能已经销毁，直接通过路由跳转。
      loginSucceeded = true
      await navigateAfterLogin(router)
    } catch (error) {
      // 处理 HttpError
      if (error instanceof HttpError) {
        // console.log(error.code)
      } else {
        // 处理非 HttpError
        // ElMessage.error('登录失败，请稍后重试')
        console.error('[Login] Unexpected error:', error)
      }
    } finally {
      loading.value = false
      if (requestStarted && !loginSucceeded && captchaEnabled.value) void refreshCaptcha()
    }
  }
</script>

<style scoped>
  @import './style.css';
</style>

<style lang="scss" scoped>
  :deep(.el-select__wrapper) {
    height: 40px !important;
  }

  .captcha-form-item {
    margin-top: 18px;
  }

  .captcha-row {
    display: flex;
    gap: 10px;
    width: 100%;
  }

  .captcha-image {
    position: relative;
    display: flex;
    flex: 0 0 150px;
    align-items: center;
    justify-content: center;
    width: 150px;
    height: 40px;
    padding: 0;
    overflow: hidden;
    cursor: pointer;
    background: var(--el-fill-color-light);
    border: 1px solid var(--el-border-color);
    border-radius: 6px;
  }

  .captcha-image img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .captcha-image span {
    padding-inline: 8px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  .captcha-image__overlay {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgb(241 244 250 / 88%);
  }
</style>
