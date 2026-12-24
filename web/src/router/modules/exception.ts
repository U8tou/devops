import { AppRouteRecord } from '@/types/router'

export const exceptionRoutes: AppRouteRecord = {
  path: '/exception',
  name: 'Exception',
  component: '/index/index',
  meta: {
    title: 'menus.exception.title',
    icon: 'ri:error-warning-line',
    isHide: true,
    isHideTab: true
  },
  children: [
    {
      path: '403',
      name: 'LayoutException403',
      component: '/exception/403',
      meta: {
        title: 'menus.exception.forbidden',
        keepAlive: true,
        isHide: true,
        isHideTab: true,
        isFullPage: true
      }
    },
    {
      path: '404',
      name: 'LayoutException404',
      component: '/exception/404',
      meta: {
        title: 'menus.exception.notFound',
        keepAlive: true,
        isHide: true,
        isHideTab: true,
        isFullPage: true
      }
    },
    {
      path: '500',
      name: 'LayoutException500',
      component: '/exception/500',
      meta: {
        title: 'menus.exception.serverError',
        keepAlive: true,
        isHide: true,
        isHideTab: true,
        isFullPage: true
      }
    }
  ]
}
