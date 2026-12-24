<!-- 水平菜单 -->
<template>
  <div
    class="horizontal-menu flex-1 overflow-hidden"
    :class="['horizontal-menu-' + menuThemeType, { 'is-dark': isDark }]"
  >
    <ElMenu
      router
      :ellipsis="true"
      mode="horizontal"
      :default-active="routerPath"
      :text-color="'var(--horizontal-menu-text-color)'"
      active-text-color="var(--theme-color)"
      :popper-offset="-6"
      background-color="transparent"
      :show-timeout="50"
      :hide-timeout="50"
      :popper-class="'horizontal-menu-popper horizontal-menu-' + menuThemeType + '-popper'"
      class="w-full border-none"
    >
      <HorizontalSubmenu
        v-for="item in filteredMenuItems"
        :key="item.path"
        :item="item"
        :isMobile="false"
        :level="0"
      />
    </ElMenu>
  </div>
</template>

<script setup lang="ts">
  import type { AppRouteRecord } from '@/types/router'
  import HorizontalSubmenu from './widget/HorizontalSubmenu.vue'
  import { useSettingStore } from '@/store/modules/setting'

  defineOptions({ name: 'ArtHorizontalMenu' })

  const settingStore = useSettingStore()
  const { menuThemeType, isDark } = storeToRefs(settingStore)

  interface Props {
    /** 菜单列表数据 */
    list: AppRouteRecord[]
  }

  const route = useRoute()

  const props = withDefaults(defineProps<Props>(), {
    list: () => []
  })

  /**
   * 过滤后的菜单项列表
   * 只显示未隐藏的菜单项
   */
  const filteredMenuItems = computed(() => {
    return filterMenuItems(props.list)
  })

  /**
   * 当前激活的路由路径
   * 用于菜单高亮显示
   */
  const routerPath = computed(() => String(route.meta.activePath || route.path))

  /**
   * 递归过滤菜单项，移除隐藏的菜单
   * 如果一个父菜单的所有子菜单都被隐藏，则父菜单也会被隐藏
   * @param items 菜单项数组
   * @returns 过滤后的菜单项数组
   */
  const filterMenuItems = (items: AppRouteRecord[]): AppRouteRecord[] => {
    return items
      .filter((item) => {
        // 如果当前项被隐藏，直接过滤掉
        if (item.meta.isHide) {
          return false
        }

        // 如果有子菜单，递归过滤子菜单
        if (item.children && item.children.length > 0) {
          const filteredChildren = filterMenuItems(item.children)
          // 如果所有子菜单都被过滤掉了，则隐藏父菜单
          return filteredChildren.length > 0
        }

        // 叶子节点且未被隐藏，保留
        return true
      })
      .map((item) => ({
        ...item,
        children: item.children ? filterMenuItems(item.children) : undefined
      }))
  }
</script>

<style scoped>
  .horizontal-menu {
    --horizontal-menu-text-color: var(--art-gray-700);
    --horizontal-menu-hover-color: var(--art-hover-color);

    :deep(.el-menu-item),
    :deep(.el-sub-menu__title) {
      color: var(--horizontal-menu-text-color) !important;
      border-radius: 6px;
      transition:
        color 0.2s ease,
        background-color 0.2s ease;

      &:hover,
      &:focus-visible {
        color: var(--theme-color) !important;
        background-color: var(--horizontal-menu-hover-color) !important;
      }
    }

    :deep(.el-menu-item.is-active),
    :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
      color: var(--theme-color) !important;
    }

    &.horizontal-menu-design {
      :deep(.el-menu-item.is-active),
      :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
        background-color: var(--el-color-primary-light-9) !important;
        border-bottom-color: transparent !important;
      }

      &.is-dark {
        :deep(.el-menu-item.is-active),
        :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
          background-color: var(--art-el-active-color) !important;
        }
      }
    }

    &.horizontal-menu-light {
      :deep(.el-menu-item.is-active),
      :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
        background-color: transparent !important;
        border-bottom: 2px solid var(--theme-color) !important;
      }
    }

    &.horizontal-menu-dark {
      :deep(.el-menu-item.is-active),
      :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
        color: #fff !important;
        background-color: #3b3b3b !important;
        border-bottom-color: transparent !important;
      }

      &.is-dark {
        :deep(.el-menu-item.is-active),
        :deep(.el-sub-menu.is-active > .el-sub-menu__title) {
          color: var(--theme-color) !important;
          background-color: #27282d !important;
        }
      }
    }
  }

  /* Remove el-menu bottom border */
  :deep(.el-menu) {
    border-bottom: none !important;
  }

  /* Remove default styles for first-level menu items */
  :deep(.el-menu-item[tabindex='0']) {
    background-color: transparent !important;
    border: none !important;
  }

  /* Remove bottom border from submenu titles */
  :deep(.el-menu--horizontal .el-sub-menu__title) {
    padding: 0 30px 0 10px !important;
    border: 0 !important;
  }
</style>
