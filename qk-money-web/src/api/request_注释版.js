/**
 * ===========================================
 * HTTP请求封装 - src/api/request.js
 * ===========================================
 *
 * 本文件使用Axios封装了一个全局的HTTP请求工具
 * 所有与后端的API通信都通过这个封装后的请求实例来完成
 *
 * Axios封装的目的：
 * 1. 统一配置：请求基础URL、超时时间、重试次数等
 * 2. 请求拦截：在请求发送前统一处理（如添加Token、租户信息等）
 * 3. 响应拦截：在收到响应后统一处理（如错误提示、Token过期处理等）
 * 4. 统一错误处理：避免在每个API调用处重复编写错误处理代码
 *
 * 重要概念：
 * - Token: 用户登录后后端返回的令牌，用于身份验证
 * - Tenant（租户）: 多租户系统中的概念，不同租户数据隔离
 * - Request ID: 请求唯一标识，用于日志追踪
 * - 国际化(i18n): 支持多语言
 *
 * ===========================================
 */

import MoneyConfig from '@/money.config'  // 应用配置文件
import axios from 'axios'                  // HTTP请求库
import { Message } from 'element-ui'        // Element UI消息提示组件
import TokenManage from '@/utils/tokenManage'  // Token管理工具
import store from '@/store'                 // Vuex store

/**
 * 创建Axios实例
 *
 * 使用axios.create()创建一个可以复用的请求实例
 * 所有通过这个实例发送的请求都会使用相同的默认配置
 */
const instance = axios.create({
  // baseURL: 请求的基础URL
  // process.env.VUE_APP_BASE_API 是环境变量，通常在 .env 文件中配置
  // 开发环境可能是 '/api'，生产环境是实际的后端服务器地址
  baseURL: process.env.VUE_APP_BASE_API,

  // timeout: 请求超时时间（毫秒）
  // 如果请求超过这个时间没有响应，则视为超时
  timeout: 300000,  // 5分钟

  // retry: 请求失败后自动重试的次数
  // 注意：这个功能需要配合axios-retry插件使用
  retry: 3,
})

/**
 * 请求拦截器（Request Interceptor）
 *
 * 在请求发送之前拦截，可以对请求进行统一的修改和增强
 * 这是全局配置的最佳位置
 */
instance.interceptors.request.use(
  // config: 请求配置对象，包含url、method、headers等信息
  async config => {
    // ========== 租户(Tenant)处理 ==========
    // 从URL参数中解析租户代码
    // window.location.search.substring(1) 获取URL中?后面的参数部分
    // 例如：/user?tenant=tenant1 => tenant=tenant1
    let tenantQuery = window.location.search.substring(1).match(
      new RegExp('(^|&)tenant=([^&]*)(&|$)', 'i')
    )

    // 如果URL中有租户参数
    if (tenantQuery) {
      // 如果window.tenant还没有缓存
      if (!window.tenant) {
        // 从URL中提取租户代码（去除可能的斜杠）
        const tenantCode = tenantQuery[2].replace('/', '')

        // 调用API查询租户信息，获取租户ID
        // 这是一个同步请求，获取租户详情
        window.tenant = await axios
          .get(`${process.env.VUE_APP_BASE_API}/tenants/byCode?code=${tenantCode}`)
          .then(res => res.data?.data)  // 提取返回数据中的data字段
      }

      // 将租户ID添加到请求头中
      // 后端通过这个Header识别是哪个租户的请求
      config.headers[MoneyConfig.tenantHeader] = window.tenant.id
    }

    // ========== 鉴权Token ==========
    // 从TokenManage获取Token，添加到请求头
    // 格式通常是 "Bearer {token}"，后端会验证这个Token
    config.headers[MoneyConfig.tokenHeader] = `${MoneyConfig.tokenType} ${TokenManage.getToken()}`

    // ========== Request ID（请求唯一标识） ==========
    // 生成一个时间戳作为请求ID，用于日志追踪和问题排查
    config.headers[MoneyConfig.requestIdHeader] = new Date().getTime()

    // ========== 国际化(i18n)语言设置 ==========
    // 告诉后端当前客户端使用的语言，后端可以返回对应语言的响应
    config.headers[MoneyConfig.i18nHeader] = MoneyConfig.lang

    // ========== 时区设置 ==========
    // 告诉后端当前客户端所在的时区
    // 后端在处理时间相关数据时可以正确转换
    config.headers[MoneyConfig.timezoneHeader] = MoneyConfig.timezone

    // 返回修改后的config，继续发送请求
    return config
  },

  // 请求错误的处理函数
  error => {
    console.error(error)  // 在控制台打印错误信息
    return Promise.reject(error)  // 将错误传递给后续的catch处理
  }
)

/**
 * 响应拦截器（Response Interceptor）
 *
 * 在收到服务器响应后拦截，可以统一处理响应数据和错误
 */
instance.interceptors.response.use(
  // 响应成功（HTTP状态码2xx）的处理
  response => {
    const body = response.data  // 获取响应体中的数据

    // 如果响应体中没有code字段（可能是非标准接口），直接返回
    if (!body.code) return body

    // 检查业务状态码是否为200（成功）
    if (body.code !== 200) {
      // 业务错误，显示错误消息
      const errorMsg = body.message || 'Error'  // 优先使用后端返回的错误消息
      Message({
        message: errorMsg,
        type: 'error',        // 显示为错误类型（红色提示）
        duration: 5 * 1000,  // 显示5秒后自动关闭
      })
      // 返回一个被拒绝的Promise，可以在调用处通过catch捕获
      return Promise.reject(new Error(errorMsg))
    }

    // 业务成功，返回数据
    return body
  },

  // 响应失败（HTTP状态码非2xx）的处理
  error => {
    const status = error.response?.status  // 获取HTTP状态码

    // ========== 401 未授权/Token过期 ==========
    if (status === 401) {
      Message({
        message: '登录状态已过期',
        type: 'error',
        duration: 5 * 1000,
      })

      // 调用Vuex的resetToken action清除用户状态
      store.dispatch('user/resetToken').then(() => {
        // 重新加载页面，让用户重新登录
        location.reload()
      })

    // ========== 403 无权限 ==========
    } else if (status === 403) {
      Message({
        message: '您没有权限哦',
        type: 'error',
        duration: 5 * 1000,
      })

    // ========== 其他错误 ==========
    } else {
      Message({
        message: error.message || '请求失败，请稍后重试',
        type: 'error',
        duration: 5 * 1000,
      })
    }

    // 返回被拒绝的Promise
    return Promise.reject(error)
  }
)

// 导出封装好的axios实例
// 建议：在项目中统一使用这个实例发送请求，而不是直接使用axios
export default instance
