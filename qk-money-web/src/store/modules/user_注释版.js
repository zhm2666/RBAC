/**
 * ===========================================
 * 用户状态管理 - src/store/modules/user.js
 * ===========================================
 *
 * 本文件是Vuex的user模块，负责管理用户相关的状态和操作
 *
 * Vuex是什么？
 * Vuex是Vue.js的状态管理模式，用于管理应用的全局状态
 * 它包含以下几个核心概念：
 * - State: 存储状态数据，类似组件中的data
 * - Getters: 从State派生的计算属性
 * - Mutations: 同步修改State的方法（唯一修改State的途径）
 * - Actions: 包含异步操作或复杂逻辑的方法，可以提交Mutations
 *
 * 为什么需要Vuex？
 * 在大型应用中，多个组件可能需要共享状态
 * 如果每个组件都维护自己的状态，会导致数据同步困难
 * Vuex提供了一个中心化的状态存储，所有组件都可以访问和修改
 *
 * 本模块职责：
 * 1. 用户登录/登出
 * 2. 获取和存储用户信息
 * 3. 管理用户的Token、角色、权限
 *
 * ===========================================
 */

import { resetRouter } from '@/router'  // 重置路由的工具函数
// 从auth API模块导入登录、登出、获取用户信息的API方法
import { login, logout, getInfo } from '@/api/system/auth'
import TokenManage from '@/utils/tokenManage'  // Token管理工具

/**
 * State - 状态数据
 *
 * 这里定义的用户状态会被存储在Vuex store中
 * 所有组件都可以通过 this.$store.state.user.xxx 访问
 */
const state = {
  // 用户名
  username: null,
  // 用户详细信息对象，包含用户ID、邮箱、头像等
  user: {},
  // 用户角色数组，如 ['admin', 'editor']
  roles: [],
  // 用户权限数组，如 ['user:view', 'user:edit', 'user:delete']
  permissions: []
}

/**
 * Mutations - 同步修改State的方法
 *
 * Vuex要求必须通过mutations来修改state，不能直接修改
 * mutations必须是同步函数
 *
 * 约定俗成的命名规范：SET_XXX 表示设置某个值
 */
const mutations = {
  // 设置用户名
  SET_USERNAME: (state, username) => {
    state.username = username
  },
  // 设置用户详细信息
  SET_USER: (state, user) => {
    state.user = user
  },
  // 设置用户角色数组
  SET_ROLES: (state, roles) => {
    state.roles = roles
  },
  // 设置用户权限数组
  SET_PERMISSIONS: (state, permissions) => {
    state.permissions = permissions
  }
}

/**
 * Actions - 异步操作和复杂逻辑
 *
 * Actions可以包含异步操作（如API调用），并且可以提交mutations
 * 组件通过dispatch来触发actions
 *
 * 使用Promise的好处：
 * 组件可以在登录成功后执行特定操作（如跳转到首页）
 */
const actions = {
  /**
   * 用户登录
   *
   * @param {Object} context - Vuex的context对象，包含commit、dispatch、state等
   * @param {Object} loginInfo - 登录信息，包含username和password
   * @returns {Promise} - 登录操作的结果
   */
  login({ commit }, loginInfo) {
    // 从loginInfo中解构出用户名和密码
    const { username, password } = loginInfo

    return new Promise((resolve, reject) => {
      // 调用登录API
      login({ username: username.trim(), password: password }).then(response => {
        // API返回的数据结构通常是 { data: { accessToken: 'xxx' } }
        const { data } = response

        // 将Token存储到Cookie/localStorage中
        // 下次访问时可以从这里读取Token
        TokenManage.setToken(data.accessToken)

        // 登录成功，调用resolve
        resolve()
      }).catch(error => {
        // 登录失败，调用reject
        reject(error)
      })
    })
  },

  /**
   * 获取用户信息
   *
   * 在用户登录后或刷新页面时调用
   * 从后端获取用户的详细信息、角色和权限
   */
  getInfo({ commit }) {
    return new Promise((resolve, reject) => {
      // 调用获取用户信息的API
      getInfo().then(response => {
        const { data } = response

        // 如果没有返回数据，说明Token可能无效
        if (!data) {
          reject('Verification failed, please Login again.')
        }

        // 从返回数据中解构出角色、用户信息和权限
        // 这里的data结构是后端定义的，通常包含：
        // { roles: [...], info: {...}, permissions: [...] }
        const { roles, info, permissions } = data

        // 如果没有角色，说明该用户没有被分配角色
        // 这是个严重问题，拒绝访问
        if (!roles || roles.length <= 0) {
          reject('getInfo: roles must be a non-null array!')
        }

        // 计算用户的最高角色级别（角色level值越小，级别越高）
        // roles格式可能是 [{ roleCode: 'admin', level: 1 }, { roleCode: 'editor', level: 2 }]
        // reduce函数找出最小的level值
        info.level = roles.map(role => role.level).reduce((pre, next) => pre > next ? next : pre)

        // 通过mutations更新Vuex中的状态
        commit('SET_USERNAME', info.username)         // 设置用户名
        commit('SET_USER', info)                       // 设置用户信息
        commit('SET_PERMISSIONS', permissions.map(role => role.permission))  // 设置权限数组
        commit('SET_ROLES', roles.map(role => role.roleCode))  // 设置角色数组

        // 返回完整数据，供调用者使用
        resolve(data)
      }).catch(error => {
        reject(error)
      })
    })
  },

  /**
   * 用户登出
   *
   * 清除用户的所有状态和存储，回到未登录状态
   */
  logout({ commit, state, dispatch }) {
    return new Promise((resolve, reject) => {
      // 调用登出API，通知后端使当前Token失效
      logout(state.token).then(() => {
        // 清除Vuex中的用户状态
        commit('SET_USERNAME', null)
        commit('SET_USER', {})
        commit('SET_ROLES', [])
        commit('SET_PERMISSIONS', [])

        // 清除存储的Token
        TokenManage.removeToken()

        // 重置路由，移除所有动态添加的路由
        resetRouter()

        // 清除标签页（TagsView）中的所有视图
        // root: true 表示访问根模块的action
        dispatch('tagsView/delAllViews', null, { root: true })

        resolve()
      }).catch(error => {
        reject(error)
      })
    })
  },

  /**
   * 重置Token
   *
   * 与logout的区别：
   * - resetToken: 只清除Token，不调用后端API
   * - logout: 清除Token并调用后端API使Token失效
   *
   * 使用场景：
   * - Token过期时清除本地状态
   * - 需要重新登录时清除旧数据
   */
  resetToken({ commit }) {
    return new Promise(resolve => {
      // 清除所有用户相关的状态
      commit('SET_USERNAME', null)
      commit('SET_USER', {})
      commit('SET_ROLES', [])
      commit('SET_PERMISSIONS', [])

      // 清除Token
      TokenManage.removeToken()

      resolve()
    })
  }
}

/**
 * Export - 导出模块
 *
 * namespaced: true 使得这个模块成为命名空间模块
 * 访问时需要使用模块名作为前缀，如 this.$store.commit('user/SET_USERNAME')
 * 这样可以避免不同模块之间的命名冲突
 */
export default {
  namespaced: true,
  state,
  mutations,
  actions
}
