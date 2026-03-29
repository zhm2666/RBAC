/**
 * ===========================================
 * 路由权限控制 - src/router/permission.js
 * ===========================================
 *
 * 本文件是路由守卫（Navigation Guard）的核心配置文件
 * 在Vue Router中，"守卫"是一种可以在路由切换前/后执行的钩子函数
 *
 * 守卫的作用：
 * 1. 验证用户是否已登录
 * 2. 检查用户是否有访问该页面的权限
 * 3. 控制页面访问权限和页面加载流程
 *
 * 守卫类型：
 * - beforeEach: 路由切换前触发，可用于权限验证
 * - afterEach: 路由切换后触发，可用于页面加载完成后的处理
 *
 * 权限验证流程：
 * 1. 检查用户是否有Token（表示已登录）
 * 2. 如果有Token，检查用户信息是否已加载
 * 3. 如果已加载，直接放行
 * 4. 如果未加载，从后端获取用户信息和动态路由
 * 5. 如果没有Token，且页面不在白名单中，跳转到登录页
 *
 * ===========================================
 */

import router from '.'
import store from '../store'
import NProgress from 'nprogress'
// 导入NProgress的CSS样式，显示页面顶部加载进度条
import 'nprogress/nprogress.css'
import { Message } from 'element-ui'
import TokenManage from '@/utils/tokenManage'
import getPageTitle from '@/utils/get-page-title'

/**
 * 配置NProgress（页面顶部加载进度条）
 * showSpinner: false 表示不显示右边的小圆圈加载动画
 */
NProgress.configure({ showSpinner: false })

/**
 * 白名单 - 不需要登录就可以访问的路由
 * 即使没有Token，这些页面也可以访问
 *
 * 通常包含：
 * - 登录页
 * - 注册页
 * - 忘记密码页
 * - 首页/帮助页 等公开页面
 */
const whiteList = ['/login']

/**
 * beforeEach 守卫 - 全局前置守卫
 *
 * 参数说明：
 * - to: 即将进入的目标路由对象，包含路由路径、参数等信息
 * - from: 即将离开的当前路由对象
 * - next: 一个函数，用于确认导航
 *   - next(): 放行，继续导航
 *   - next('/login'): 跳转到指定路径
 *   - next(false): 取消导航
 *
 * 执行流程：
 * 1. 启动进度条
 * 2. 设置页面标题
 * 3. 检查Token
 * 4. 根据Token状态和目标路由决定是否放行
 */
router.beforeEach(async (to, from, next) => {
  // 启动进度条，显示页面加载状态
  NProgress.start()

  // 设置页面标题，getPageTitle函数会根据路由meta中的title生成完整标题
  document.title = getPageTitle(to.meta.title)

  // 从TokenManage中获取Token
  const hasToken = TokenManage.getToken()

  // 如果有Token（用户已登录）
  if (hasToken) {
    // 如果是去登录页面，说明用户已经登录，直接跳转到首页
    if (to.path === '/login') {
      next({ path: '/' })  // 重定向到首页
      NProgress.done()      // 结束进度条
    } else {
      // 不是去登录页，检查是否已加载用户角色信息

      // store.getters.roles 是Vuex的计算属性，获取用户的角色数组
      // 如果roles数组有值，说明已经加载过用户信息，可以直接放行
      const hasRoles = store.getters.roles && store.getters.roles.length > 0

      if (hasRoles) {
        // 已经加载过用户信息和路由，直接放行
        next()
      } else {
        // 还没有加载过用户信息，需要从后端获取
        try {
          // 1. 调用user/getInfo action获取用户基本信息（用户名、角色、权限等）
          await store.dispatch('user/getInfo')

          // 2. 调用permission/generateRoutes action获取该用户的动态路由
          const accessRoutes = await store.dispatch('permission/generateRoutes')

          // 3. 将动态路由添加到路由表中
          // router.addRoute() 是动态添加路由的方法
          accessRoutes.forEach(route => router.addRoute(route))

          // 4. 使用 replace 模式导航到目标页面
          // replace: true 表示替换当前历史记录，而不是添加新记录
          // 这样用户点击浏览器后退按钮时不会回到登录页
          next({ ...to, replace: true })

        } catch (error) {
          // 如果发生错误（通常是Token过期或无效）
          Message.error(error || 'Has Error')  // 显示错误提示

          // 清除无效的Token
          TokenManage.removeToken()

          // 跳转到登录页，并带上redirect参数，登录成功后可以跳回来
          next(`/login?redirect=${to.path}`)

          // 结束进度条
          NProgress.done()
        }
      }
    }
  } else {
    // 没有Token（用户未登录）

    // 检查目标路由是否在白名单中
    if (whiteList.indexOf(to.path) !== -1) {
      // 在白名单中，允许访问
      next()
    } else {
      // 不在白名单中，跳转到登录页
      // 同时记录原本要访问的页面路径，登录成功后可以跳转回来
      next(`/login?redirect=${to.path}`)

      // 结束进度条
      NProgress.done()
    }
  }
})

/**
 * afterEach 守卫 - 全局后置守卫
 *
 * 在每次路由切换后执行，用于页面切换后的收尾工作
 * 这里主要用于结束进度条
 *
 * 注意：后置守卫没有next参数，不能改变导航
 */
router.afterEach(() => {
  // 结束NProgress进度条
  NProgress.done()
})
