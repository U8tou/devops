<!-- 左侧菜单 或 双列菜单 -->
<template>
  <div
    class="layout-sidebar"
    v-if="showLeftMenu || isDualMenu"
    :class="{
      'no-border': menuList.length === 0,
      'is-dual-menu': isDualMenu,
      'is-floating': isFloating
    }"
  >
    <!-- 双列菜单（左侧） -->
    <div
      v-if="isDualMenu"
      class="dual-menu-left"
      :style="{ width: dualMenuShowText ? '80px' : '64px', background: getMenuTheme.background }"
    >
      <ArtLogo class="logo" @click="navigateToHome" />

      <ElScrollbar style="height: calc(100% - 135px)">
        <ul>
          <li
            v-for="menu in firstLevelMenus"
            :key="menu.path"
            @click="handleMenuJump(router, menu, true)"
          >
            <ElTooltip
              class="box-item"
              effect="dark"
              :content="$t(menu.meta.title)"
              placement="right"
              :offset="15"
              :hide-after="0"
              :disabled="dualMenuShowText"
            >
              <div
                :class="{
                  'is-active': menu.meta.isFirstLevel
                    ? menu.path === route.path
                    : menu.path === firstLevelMenuPath
                }"
                :style="{
                  height: dualMenuShowText ? '60px' : '46px'
                }"
              >
                <ArtSvgIcon
                  class="menu-icon text-g-700 dark:text-g-800"
                  :icon="menu.meta.icon"
                  :style="{
                    marginBottom: dualMenuShowText ? '5px' : '0'
                  }"
                />
                <SidebarMenuLabel
                  v-if="dualMenuShowText"
                  class="text-md text-g-700"
                  :text="$t(menu.meta.title)"
                />
                <div v-if="menu.meta.showBadge" class="art-badge art-badge-dual" />
              </div>
            </ElTooltip>
          </li>
        </ul>
      </ElScrollbar>

      <ArtIconButton
        class="switch-btn size-10"
        icon="ri:arrow-left-right-fill"
        @click="toggleDualMenuMode"
      />
    </div>

    <!-- 左侧菜单 || 双列菜单（右侧） -->
    <div
      v-show="menuList.length > 0"
      ref="sidebarPanel"
      class="menu-left"
      :class="[
        `menu-left-${getMenuTheme.theme}`,
        `menu-left-${!menuOpen ? 'close' : 'open'}`,
        {
          'menu-left-top-left': isTopLeftMenu,
          'menu-left-with-collapse': showControls
        }
      ]"
      :style="{ background: getMenuTheme.background }"
      @keydown.esc="temporaryOpen = false"
      @focusout="handleFocusOut"
    >
      <ElScrollbar :style="scrollbarStyle" @pointermove="handleMenuHover">
        <!-- Logo、系统名称 -->
        <div
          v-if="!isTopLeftMenu"
          class="header"
          @click="navigateToHome"
          :style="{
            background: getMenuTheme.background
          }"
        >
          <ArtLogo v-if="!isDualMenu" class="logo" />

          <p
            :class="{ 'is-dual-menu-name': isDualMenu }"
            :style="{
              color: getMenuTheme.systemNameColor,
              opacity: !menuOpen ? 0 : 1
            }"
          >
            {{ AppConfig.systemInfo.name }}
          </p>
        </div>

        <!-- 临时模式始终使用内联子菜单，仅复用收起时的图标样式，避免触发二级弹窗。 -->
        <ElMenu
          router
          :class="[
            'el-menu-' + getMenuTheme.theme,
            { 'el-menu--collapse': isFloating && !menuOpen }
          ]"
          :style="isTopLeftMenu ? { height: '100%' } : undefined"
          :collapse="!isFloating && !menuOpen"
          :collapse-transition="!isFloating"
          :default-active="routerPath"
          :text-color="getMenuTheme.textColor"
          :unique-opened="uniqueOpened"
          :background-color="getMenuTheme.background"
          :default-openeds="defaultOpenedMenus"
          :popper-class="`menu-left-popper menu-left-${getMenuTheme.theme}-popper`"
          :show-timeout="50"
          :hide-timeout="50"
        >
          <SidebarSubmenu
            :list="menuList"
            :menu-open="menuOpen"
            :isMobile="isMobileMode"
            :theme="getMenuTheme"
            @close="handleMenuClose"
          />
        </ElMenu>
      </ElScrollbar>

      <div v-if="showControls" class="sidebar-footer" :style="{ color: getMenuTheme.iconColor }">
        <button
          type="button"
          class="sidebar-collapse-btn"
          :title="$t(collapseLabel)"
          :aria-label="$t(collapseLabel)"
          :aria-expanded="menuOpen"
          @click="toggleMenuVisibility"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="m11 7-5 5 5 5m7-10-5 5 5 5" />
          </svg>
        </button>
        <button
          v-if="menuOpen && !isMobileScreen"
          type="button"
          class="sidebar-pin-btn"
          :title="$t(pinLabel)"
          :aria-label="$t(pinLabel)"
          :aria-pressed="menuPinned"
          @click="togglePin"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M7 3h10v3l-2 1v4l3.5 3v1H5.5v-1L9 11V7L7 6Z" />
            <path d="M12 15v6" />
          </svg>
        </button>
      </div>

      <!-- 双列菜单右侧折叠按钮 -->
      <div class="dual-menu-collapse-btn" v-if="isDualMenu" @click="toggleMenuVisibility">
        <ArtSvgIcon
          class="text-g-500/70"
          :icon="menuOpen ? 'ri:arrow-left-wide-fill' : 'ri:arrow-right-wide-fill'"
        />
      </div>

      <div
        class="menu-model"
        @click="toggleMenuVisibility"
        :style="{
          opacity: !menuOpen ? 0 : 1,
          transform: showMobileModal ? 'scale(1)' : 'scale(0)'
        }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
  import AppConfig from '@/config'
  import { useSettingStore } from '@/store/modules/setting'
  import { MenuTypeEnum, MenuWidth } from '@/enums/appEnum'
  import { useMenuStore } from '@/store/modules/menu'
  import { isIframe } from '@/utils/navigation'
  import { handleMenuJump } from '@/utils/navigation'
  import SidebarSubmenu from './widget/SidebarSubmenu.vue'
  import SidebarMenuLabel from './widget/SidebarMenuLabel.vue'
  import { useCommon } from '@/hooks/core/useCommon'
  import { onClickOutside, useEventListener, useWindowSize, useTimeoutFn } from '@vueuse/core'
  import { useHeaderBar } from '@/hooks/core/useHeaderBar'

  defineOptions({ name: 'ArtSidebarMenu' })

  const MOBILE_BREAKPOINT = 800
  const ANIMATION_DELAY = 350
  const MENU_CLOSE_WIDTH = MenuWidth.CLOSE

  const route = useRoute()
  const router = useRouter()
  const settingStore = useSettingStore()
  const { shouldShowMenuButton } = useHeaderBar()

  const {
    getMenuOpenWidth,
    menuType,
    uniqueOpened,
    dualMenuShowText,
    menuOpen: storedMenuOpen,
    menuPinned,
    getMenuTheme
  } = storeToRefs(settingStore)

  // 组件内部状态
  const defaultOpenedMenus = ref<string[]>([])
  const isMobileMode = ref(false)
  const showMobileModal = ref(false)

  // 使用 VueUse 的窗口尺寸监听
  const { width } = useWindowSize()

  // 菜单宽度相关
  const menuopenwidth = computed(() => getMenuOpenWidth.value)
  const menuclosewidth = computed(() => MENU_CLOSE_WIDTH)

  // 菜单类型判断
  const isTopLeftMenu = computed(() => menuType.value === MenuTypeEnum.TOP_LEFT)
  const showLeftMenu = computed(
    () => menuType.value === MenuTypeEnum.LEFT || menuType.value === MenuTypeEnum.TOP_LEFT
  )
  const isDualMenu = computed(() => menuType.value === MenuTypeEnum.DUAL_MENU)

  // 移动端屏幕判断（使用 computed 避免重复计算）
  const isMobileScreen = computed(() => width.value <= MOBILE_BREAKPOINT)
  const showControls = computed(() => showLeftMenu.value && shouldShowMenuButton.value)
  const isFloating = computed(
    () => showControls.value && !isMobileScreen.value && !menuPinned.value
  )
  const sidebarPanel = useTemplateRef('sidebarPanel')
  // 临时展开只改变面板的显示宽度，避免写入持久化设置或挤动内容区。
  const temporaryOpen = ref(false)
  const menuOpen = computed(() => (isFloating.value ? temporaryOpen.value : storedMenuOpen.value))
  const collapseLabel = computed(() =>
    menuOpen.value
      ? 'setting.basics.list.collapseSidebarAction'
      : 'setting.basics.list.expandSidebarAction'
  )
  const pinLabel = computed(() =>
    menuPinned.value
      ? 'setting.basics.list.unpinSidebarAction'
      : 'setting.basics.list.pinSidebarAction'
  )

  const togglePin = () => {
    const pinned = !menuPinned.value
    temporaryOpen.value = !pinned
    settingStore.menuPinned = pinned
    settingStore.setMenuOpen(pinned)
  }

  const handleMenuHover = (event: PointerEvent) => {
    if (isFloating.value && event.pointerType === 'mouse') temporaryOpen.value = true
  }

  // 路由加载遮罩会触发面板的 pointerleave，即使鼠标还在菜单上。
  // 只在临时展开期间检查实际移动，移出页面时也收起。
  const trackingTarget = computed(() => (temporaryOpen.value ? document : null))
  useEventListener(
    trackingTarget,
    'pointermove',
    (event: PointerEvent) => {
      const panel = sidebarPanel.value
      if (event.pointerType !== 'mouse' || !panel || event.composedPath().includes(panel)) return
      const { left, top, right, bottom } = panel.getBoundingClientRect()
      const { clientX, clientY } = event
      if (clientX < left || clientX >= right || clientY < top || clientY >= bottom) {
        temporaryOpen.value = false
      }
    },
    { capture: true, passive: true }
  )
  useEventListener(trackingTarget, 'mouseleave', () => {
    temporaryOpen.value = false
  })

  const handleFocusOut = (event: FocusEvent) => {
    if (event.relatedTarget instanceof Node && !sidebarPanel.value?.contains(event.relatedTarget)) {
      temporaryOpen.value = false
    }
  }

  onClickOutside(sidebarPanel, () => {
    temporaryOpen.value = false
  })
  watch(isFloating, (floating) => {
    if (!floating) temporaryOpen.value = false
  })

  // 路由相关
  const routerPath = computed(() => String(route.meta.activePath || route.path))
  const firstLevelMenuPath = computed(() => `/${routerPath.value.split('/')[1]}`)

  // 菜单数据
  const firstLevelMenus = computed(() => {
    return useMenuStore().menuList.filter((menu) => !menu.meta.isHide)
  })

  const menuList = computed(() => {
    const menuStore = useMenuStore()
    const allMenus = menuStore.menuList

    // 混合布局的顶部只放首页和工作台，原有业务菜单完整显示在左侧菜单中。
    if (isTopLeftMenu.value || !isDualMenu.value) {
      return allMenus
    }

    // 处理 iframe 路径
    if (isIframe(route.path)) {
      return findIframeMenuList(route.path, allMenus)
    }

    // 处理一级菜单
    if (route.meta.isFirstLevel) {
      return []
    }

    // 返回当前顶级路径对应的子菜单
    const currentMenu =
      allMenus.find((menu) => menu.path === firstLevelMenuPath.value) ||
      (route.path === '/' ? allMenus.find((menu) => !menu.meta.isHide) : undefined)
    return currentMenu?.children ?? []
  })

  // 双列菜单收起时的滚动条样式
  const scrollbarStyle = computed(() => {
    const isCollapsed = isDualMenu.value && !menuOpen.value
    return {
      transform: isCollapsed ? 'translateY(-50px)' : 'translateY(0)',
      height: isCollapsed ? 'calc(100% + 50px)' : '100%',
      transition: 'transform 0.3s ease'
    }
  })

  /**
   * 延迟隐藏移动端模态框（使用 VueUse 的 useTimeoutFn）
   */
  const { start: delayHideMobileModal } = useTimeoutFn(
    () => {
      showMobileModal.value = false
    },
    ANIMATION_DELAY,
    { immediate: false }
  )

  /**
   * 查找 iframe 对应的二级菜单列表
   */
  const findIframeMenuList = (currentPath: string, menuList: any[]) => {
    // 递归查找包含当前路径的菜单项
    const hasPath = (items: any[]): boolean => {
      for (const item of items) {
        if (item.path === currentPath) {
          return true
        }
        if (item.children && hasPath(item.children)) {
          return true
        }
      }
      return false
    }

    // 遍历一级菜单查找匹配的子菜单
    for (const menu of menuList) {
      if (menu.children && hasPath(menu.children)) {
        return menu.children
      }
    }
    return []
  }

  const { homePath } = useCommon()

  /**
   * 导航到首页
   */
  const navigateToHome = (): void => {
    router.push(isTopLeftMenu.value ? '/' : homePath.value)
  }

  /**
   * 切换菜单显示/隐藏
   */
  const toggleMenuVisibility = (): void => {
    if (isFloating.value) {
      temporaryOpen.value = !temporaryOpen.value
    } else {
      settingStore.setMenuOpen(!menuOpen.value)
    }
  }

  /**
   * 处理菜单关闭（来自子组件）
   */
  const handleMenuClose = (): void => {
    if (isMobileScreen.value) {
      settingStore.setMenuOpen(false)
      delayHideMobileModal()
    }
  }

  /**
   * 切换双列菜单模式
   */
  const toggleDualMenuMode = (): void => {
    settingStore.setDualMenuShowText(!dualMenuShowText.value)
  }

  /**
   * 监听窗口尺寸变化，自动处理移动端菜单
   */
  watch(width, (newWidth) => {
    if (newWidth <= MOBILE_BREAKPOINT) {
      settingStore.setMenuOpen(false)
      if (!menuOpen.value) {
        showMobileModal.value = false
      }
    } else {
      showMobileModal.value = false
    }
  })

  /**
   * 监听菜单开关状态变化
   */
  watch(menuOpen, (isMenuOpen: boolean) => {
    if (!isMobileScreen.value) {
      // 大屏幕设备上，模态框始终隐藏
      showMobileModal.value = false
    } else {
      // 小屏幕设备上，根据菜单状态控制模态框
      if (isMenuOpen) {
        // 菜单打开时立即显示模态框
        showMobileModal.value = true
      } else {
        // 菜单关闭时延迟隐藏模态框，确保动画完成
        delayHideMobileModal()
      }
    }
  })
</script>

<style lang="scss" scoped>
  @use './style';
</style>

<style lang="scss">
  @use './theme';

  .layout-sidebar {
    --sidebar-open-width: v-bind(menuopenwidth);
    --sidebar-closed-width: v-bind(menuclosewidth);

    // 展开的宽度
    .el-menu:not(.el-menu--collapse) {
      width: var(--sidebar-open-width);
    }

    // 折叠后宽度
    .el-menu--collapse {
      width: var(--sidebar-closed-width);
    }
  }
</style>
