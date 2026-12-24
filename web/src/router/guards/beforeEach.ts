/**
 * 路由全局前置守卫模块
 *
 * 提供完整的路由导航守卫功能
 *
 * ## 主要功能
 *
 * - 登录状态验证和重定向
 * - 动态路由注册和权限控制
 * - 菜单数据获取和处理（前端/后端模式）
 * - 用户信息获取和缓存
 * - 进度条和加载动画控制
 * - 静态路由识别和处理
 * - 错误处理和异常跳转
 *
 * ## 使用场景
 *
 * - 路由跳转前的权限验证
 * - 动态菜单加载和路由注册
 * - 用户登录状态管理
 * - 页面访问控制
 * - 路由级别的加载状态管理
 *
 * ## 工作流程
 *
 * 1. 检查登录状态，未登录访问受保护页面时返回首页打开登录抽屉
 * 2. 刷新或登录后的首次导航中获取用户信息和菜单数据
 * 3. 根据权限动态注册路由
 * 4. 保持公开首页可直接访问
 * 5. 未匹配路由跳转到 404 页面
 *
 * @module router/guards/beforeEach
 * @author Art Design Pro Team
 */
import type { Router, RouteLocationNormalized, NavigationGuardNext } from 'vue-router'
import { nextTick } from 'vue'
import NProgress from 'nprogress'
import { useSettingStore } from '@/store/modules/setting'
import { useUserStore } from '@/store/modules/user'
import { useMenuStore } from '@/store/modules/menu'
import { RoutesAlias } from '../routesAlias'
import { staticRoutes } from '../routes/staticRoutes'
import { asyncRoutes } from '../routes/asyncRoutes'
import type { AppRouteRecord } from '@/types/router'
import { loadingService } from '@/utils/ui'
import { useCommon } from '@/hooks/core/useCommon'
import { useWorktabStore } from '@/store/modules/worktab'
import { fetchGetUserInfo } from '@/api/auth'
import { ApiStatus } from '@/utils/http/status'
import { isHttpError } from '@/utils/http/error'
import { RouteRegistry, MenuProcessor, IframeRouteManager, RoutePermissionValidator } from '../core'

// 路由注册器实例
let routeRegistry: RouteRegistry | null = null
let activeRouter: Router | null = null

// 菜单处理器实例
const menuProcessor = new MenuProcessor()

// 跟踪是否需要关闭 loading
let pendingLoading = false

// 路由初始化失败标记，防止死循环
// 返回公开首页或重新登录后允许再次初始化
let routeInitFailed = false

// 首次路由初始化共享同一个 Promise，避免并发导航取消彼此
let routeInitPromise: Promise<AppRouteRecord[] | null> | null = null
let routeInitGeneration = 0
let navigationSequence = 0

// 静态路由名称集合，排除兜底 404，避免未注册的动态路由被误判为公开路由
const staticRouteNames = new Set<string>()
const collectStaticRouteNames = (routes: any[]): void => {
  routes.forEach((route) => {
    if (route.name && route.name !== 'Exception404' && !String(route.path).includes('pathMatch')) {
      staticRouteNames.add(String(route.name))
    }
    if (route.children?.length) {
      collectStaticRouteNames(route.children)
    }
  })
}
collectStaticRouteNames(staticRoutes)

/**
 * 获取 pendingLoading 状态
 */
export function getPendingLoading(): boolean {
  return pendingLoading
}

/**
 * 重置 pendingLoading 状态
 */
export function resetPendingLoading(): void {
  pendingLoading = false
}

/**
 * 获取路由初始化失败状态
 */
export function getRouteInitFailed(): boolean {
  return routeInitFailed
}

/**
 * 重置路由初始化状态（用于重新登录场景）
 */
export function resetRouteInitState(): void {
  routeInitGeneration += 1
  navigationSequence += 1
  routeInitFailed = false
  routeInitPromise = null
  closeLoading(routeInitGeneration)
}

/**
 * 设置路由全局前置守卫
 */
export function setupBeforeEachGuard(router: Router): void {
  // 初始化路由注册器
  activeRouter = router
  routeRegistry = new RouteRegistry(router)

  router.beforeEach(
    async (
      to: RouteLocationNormalized,
      from: RouteLocationNormalized,
      next: NavigationGuardNext
    ) => {
      const currentNavigation = ++navigationSequence
      try {
        await handleRouteGuard(to, from, next, router, currentNavigation)
      } catch (error) {
        if (currentNavigation !== navigationSequence) {
          next(false)
          return
        }
        console.error('[RouteGuard] 路由守卫处理失败:', error)
        closeLoading()
        next({ name: 'Exception500' })
      }
    }
  )
}

