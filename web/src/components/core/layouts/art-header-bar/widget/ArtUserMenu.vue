<!-- 用户菜单 -->
<template>
  <ElButton
    v-if="!userStore.isLogin"
    type="primary"
    size="large"
    round
    class="header-login mr-5 max-sm:mr-4"
    @click="goLogin"
  >
    <ArtSvgIcon icon="ri:login-box-line" class="mr-1.5 text-lg max-sm:hidden" />
    {{ $t('login.btnText') }}
  </ElButton>

  <ElPopover
    v-else
    ref="userMenuPopover"
    placement="bottom-end"
    :width="240"
    :offset="10"
    :trigger="canHover ? 'hover' : 'click'"
    :show-arrow="false"
    popper-class="user-menu-popover"
    popper-style="padding: 0 14px;"
  >
    <template #reference>
      <img
        class="size-8.5 mr-5 c-p rounded-full max-sm:w-6.5 max-sm:h-6.5 max-sm:mr-[16px]"
        :src="avatarUrl"
        alt="avatar"
      />
    </template>
    <template #default>
      <div class="user-menu">
        <div class="flex-c gap-3 px-1 py-4">
          <img class="size-10 shrink-0 rounded-full object-cover" :src="avatarUrl" alt="" />
          <div class="min-w-0 flex-1">
            <span class="block text-sm font-semibold text-g-900 truncate">{{
              userInfo.userName
            }}</span>
            <span
              v-if="userInfo.email"
              class="block mt-0.5 text-xs text-g-700 truncate"
              :title="userInfo.email"
              >{{ userInfo.email }}</span
            >
          </div>
        </div>
        <div class="menu-links">
          <button type="button" class="btn-item" @click="goPage('/system/user-center')">
            <ElIcon><User /></ElIcon>
            <span>{{ $t('topBar.user.userCenter') }}</span>
          </button>
          <button v-if="props.showSettings" type="button" class="btn-item" @click="openSettings">
            <ElIcon><Setting /></ElIcon>
            <span>{{ $t('topBar.user.settings') }}</span>
          </button>
          <button type="button" class="btn-item" @click="openChangelog">
            <ElIcon><Clock /></ElIcon>
            <span>{{ $t('topBar.user.changelog') }}</span>
            <small
              v-if="latestVersion"
              class="version ml-auto rounded-md bg-theme/10 px-2 py-0.5 text-xs font-medium"
            >
              {{ latestVersion }}
            </small>
          </button>
        </div>
        <div class="menu-actions">
          <button type="button" class="lock-screen" @click="lockScreen">
            <ElIcon><Lock /></ElIcon>
            <span>{{ $t('topBar.user.lockScreen') }}</span>
          </button>
          <button type="button" class="log-out" @click="loginOut">
            <ElIcon><SwitchButton /></ElIcon>
            <span>{{ $t('topBar.user.logout') }}</span>
          </button>
        </div>
      </div>
    </template>
  </ElPopover>
</template>

<script setup lang="ts">
  import { useI18n } from 'vue-i18n'
  import { useRouter } from 'vue-router'
  import { useMediaQuery } from '@vueuse/core'
  import { Clock, Lock, Setting, SwitchButton, User } from '@element-plus/icons-vue'
  import { ElMessageBox } from 'element-plus'
  import { useUserStore } from '@/store/modules/user'
  import { latestVersion } from '@/config/changelog'
  import { resolveImageUrl } from '@/utils/resolveImageUrl'
  import { mittBus } from '@/utils/sys'
  import defaultAvatar from '@imgs/user/avatar.webp'

  const props = withDefaults(defineProps<{ showSettings?: boolean }>(), {
    showSettings: false
  })
  const emit = defineEmits<{
    'open-settings': []
    'open-changelog': []
  }>()

  defineOptions({ name: 'ArtUserMenu' })

  const router = useRouter()
  const { t } = useI18n()
  const userStore = useUserStore()

  const { getUserInfo: userInfo } = storeToRefs(userStore)
  const canHover = useMediaQuery('(hover: hover)')
  const userMenuPopover = ref()

  const avatarUrl = computed(() => {
    const avatar = userInfo.value.avatar
    if (!avatar) return defaultAvatar
    return resolveImageUrl(avatar) || defaultAvatar
  })

  /**
   * 页面跳转
   * @param {string} path - 目标路径
   */
  const goPage = (path: string): void => {
    closeUserMenu()
    router.push(path)
  }

  /**
   * 公开页面只展示登录入口，登录页会由根布局转换为右侧抽屉。
   */
  const goLogin = (): void => {
    router.push({ name: 'Login' })
  }

  const openChangelog = (): void => {
    closeUserMenu()
    emit('open-changelog')
  }

  /**
   * 打开锁屏功能
   */
  const lockScreen = (): void => {
    closeUserMenu()
    mittBus.emit('openLockScreen')
  }

  /** 关闭用户菜单后打开系统设置面板 */
  const openSettings = (): void => {
    closeUserMenu()
    emit('open-settings')
  }

  /**
   * 用户登出确认
   */
  const loginOut = async (): Promise<void> => {
    closeUserMenu()
    const action = await ElMessageBox.confirm(t('common.logOutTips'), t('common.tips'), {
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
      customClass: 'login-out-dialog'
    }).catch(() => 'cancel')
    if (action === 'confirm') userStore.logOut()
  }

  /**
   * 关闭用户菜单弹出层
   */
  const closeUserMenu = (): void => {
    userMenuPopover.value?.hide()
  }
</script>

<style scoped>
  @reference '@styles/core/tailwind.css';

  .header-login {
    @apply min-w-24 text-[15px] font-semibold max-sm:min-w-17 max-sm:px-3;

    box-shadow: 0 6px 16px color-mix(in srgb, var(--el-color-primary) 22%, transparent);
  }

  .user-menu button {
    @apply flex w-full items-center gap-2.5 px-2.5 text-sm text-g-700 cursor-pointer select-none;

    min-height: 38px;
    border-radius: calc(var(--custom-radius) / 2 + 2px);
    transition:
      color 0.18s,
      background-color 0.18s;

    .el-icon {
      @apply text-base;
    }

    &:focus-visible {
      outline: 2px solid var(--theme-color);
      outline-offset: 1px;
    }
  }

  .menu-links {
    @apply grid gap-0.5 border-y border-g-300/80 py-2;

    .btn-item:hover {
      @apply bg-g-200 text-g-900;
    }
  }

  .menu-links .version,
  .menu-actions .lock-screen {
    color: color-mix(in srgb, var(--theme-color) 42%, var(--art-gray-900));
  }

  .menu-actions {
    @apply grid gap-1 pt-3 pb-2;

    button {
      @apply justify-center gap-2;
    }

    .lock-screen {
      @apply bg-theme/10 font-medium hover:bg-theme/20;
    }

    .log-out {
      color: color-mix(in srgb, var(--el-color-danger) 60%, var(--art-gray-900));
      background-color: color-mix(in srgb, var(--el-color-danger) 8%, transparent);

      &:hover,
      &:focus-visible {
        background-color: color-mix(in srgb, var(--el-color-danger) 14%, transparent);
      }
    }
  }
</style>
