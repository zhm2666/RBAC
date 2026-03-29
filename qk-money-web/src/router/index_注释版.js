/**
 * ===========================================
 * 路由配置文件 - src/router/index.js
 * ===========================================
 *
 * 本文件负责定义Vue应用的路由规则
 *
 * 重要概念说明：
 * - Router: Vue Router 是 Vue.js 官方的路由管理器
 * - Route: 路由，即一个路径到组件的映射关系
 * - Layout: 布局组件，用于包裹需要统一布局的页面（如带有侧边栏、导航栏的页面）
 * - 静态路由: 写死在代码中的路由，如登录页、404页面
 * - 动态路由: 根据用户权限从后端获取的路由，由 store/modules/permission.js 生成
 *
 * 路由配置参数说明：
 * - path: URL路径，如 '/user'、'/login'
 * - component: 对应路径加载的组件
 * - name: 路由名称，用于编程式导航和路由记录识别
 * - redirect: 路由重定向，当访问该路径时自动跳转到指定路径
 * - hidden: 是否在侧边栏菜单中隐藏该路由
 * - meta: 路由元信息，可存储标题、图标、权限标识等附加数据
 * - children: 子路由，嵌套路由
 * - affix: 是否固定在标签页（TagsView）中
 *
 * ===========================================
 */

import Vue from 'vue'
// 导入Vue Router，使用它来管理应用的路由
import Router from 'vue-router'

// 导入布局组件，所有需要显示侧边栏和导航栏的页面都使用这个布局
import Layout from '@/layout'

// 在Vue中注册Vue Router插件
Vue.use(Router)

/**
 * 静态路由配置 - 这些路由不需要权限验证，所有人都可以访问
 *
 * 包含以下页面：
 * - /redirect: 重定向页面（用于处理路由重定向）
 * - /login: 登录页面
 * - /403: 无权限页面
 * - /404: 404错误页面
 * - /: 首页/仪表盘
 * - /profile: 个人资料页面
 * - /changePassword: 修改密码页面
 */
export const constantRoutes = [
  {
    // 重定向路由，用于处理各种重定向场景
    path: '/redirect',
    // 使用Layout布局组件
    component: Layout,
    // hidden: true 表示不在侧边栏菜单中显示
    hidden: true,
    // 子路由
    children: [
      {
        // 动态路径参数，:path(.*) 匹配任意路径
        // 例如：/redirect/user/info 会被捕获到 path 参数中
        path: '/redirect/:path(.*)',
        // 懒加载重定向组件，按需加载减小首屏体积
        component: () => import('@/views/redirect/index')
      }
    ]
  },

  // 登录页面
  {
    path: '/login',
    component: () => import('@/views/user/login/index'),
    // 不在菜单中显示
    hidden: true
  },

  // 403无权限页面
  {
    path: '/403',
    component: () => import('@/views/error-page/403'),
    hidden: true
  },

  // 404页面
  {
    path: '/404',
    component: () => import('@/views/error-page/404'),
    hidden: true
  },

  // 根路径，访问首页
  {
    path: '/',
    component: Layout,
    // redirect: '/dashboard' 表示访问 / 时自动跳转到 /dashboard
    redirect: '/dashboard',
    children: [{
      // 首页路径
      path: 'dashboard',
      // 路由名称
      name: 'Dashboard',
      // 懒加载首页组件
      component: () => import('@/views/dashboard/index'),
      // meta: 路由元信息
      // title: 菜单显示的标题
      // icon: 菜单显示的图标
      // affix: true 表示固定在标签页中，不会被关闭
      meta: { title: '首页', icon: 'dashboard', affix: true }
    }]
  },

  // 个人资料页面
  {
    path: '/profile',
    component: Layout,
    redirect: '/profile/index',
    children: [
      {
        path: 'index',
        name: 'Profile',
        component: () => import('@/views/user/profile/index'),
        meta: { title: '个人资料', icon: 'dashboard' },
        // hidden: true 不在侧边栏菜单中显示，但可以通过链接访问
        hidden: true
      }
    ]
  },

  // 修改密码页面
  {
    path: '/changePassword',
    component: Layout,
    redirect: '/changePassword/index',
    children: [
      {
        path: 'index',
        name: 'ChangePassword',
        component: () => import('@/views/user/changePassword/index'),
        meta: { title: '修改密码', icon: 'dashboard' },
        hidden: true
      }
    ]
  }
]

/**
 * 创建Router实例的工厂函数
 * 每次调用都会创建一个新的Router实例
 *
 * mode: 路由模式
 *   - 'hash': 使用URL hash值来路由，兼容性好，但URL带有#号，如 localhost:8080/#/user
 *   - 'history': 使用HTML5 History API，URL更美观，如 localhost:8080/user，需要服务端配置
 *
 * scrollBehavior: 路由切换时的滚动行为
 *   () => ({ y: 0 }) 表示切换路由时始终滚动到页面顶部
 */
const createRouter = () => new Router({
  // mode: 'history', // 使用history模式需要服务端配置支持
  scrollBehavior: () => ({ y: 0 }), // 滚动到顶部
  routes: constantRoutes // 初始加载的路由
})

// 创建路由实例
const router = createRouter()

/**
 * 重置路由函数
 *
 * 在用户登出或权限变更时调用此函数
 * 创建一个新的路由实例并替换掉当前的路由实例
 * 这样可以清除所有动态添加的路由
 *
 * 使用场景：
 * 1. 用户退出登录
 * 2. 切换用户角色
 * 3. 权限信息过期需要重新获取
 */
export function resetRouter () {
  const newRouter = createRouter()
  // router.matcher 负责匹配路由规则，重新赋值即可重置路由
  router.matcher = newRouter.matcher
}

/**
 * 修复Vue Router 3.1.0+ 版本的重定向问题
 *
 * 问题描述：当从 "/login?redirect=%2Fdashboard" 跳转到 "/" 时
 * 控制台会报错 "Redirected when going from ... to ..."
 *
 * 解决方案：重写 Router.prototype.push 方法，添加 .catch(err => err)
 * 让重复导航的错误被静默处理而不是抛出异常
 *
 * Vue Router 3.1.0+ 默认情况下，相同的导航会被视为错误
 * 这个修改让它变成静默失败，不影响用户体验
 */
const originalPush = Router.prototype.push
Router.prototype.push = function push (location, onResolve, onReject) {
  // 如果传入了成功/失败的回调，则正常执行
  if (onResolve || onReject) return originalPush.call(this, location, onResolve, onReject)
  // 否则添加错误捕获，静默处理重复导航
  return originalPush.call(this, location).catch(err => err)
}

// 导出路由实例，作为默认导出
export default router;