/** 登录成功后加载用户信息、菜单并注册动态路由，供登录流程在跳转前调用。 */
export async function initializeRoutesAfterLogin(): Promise<void> {
  if (!activeRouter) {
    throw new Error('路由尚未初始化')
  }

  // 登录后始终重新获取用户信息和权限菜单，替换当前会话中已有的动态路由。
  routeInitGeneration += 1
  navigationSequence += 1
  routeInitPromise = null
  routeInitFailed = false
  routeRegistry?.unregister()
  IframeRouteManager.getInstance().clear()

  const menuStore = useMenuStore()
  menuStore.clearRemoveRouteFns()
  menuStore.setMenuList([])

  const menuList = await initializeDynamicRoutes(activeRouter)
  if (!menuList) {
    throw new Error('登录状态已失效，请重新登录')
  }
}

/**
 * 关闭 loading 效果
 */
function closeLoading(generation = routeInitGeneration): void {
  if (pendingLoading) {
    nextTick(() => {
      if (generation !== routeInitGeneration || !pendingLoading) return
      loadingService.hideLoading()
      pendingLoading = false
    })
  }
}

/**
 * 处理路由守卫逻辑
 */
async function handleRouteGuard(
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
  next: NavigationGuardNext,
  router: Router,
  currentNavigation: number
): Promise<void> {
  const settingStore = useSettingStore()
  const userStore = useUserStore()

  // 启动进度条
  if (settingStore.showNprogress) {
    NProgress.start()
  }

  // 1. 检查登录状态
  if (!handleLoginStatus(to, userStore, next, router)) {
    return
  }

  // 首页公开可访问。未登录时只加载用于展示的静态菜单数据。
  if (to.path === '/') {
    ensurePublicMenu(userStore)
    if (routeInitFailed) {
      // 返回首页不重试失败的请求，下次进入工作台再加载菜单。
      routeInitFailed = false
      next()
      return
    }
  }

  // 2. 检查路由初始化是否已失败（防止死循环）
  if (routeInitFailed) {
    // 已经失败过，直接放行到错误页面，不再重试
    if (isStaticRoute(to.path, router)) {
      next()
    } else {
      // 未匹配到路由，跳转到 500 页面
      next({ name: 'Exception500', replace: true })
    }
    return
  }

  // 登录用户在本次页面会话中只初始化一次，包含刷新后落在首页的情况。
  if (!routeRegistry?.isRegistered() && userStore.isLogin) {
    await handleDynamicRoutes(to, next, router, currentNavigation)
    return
  }

  // 4. 处理已匹配的路由
  if (to.matched.length > 0) {
    next()
    return
  }

  // 5. 未匹配到路由，跳转到 404
  next({ name: 'Exception404' })
}

/**
 * 处理登录状态
 * @returns true 表示可以继续，false 表示已处理跳转
 */
function handleLoginStatus(
  to: RouteLocationNormalized,
  userStore: ReturnType<typeof useUserStore>,
  next: NavigationGuardNext,
  router: Router
): boolean {
  // 已登录或访问登录页或静态路由，直接放行
  if (userStore.isLogin || to.path === RoutesAlias.Login || isStaticRoute(to.path, router)) {
    return true
  }

  // 未登录且访问需要权限的页面，跳转回首页并由登录别名打开抽屉
  next({
    name: 'Login',
    query: { redirect: to.fullPath }
  })
  return false
}

/**
 * 检查路由是否为静态路由
 */
function isStaticRoute(path: string, router: Router): boolean {
  const resolvedRoute = router.resolve(path)
  const terminalRoute = resolvedRoute.matched[resolvedRoute.matched.length - 1]
  return Boolean(terminalRoute?.name && staticRouteNames.has(String(terminalRoute.name)))
}

/**
 * 处理动态路由注册
 */
async function handleDynamicRoutes(
  to: RouteLocationNormalized,
  next: NavigationGuardNext,
  router: Router,
  currentNavigation: number
): Promise<void> {
  try {
    const menuList = await initializeDynamicRoutes(router)

    // 只让最近一次点击的目标继续导航，较早的并发导航直接取消。
    if (currentNavigation !== navigationSequence || !menuList) {
      next(false)
      return
    }

    // 首页和静态页无需动态菜单权限验证。
    if (isStaticRoute(to.path, router)) {
      next()
      return
    }

    const { homePath } = useCommon()
    const { path: validatedPath, hasPermission } = RoutePermissionValidator.validatePath(
      to.path,
      menuList,
      homePath.value || '/'
    )

    if (!hasPermission) {
      console.warn(`[RouteGuard] 用户无权限访问路径: ${to.path}，已跳转到首页`)
      next({
        path: validatedPath,
        replace: true
      })
    } else {
      // 新路由已经注册，需要重新解析原目标路径再进行导航。
      next({
        path: to.path,
        query: to.query,
        hash: to.hash,
        replace: true
      })
    }
  } catch (error) {
    if (currentNavigation !== navigationSequence) {
      next(false)
      return
    }

    console.error('[RouteGuard] 动态路由注册失败:', error)

    // 401 错误：axios 拦截器已处理退出登录，取消当前导航
    if (isUnauthorizedError(error)) {
      routeInitPromise = null
      if (to.path === '/') {
        next()
        return
      }
      next(false)
      return
    }

    // 首页公开可访问，路由初始化失败时仍允许首页展示。
    if (to.path === '/') {
      routeInitFailed = false
      routeInitPromise = null
      next()
      return
    }

    // 标记初始化失败，防止死循环
    routeInitFailed = true

    // 输出详细错误信息，便于排查
    if (isHttpError(error)) {
      console.error(`[RouteGuard] 错误码: ${error.code}, 消息: ${error.message}`)
    }

    // 跳转到 500 页面，使用 replace 避免产生历史记录
    next({ name: 'Exception500', replace: true })
  }
}

