<template>
  <ElDrawer
    v-model="dialogVisible"
    :title="$t('sys.user.addUser')"
    size="640px"
    direction="rtl"
    destroy-on-close
    @close="initFormData"
  >
    <ElForm
      ref="formRef"
      class="user-form"
      :model="formData"
      :rules="rules"
      label-position="top"
      scroll-to-error
    >
      <ElFormItem :label="$t('sys.user.username')" prop="userName">
        <ElInput
          v-model="formData.userName"
          :prefix-icon="User"
          :placeholder="$t('sys.user.usernamePlaceholder')"
        />
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.nickname')" prop="nickName">
        <ElInput
          v-model="formData.nickName"
          :prefix-icon="EditPen"
          :placeholder="$t('sys.user.nicknamePlaceholder')"
        />
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.phone')" prop="phone">
        <PhoneNumberInput
          v-model.trim="formData.phone"
          v-model:area="formData.phoneArea"
          :prefix-icon="Cellphone"
          :placeholder="$t('sys.user.phonePlaceholder')"
        />
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.email')" prop="email">
        <ElInput
          v-model.trim="formData.email"
          :prefix-icon="Message"
          type="email"
          :placeholder="$t('sys.user.emailPlaceholder')"
        />
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.password')" prop="password">
        <ElInput
          v-model="formData.password"
          :prefix-icon="Lock"
          type="password"
          :placeholder="$t('sys.user.passwordPlaceholder')"
          show-password
        />
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.confirmPassword')" prop="confirmPassword">
        <ElInput
          v-model="formData.confirmPassword"
          :prefix-icon="CircleCheck"
          type="password"
          :placeholder="$t('sys.user.confirmPasswordPlaceholder')"
          show-password
          @keyup.enter="handleSubmit"
        />
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.sex')" prop="sex">
        <ElRadioGroup v-model="formData.sex">
          <ElRadio :value="1">{{ $t('sys.common.sexMale') }}</ElRadio>
          <ElRadio :value="2">{{ $t('sys.common.sexFemale') }}</ElRadio>
          <ElRadio :value="3">{{ $t('sys.common.sexUnknown') }}</ElRadio>
        </ElRadioGroup>
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.address')" prop="address">
        <ElIcon class="textarea-prefix" aria-hidden="true"><Location /></ElIcon>
        <ElInput
          v-model="formData.address"
          type="textarea"
          :rows="2"
          :placeholder="$t('sys.user.addressPlaceholder')"
        />
      </ElFormItem>
      <ElFormItem :label="$t('sys.user.remark')" prop="remark">
        <ElIcon class="textarea-prefix" aria-hidden="true"><Document /></ElIcon>
        <ElInput
          v-model="formData.remark"
          type="textarea"
          :rows="3"
          :placeholder="$t('sys.user.remarkPlaceholder')"
        />
      </ElFormItem>
    </ElForm>

    <template #footer>
      <ElButton @click="dialogVisible = false" :disabled="submitLoading">
        {{ $t('common.cancel') }}
      </ElButton>
      <ElButton type="primary" @click="handleSubmit" :loading="submitLoading">
        {{ $t('common.confirm') }}
      </ElButton>
    </template>
  </ElDrawer>
</template>

