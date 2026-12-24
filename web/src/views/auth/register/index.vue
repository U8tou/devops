<!-- 注册页面 -->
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
          <h3 class="title">{{ $t('register.title') }}</h3>
          <p v-if="settings?.allowRegister" class="sub-title">{{ $t('register.subTitle') }}</p>
          <ElSkeleton v-if="pending" class="mt-7.5" :rows="4" animated />
          <div v-else-if="!settings" class="mt-7.5">
            <p>{{ $t('verification.failed') }}</p>
            <ElButton class="mt-4" @click="load">{{ $t('verification.retry') }}</ElButton>
          </div>
          <div v-else-if="!settings.allowRegister" class="mt-7.5">
            <ElAlert type="info" show-icon :closable="false" :title="$t('register.closed')" />
            <ElButton
              class="mt-5 w-full custom-height"
              type="primary"
              @click="props.drawer ? emit('login') : router.replace({ name: 'Login' })"
            >
              {{ $t('register.backToLogin') }}
            </ElButton>
          </div>
          <ElForm
            v-else
            class="mt-7.5"
            ref="formRef"
            :model="formData"
            :rules="rules"
            :validate-on-rule-change="false"
            label-position="top"
            :key="formKey"
          >
            <ElFormItem prop="username">
              <ElInput
                class="custom-height"
                v-model.trim="formData.username"
                :prefix-icon="User"
                :placeholder="$t('register.placeholder.username')"
              />
            </ElFormItem>

            <ElFormItem prop="email">
              <ElInput
                class="custom-height"
                v-model.trim="formData.email"
                :prefix-icon="Message"
                type="email"
                autocomplete="email"
                :placeholder="$t('register.placeholder.email')"
              />
            </ElFormItem>

            <ElFormItem prop="phone">
              <PhoneNumberInput
                v-model.trim="formData.phone"
                v-model:area="formData.phoneArea"
                class="custom-height"
                :prefix-icon="Cellphone"
                :placeholder="$t('register.placeholder.phone')"
              />
            </ElFormItem>

            <ElFormItem v-if="enabled" prop="code">
              <VerificationCode
                v-model="formData.code"
                :settings="settings"
                purpose="register"
                :username="formData.username"
                :contact="verificationContact"
                :validate="() => formRef?.validateField(['username', contactField])"
                :disabled="loading"
              />
            </ElFormItem>

            <ElFormItem prop="password">
              <ElInput
                class="custom-height"
                v-model.trim="formData.password"
                :prefix-icon="Lock"
                :placeholder="$t('register.placeholder.password')"
                type="password"
                autocomplete="off"
                show-password
              />
            </ElFormItem>

            <ElFormItem prop="confirmPassword">
              <ElInput
                class="custom-height"
                v-model.trim="formData.confirmPassword"
                :prefix-icon="CircleCheck"
                :placeholder="$t('register.placeholder.confirmPassword')"
                type="password"
                autocomplete="off"
                @keyup.enter="register"
                show-password
              />
            </ElFormItem>

            <ElFormItem prop="agreement">
              <ElCheckbox
                v-model="formData.agreement"
                @focusout="formRef?.validateField('agreement').catch(() => false)"
              >
                {{ $t('register.agreeText') }}
                <RouterLink
                  style="color: var(--theme-color); text-decoration: none"
                  to="/privacy-policy"
                  >{{ $t('register.privacyPolicy') }}</RouterLink
                >
              </ElCheckbox>
            </ElFormItem>

            <div style="margin-top: 15px">
              <ElButton
                class="w-full custom-height"
                type="primary"
                @click="register"
                :loading="loading"
                v-ripple
              >
                {{ $t('register.submitBtnText') }}
              </ElButton>
            </div>

            <div class="mt-5 flex-c gap-1 text-sm text-g-600">
              <span>{{ $t('register.hasAccount') }}</span>
              <button
                v-if="props.drawer"
                type="button"
                class="c-p text-theme"
                :disabled="loading"
                @click="emit('login')"
              >
                {{ $t('register.toLogin') }}
              </button>
              <RouterLink v-else class="text-theme" :to="{ name: 'Login' }">{{
                $t('register.toLogin')
              }}</RouterLink>
            </div>
          </ElForm>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { useI18n } from 'vue-i18n'
  import type { FormInstance, FormRules } from 'element-plus'
  import { Cellphone, CircleCheck, Lock, Message, User } from '@element-plus/icons-vue'
  import { fetchRegister } from '@/api/auth'
  import { userContactRules } from '@/utils/form/user-contact'
  import { validatePhone } from '@/utils/form/validator'
  import { useVerification } from '../useVerification'
  import VerificationCode from '../VerificationCode.vue'
  import PhoneNumberInput from '@/components/core/forms/PhoneNumberInput.vue'

  defineOptions({ name: 'Register' })

  const props = defineProps<{ drawer?: boolean }>()
  const emit = defineEmits<{ login: []; registered: [] }>()

  interface RegisterForm {
    username: string
    email: string
    phoneArea: string
    phone: string
    code: string
    password: string
    confirmPassword: string
    agreement: boolean
  }

  const USERNAME_MIN_LENGTH = 3
  const USERNAME_MAX_LENGTH = 20
  const PASSWORD_MIN_LENGTH = 6

  const { t, locale } = useI18n()
  const router = useRouter()
  const formRef = ref<FormInstance>()
  const { settings, pending, enabled, load } = useVerification()
  const contactField = computed(() => (settings.value?.notify === 'sms' ? 'phone' : 'email'))
  const verificationContact = computed(() =>
    settings.value?.notify === 'sms'
      ? `${formData.phoneArea}${formData.phone.trim()}`
      : formData.email.trim()
  )
  const loading = ref(false)
  const formKey = ref(0)

  // 监听语言切换，重置表单
  watch(locale, () => {
    formKey.value++
  })

  const formData = reactive<RegisterForm>({
    username: '',
    email: '',
    phoneArea: '+86',
    phone: '',
    code: '',
    password: '',
    confirmPassword: '',
    agreement: false
  })

  /**
   * 验证确认密码
   * 检查确认密码是否与密码一致
   */
  const validateConfirmPassword = (
    _rule: any,
    value: string,
    callback: (error?: Error) => void
  ) => {
    if (!value) {
      callback(new Error(t('register.rule.confirmPasswordRequired')))
      return
    }

    if (value !== formData.password) {
      callback(new Error(t('register.rule.passwordMismatch')))
      return
    }

    callback()
  }

  /**
   * 验证用户协议
   * 确保用户已勾选同意协议
   */
  const validateAgreement = (_rule: any, value: boolean, callback: (error?: Error) => void) => {
    if (!value) {
      callback(new Error(t('register.rule.agreementRequired')))
      return
    }
    callback()
  }

  const validateRegistrationPhone = (value: string) => {
    const phone = value.trim()
    if (!/^\d{4,14}$/.test(phone) || !/^\+[1-9]\d{0,3}$/.test(formData.phoneArea)) return false
    if (formData.phoneArea === '+86') return validatePhone(phone)
    return /^\+[1-9]\d{1,14}$/.test(`${formData.phoneArea}${phone}`)
  }

  const rules = computed<FormRules<RegisterForm>>(() => ({
    ...userContactRules(t),
    phone: [
      { required: true, message: t('register.placeholder.phone'), trigger: 'blur' },
      {
        validator: (_rule, value: string) => !value || validateRegistrationPhone(value),
        message: t('sys.user.phoneFormatRule'),
        trigger: 'blur'
      }
    ],
    code: enabled.value
      ? [
          {
            required: true,
            pattern: /^\d{6}$/,
            message: t('verification.invalid'),
            trigger: 'blur'
          }
        ]
      : [],
    username: [
      { required: true, message: t('register.placeholder.username'), trigger: 'blur' },
      {
        min: USERNAME_MIN_LENGTH,
        max: USERNAME_MAX_LENGTH,
        message: t('register.rule.usernameLength'),
        trigger: 'blur'
      }
    ],
    password: [
      { required: true, message: t('register.placeholder.password'), trigger: 'blur' },
      {
        min: PASSWORD_MIN_LENGTH,
        max: 20,
        message: t('register.rule.passwordLength'),
        trigger: 'blur'
      }
    ],
    confirmPassword: [{ required: true, validator: validateConfirmPassword, trigger: 'blur' }],
    agreement: [{ validator: validateAgreement, trigger: 'blur' }]
  }))

  /**
   * 注册用户
   * 验证表单后提交注册请求
   */
  const register = async () => {
    if (!formRef.value || loading.value || !settings.value?.allowRegister) return

    try {
      await formRef.value.validate()
      loading.value = true

      await fetchRegister({
        userName: formData.username,
        email: formData.email.trim(),
        phoneArea: formData.phoneArea,
        phone: formData.phone.trim(),
        code: enabled.value ? formData.code : undefined,
        password: formData.password
      })

      ElMessage.success(t('register.success'))
      if (props.drawer) {
        emit('registered')
      } else {
        void router.replace('/')
      }
    } catch (error: any) {
      if (error?.msg) {
        ElMessage.error(error.msg)
      }
    } finally {
      loading.value = false
    }
  }
</script>

<style scoped>
  @import '../login/style.css';
</style>
