/**
 * ===========================================
 * 权限模块 - src/store/modules/permission.js
 * ===========================================
 *
 * 本文件是Vuex的permission模块，负责管理动态路由和权限控制
 *
 * 动态路由的概念：
 * - 静态路由：在代码中写死的路由，所有用户都能看到
 * - 动态路由：根据用户权限从后端获取的路由，不同用户看到不同的菜单
 *
 * 为什么需要动态路由？
 * 在RBAC（基于角色的访问控制）系统中，不同角色的用户应该看到不同的功能菜单
 * 普通员工不应该看到"系统管理"菜单
 * 普通管理员不应该看到"超级管理员"的功能
 *
 * 本模块职责：
 * 1. 从后端获取用户有权限访问的路由
 * 2. 将后端返回的路由配置转换为Vue Router认识的格式
 * 3. 将转换后的路由添加到路由表中
 *
 * ===========================================
 */

import { constantRoutes } from '@/router'  // 导入静态路由
import Layout from '@/layout/index'        // 导入布局组件
import { buildRouter } from '@/api/system/auth'  // 获取路由的API

/**
 * State - 状态数据
 */
const state = {
  // routes: 完整的路由列表（静态路由 + 动态路由）
  routes: [],
  // addRoutes: 仅包含动态添加的路由
  // 用于在需要时清除这些动态路由（如用户登出时）
  addRoutes: []
}

/**
 * Mutations - 同步修改State的方法
 */
const mutations = {
  /**
   * 设置路由
   *
   * 将静态路由和动态路由合并，存储到state中
   * @param {Array} state - Vuex state
   * @param {Array} routes - 后端返回的动态路由
   */
  SET_ROUTES: (state, routes) => {
    // 合并静态路由和动态路由
    state.routes = constantRoutes.concat(routes)
    // 单独存储动态路由，便于后续操作
    state.addRoutes = routes
  }
}

/**
 * Actions - 异步操作
 */
const actions = {
  /**
   * 生成动态路由
   *
   * 这是权限控制的核心函数
   * 流程：
   * 1. 从后端获取该用户的路由配置
   * 2. 处理路由配置（转换组件路径为实际组件）
   * 3. 添加404路由
   * 4. 提交mutation更新state
   * 5. 返回路由列表给调用者
   */
  generateRoutes({ commit }) {
    return new Promise(resolve => {
      // 调用API获取用户的动态路由
      buildRouter().then(res => {
        let accessedRoutes = res.data

        // 对路由数据进行整理和转换
        collatingOfData(null, accessedRoutes)

        // 添加404页面路由
        // 注意：404必须放在最后，因为Vue Router按顺序匹配路由
        // path: '*' 会匹配所有未匹配的路径
        accessedRoutes.push({ path: '*', redirect: '/404', hidden: true })

        // 提交mutation更新state
        commit('SET_ROUTES', accessedRoutes)

        // 返回路由列表
        // 调用者（如permission.js路由守卫）会遍历这个数组
        // 使用 router.addRoute() 将每个路由添加到路由表
        resolve(accessedRoutes)
      })
    })
  }
}

/**
 * 整理路由数据
 *
 * 将后端返回的路由配置转换为Vue Router可以识别的格式
 *
 * 后端返回的格式可能是：
 * {
 *   path: 'user',
 *   component: 'Layout',
 *   name: 'User',
 *   meta: { title: '用户管理' },
 *   children: [...]
 * }
 *
 * 转换后需要：
 * - component: 'Layout' => component: Layout (组件对象)
 * - component: 'user/index' => component: function (懒加载函数)
 *
 * @param {Object} parentRoute - 父路由，用于处理嵌套关系
 * @param {Array} accessedRoutes - 路由配置数组
 */
const collatingOfData = (parentRoute, accessedRoutes) => {
  // 遍历每个路由配置
  accessedRoutes.forEach(route => {
    // 检查是否为外部链接
    // 如果设置了iframe属性，说明这是一个外部URL（在新窗口打开）
    if (!route.iframe) {
      // 处理组件
      if (route.component === 'Layout') {
        // 如果组件名称是'Layout'，直接使用导入的Layout组件
        route.component = Layout

        // 路径处理
        // 如果路径不以'/'开头，加上'/'
        // 这是因为顶级路由需要有前缀，否则无法正确跳转
        if (!route.path.startsWith('/')) {
          route.path = '/' + route.path
        }
      } else {
        // 其他组件使用懒加载
        // 将字符串路径如 'user/index' 转换为懒加载函数
        route.component = loadView(route.component)
      }

      // 递归处理子路由
      if (route.children && route.children.length) {
        // 如果有子路由，递归处理
        collatingOfData(route, route.children)
      } else {
        // 如果没有子路由，删除children属性
        // 避免Vue Router报错
        delete route.children
      }
    }
  })
}

/**
 * 懒加载视图组件
 *
 * 使用Vue的require.context或动态import实现按需加载
 * 这样可以减小首屏加载的体积，提高应用性能
 *
 * 只有当用户真正访问某个页面时，对应的组件才会被加载
 *
 * @param {string} view - 组件路径，如 'system/user/index'
 * @returns {Function} - 返回一个Promise，在调用时加载组件
 */
export const loadView = (view) => {
  // 使用require实现懒加载
  // @/views/ 是组件的基础路径
  // view 是相对于views的路径
  return (resolve) => require([`@/views/${view}`], resolve)
}

/**
 * Export - 导出模块
 */
export default {
  namespaced: true,
  state,
  mutations,
  actions
}