/**
 * 在当前页面生命周期内只初始化一次动态路由，并让并发导航共享同一任务。
 */
function initializeDynamicRoutes(router: Router): Promise<AppRouteRecord[] | null> {
  if (routeRegistry?.isRegistered()) {
    return Promise.resolve(useMenuStore().menuList)
  }

  if (routeInitPromise) {
    return routeInitPromise
  }

  const generation = ++routeInitGeneration
  pendingLoading = true
  loadingService.showLoading()

  const initialization = (async (): Promise<AppRouteRecord[] | null> => {
    if (!(await fetchUserInfo(generation))) {
      return null
    }

    const menuList = await menuProcessor.getMenuList()
    if (generation !== routeInitGeneration || !useUserStore().isLogin) {
      return null
    }

    if (!menuProcessor.validateMenuList(menuList)) {
      throw new Error('获取菜单列表失败，请重新登录')
    }

    registerMenus(router, menuList)

    return menuList
  })()

  routeInitPromise = initialization
  const clearInitialization = (): void => {
    if (routeInitPromise === initialization) {
      routeInitPromise = null
    }
    closeLoading(generation)
  }
  void initialization.then(clearInitialization, clearInitialization)

  return initialization
}

function registerMenus(router: Router, menuList: AppRouteRecord[]): void {
  routeRegistry?.register(menuList)
  const menuStore = useMenuStore()
  menuStore.setMenuList(menuList)
  menuStore.addRemoveRouteFns(routeRegistry?.getRemoveRouteFns() || [])
  IframeRouteManager.getInstance().save()
  useWorktabStore().validateWorktabs(router)
}

/** 续签时只在菜单授权变化后重建路由，页面首次初始化由原来的守卫完成。 */
export async function refreshPermissionRoutes(): Promise<void> {
  if (!activeRouter || !routeRegistry?.isRegistered()) return
  const generation = routeInitGeneration
  const menuList = await menuProcessor.getMenuList()
  if (generation !== routeInitGeneration || !useUserStore().isLogin) return

  routeRegistry.unregister()
  useMenuStore().clearRemoveRouteFns()
  registerMenus(activeRouter, menuList)

  const currentName = activeRouter.currentRoute.value.name
  if (currentName && !activeRouter.hasRoute(currentName)) {
    await activeRouter.replace('/')
  }
}

/**
 * 获取用户信息
 */
async function fetchUserInfo(generation: number): Promise<boolean> {
  const userStore = useUserStore()
  const data = await fetchGetUserInfo()

  // 注销或新一轮初始化后，丢弃较早请求的结果。
  if (generation !== routeInitGeneration || !userStore.isLogin) {
    return false
  }

  userStore.setUserInfo(data)
  // 检查并清理工作台标签页（如果是不同用户登录）
  userStore.checkAndClearWorktabs()
  return true
}

/**
 * 重置路由相关状态
 */
export function resetRouterState(delay: number): void {
  resetRouteInitState()

  // 立即移除旧用户路由，避免登出后快速登录时沿用旧权限菜单。
  routeRegistry?.unregister()
  IframeRouteManager.getInstance().clear()

  const menuStore = useMenuStore()
  menuStore.clearRemoveRouteFns()
  const resetGeneration = routeInitGeneration

  setTimeout(() => {
    // 新一轮登录初始化已开始时，不清空新用户的菜单。
    if (resetGeneration !== routeInitGeneration) return

    menuStore.setMenuList([])

    // 登出后首页继续展示原有菜单，菜单项本身仍会在点击时经过登录校验。
    if (!useUserStore().isLogin) {
      menuStore.setMenuList(asyncRoutes)
      menuStore.setHomePath('/')
    }
  }, delay)
}

/**
 * 为未登录首页加载菜单展示数据，不注册这些受保护的动态路由。
 */
function ensurePublicMenu(userStore: ReturnType<typeof useUserStore>): void {
  const menuStore = useMenuStore()

  if (!userStore.isLogin && menuStore.menuList.length === 0) {
    menuStore.setMenuList(asyncRoutes)
  }

  if (!userStore.isLogin) {
    menuStore.setHomePath('/')
  }
}

/**
 * 判断是否为未授权错误（401）
 */
function isUnauthorizedError(error: unknown): boolean {
  return isHttpError(error) && error.code === ApiStatus.unauthorized
}
