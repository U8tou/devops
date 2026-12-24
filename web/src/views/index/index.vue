<!-- 布局容器 -->
<template>
  <div class="app-layout">
    <div id="app-header">
      <ArtHeaderBar />
    </div>

    <div class="app-layout-body">
      <aside v-if="!isPublicHome" id="app-sidebar">
        <ArtSidebarMenu />
      </aside>

      <div class="app-workspace">
        <div v-if="!isPublicHome" id="app-worktabs">
          <ArtWorkTab />
        </div>

        <main id="app-main">
          <div id="app-content">
            <PublicHome v-if="isPublicHome" />
            <ArtPageContent v-else />
          </div>
        </main>
      </div>
    </div>

    <div id="app-global">
      <ArtGlobalComponent />
    </div>
  </div>
</template>

<script setup lang="ts">
  import PublicHome from '@views/home/index.vue'
  import { useUserStore } from '@/store/modules/user'
  import { connectSse, disconnectSse } from '@/utils/sse'
  import { watch } from 'vue'

  defineOptions({ name: 'AppLayout' })

  const route = useRoute()
  const userStore = useUserStore()
  const isPublicHome = computed(() => route.path === '/')

  // 登录后注册 SSE，监听 accessToken 变化以建立连接（有 token 为登录用户定向推送）
  watch(
    () => userStore.accessToken,
    (token) => {
      if (token) {
        connectSse(token)
      } else {
        disconnectSse()
      }
    },
    { immediate: true }
  )

  onBeforeUnmount(() => {
    disconnectSse()
  })
</script>

<style lang="scss" scoped>
  @use './style';
</style>