<script setup lang="ts">
  import type { FormInstance, FormRules } from 'element-plus'
  import { useI18n } from 'vue-i18n'
  import { ElMessage } from 'element-plus'
  import {
    Cellphone,
    CircleCheck,
    Document,
    EditPen,
    Location,
    Lock,
    Message,
    User
  } from '@element-plus/icons-vue'
  import { fetchAddUser, fetchGetRoleAll } from '@/api/system-manage'
  import PhoneNumberInput from '@/components/core/forms/PhoneNumberInput.vue'
  import { userContactRules, validateUserPhone } from '@/utils/form/user-contact'

  interface Props {
    visible: boolean
    type: string
    userData?: Partial<Api.SystemManage.UserListItem>
  }

  interface Emits {
    (e: 'update:visible', value: boolean): void
    (e: 'submit'): void
  }

  const props = defineProps<Props>()
  const emit = defineEmits<Emits>()

  // 角色列表数据
  const roleList = ref<Api.SystemManage.RoleListItem[]>([])
  const roleListLoading = ref(false)

  // 对话框显示控制
  const dialogVisible = computed({
    get: () => props.visible,
    set: (value) => emit('update:visible', value)
  })

  // 表单实例
  const formRef = ref<FormInstance>()

  // 表单数据
  const formData = reactive({
    userName: '',
    nickName: '',
    phone: '',
    phoneArea: '+86',
    email: '',
    sex: 3,
    password: '',
    confirmPassword: '',
    address: '',
    remark: '',
    avatar: '',
    userType: '00'
  })

  const submitLoading = ref(false)

  const { t } = useI18n()
  // 表单验证规则
  const rules = computed<FormRules>(() => ({
    userName: [
      { required: true, message: t('sys.user.usernamePlaceholder'), trigger: 'blur' },
      { min: 2, max: 30, message: t('sys.user.usernameRule'), trigger: 'blur' }
    ],
    nickName: [
      { required: true, message: t('sys.user.nicknamePlaceholder'), trigger: 'blur' },
      { min: 2, max: 30, message: t('sys.user.usernameRule'), trigger: 'blur' }
    ],
    ...userContactRules(t),
    phone: [
      { required: true, message: t('sys.user.phonePlaceholder'), trigger: 'blur' },
      {
        validator: (_rule, value: string) => validateUserPhone(value, formData.phoneArea),
        message: t('sys.user.phoneFormatRule'),
        trigger: 'blur'
      }
    ],
    password: [
      { required: true, message: t('sys.user.passwordPlaceholder'), trigger: 'blur' },
      { min: 6, max: 100, message: t('sys.user.pwdLengthRule'), trigger: 'blur' }
    ],
    confirmPassword: [
      { required: true, message: t('sys.user.confirmPasswordPlaceholder'), trigger: 'blur' },
      {
        validator: (_rule, value: string) => value === formData.password,
        message: t('sys.user.passwordMismatch'),
        trigger: 'blur'
      }
    ]
  }))

  /**
   * 加载角色列表
   */
  const loadRoleList = async () => {
    if (roleList.value.length > 0) return
    try {
      roleListLoading.value = true
      const roles = await fetchGetRoleAll()
      roleList.value = roles || []
    } catch (error) {
      console.error('获取角色列表失败:', error)
    } finally {
      roleListLoading.value = false
    }
  }

  /**
   * 初始化表单数据
   */
  const initFormData = () => {
    Object.assign(formData, {
      userName: '',
      nickName: '',
      phone: '',
      phoneArea: '+86',
      email: '',
      sex: 3,
      password: '',
      confirmPassword: '',
      address: '',
      remark: '',
      avatar: '',
      userType: '00'
    })
  }

  /**
   * 监听对话框状态变化
   */
  watch(
    () => props.visible,
    async (visible) => {
      if (visible && props.type === 'add') {
        initFormData()
        await loadRoleList()
        nextTick(() => {
          formRef.value?.clearValidate()
        })
      }
    }
  )

  watch(
    () => formData.password,
    () => {
      if (formData.confirmPassword) {
        void formRef.value?.validateField('confirmPassword').catch(() => false)
      }
    }
  )

  /**
   * 提交表单
   */
  const handleSubmit = async () => {
    if (!formRef.value || submitLoading.value) return
    const valid = await formRef.value.validate().catch(() => false)
    if (!valid) return

    try {
      submitLoading.value = true

      // 构建新增请求参数（严格对应 internal_sys_user.AddReq）
      const payload: Api.SystemManage.UserAddReq = {
        userName: formData.userName,
        password: formData.password,
        nickName: formData.nickName,
        phone: formData.phone.trim(),
        phoneArea: formData.phoneArea,
        email: formData.email.trim(),
        sex: formData.sex,
        address: formData.address || '',
        remark: formData.remark || '',
        status: 1,
        userType: formData.userType,
        avatar: formData.avatar || ''
      }

      await fetchAddUser(payload)
      ElMessage.success(t('sys.common.addSuccess'))
      emit('submit')
      dialogVisible.value = false
    } catch (error) {
      if (error !== false) {
        ElMessage.error(error instanceof Error ? error.message : t('sys.common.operateFailed'))
      }
    } finally {
      submitLoading.value = false
    }
  }
</script>

<style scoped src="./user-form.css"></style>
