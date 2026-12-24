/**
 * v-auth 权限指令
 *
 * 基于当前用户的权限标识控制 DOM 的显示与隐藏。
 * 无对应权限时暂时隐藏元素，权限更新后可恢复显示。
 *
 * ## 主要功能
 *
 * - 权限验证 - 根据用户信息中的按钮权限（info.buttons）判断
 * - DOM 控制 - 无权限时隐藏元素并保留节点
 * - 响应式更新 - 用户按钮权限更新后立即重新校验
 *
 * ## 使用示例
 *
 * ```vue
 * <el-button v-auth="'sys:user:add'">新增用户</el-button>
 * <el-button v-auth="'sys:user:edit'">编辑</el-button>
 * ```
 *
 * ## 注意事项
 *
 * - 使用 display 控制显示，不使用 v-if
 * - 权限来源：用户信息中的 buttons 数组（接口 /api/sys_auth/info 返回）
 *
 * @module directives/auth
 * @author Art Design Pro Team
 */

import { useAuth } from '@/hooks/core/useAuth'
import { watchEffect, type App, type Directive } from 'vue'

interface AuthElementState {
  update: (permission: string) => void
  stopWatching: () => void
}

const authElementStates = new WeakMap<HTMLElement, AuthElementState>()

const authDirective: Directive<HTMLElement, string> = {
  mounted(el, binding) {
    const { hasAuth } = useAuth()
    const originalDisplay = el.style.display
    let permission = binding.value
    // 保留节点，权限返回或被撤销时同步显示状态。
    const apply = () => {
      el.style.display = hasAuth(permission) ? originalDisplay : 'none'
    }
    authElementStates.set(el, {
      stopWatching: watchEffect(apply),
      update(value) {
        permission = value
        apply()
      }
    })
  },
  updated(el, binding) {
    authElementStates.get(el)?.update(binding.value)
  },
  unmounted(el) {
    authElementStates.get(el)?.stopWatching()
    authElementStates.delete(el)
  }
}

export function setupAuthDirective(app: App): void {
  app.directive('auth', authDirective)
}
