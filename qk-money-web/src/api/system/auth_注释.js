/**
 * ===========================================
 * 认证API模块 - src/api/system/auth.js
 * ===========================================
 *
 * 本文件封装了用户认证相关的API接口
 *
 * 什么是API？
 * API（Application Programming Interface）是后端服务提供的编程接口
 * 前端通过HTTP请求调用这些接口来与后端交互
 *
 * 本项目使用的API规范：
 * - 请求方式：RESTful风格
 *   - GET: 获取资源
 *   - POST: 创建资源
 *   - PUT: 更新资源
 *   - DELETE: 删除资源
 * - 数据格式：JSON
 *
 * 本模块包含以下接口：
 * 1. buildRouter: 获取用户有权限访问的路由
 * 2. login: 用户登录
 * 3. getInfo: 获取当前用户信息
 * 4. logout: 用户登出
 *
 * ===========================================
 */

// 导入封装的axios实例
// 这个实例已经配置了baseURL、请求拦截器、响应拦截器等
import request from '@/api/request'

/**
 * 获取用户动态路由
 *
 * 调用时机：用户登录后，在路由守卫中调用
 * 返回数据：用户有权限访问的路由配置数组
 *
 * @returns {Promise} 返回包含路由数据的Promise
 *
 * 后端返回格式示例：
 * [
 *   {
 *     path: 'system',
 *     name: 'System',
 *     component: 'Layout',
 *     meta: { title: '系统管理', icon: 'system' },
 *     children: [
 *       { path: 'user', name: 'User', component: 'system/user/index', meta: {...} },
 *       { path: 'role', name: 'Role', component: 'system/role/index', meta: {...} }
 *     ]
 *   }
 * ]
 */
export function buildRouter() {
  return request({
    url: '/auth/router',     // API路径
    method: 'get'           // HTTP方法：GET请求
  })
}

/**
 * 用户登录
 *
 * 调用时机：用户在登录页面点击登录按钮时调用
 * 功能描述：验证用户名密码，成功后返回Token
 *
 * @param {Object} data - 登录数据
 * @param {string} data.username - 用户名
 * @param {string} data.password - 密码
 * @returns {Promise} 返回包含Token的Promise
 *
 * 请求数据示例：
 * { username: 'admin', password: '123456' }
 *
 * 后端返回格式示例：
 * {
 *   code: 200,
 *   message: 'success',
 *   data: {
 *     accessToken: 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...',
 *     expiresIn: 7200
 *   }
 * }
 */
export function login(data) {
  return request({
    url: '/auth/login',      // API路径
    method: 'post',         // HTTP方法：POST请求
    data                    // 请求体数据
  })
}

/**
 * 获取当前用户信息
 *
 * 调用时机：
 * 1. 用户登录成功后
 * 2. 用户刷新页面时（在路由守卫中）
 *
 * 功能描述：获取当前登录用户的详细信息、角色列表和权限列表
 *
 * @returns {Promise} 返回包含用户信息的Promise
 *
 * 后端返回格式示例：
 * {
 *   code: 200,
 *   data: {
 *     roles: [
 *       { roleCode: 'admin', roleName: '管理员', level: 1 },
 *       { roleCode: 'editor', roleName: '编辑', level: 2 }
 *     ],
 *     info: {
 *       id: 1,
 *       username: 'admin',
 *       email: 'admin@example.com',
 *       avatar: '/avatar.jpg'
 *     },
 *     permissions: [
 *       { permission: 'user:view' },
 *       { permission: 'user:edit' },
 *       { permission: 'user:delete' }
 *     ]
 *   }
 * }
 */
export function getInfo() {
  return request({
    url: '/auth/own',        // API路径
    method: 'get'           // HTTP方法：GET请求
  })
}

/**
 * 用户登出
 *
 * 调用时机：用户点击"退出登录"按钮时调用
 * 功能描述：通知后端使当前Token失效，清除会话
 *
 * @returns {Promise} 返回登出操作结果的Promise
 *
 * 后端返回格式示例：
 * {
 *   code: 200,
 *   message: 'success'
 * }
 */
export function logout() {
  return request({
    url: '/auth/logout',     // API路径
    method: 'post'          // HTTP方法：POST请求
  })
}
