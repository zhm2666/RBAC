/**
 * ===========================================
 * 前端核心文件注释说明
 * ===========================================
 *
 * 本项目是一个基于 Vue.js + Element UI + Vuex + Vue Router 的RBAC权限管理系统前端
 *
 * 技术栈介绍：
 * - Vue.js: 渐进式JavaScript框架，用于构建用户界面
 * - Vue Router: Vue官方路由管理器，用于构建单页应用
 * - Vuex: Vue官方状态管理库，用于管理应用全局状态
 * - Element UI: 基于Vue的组件库，提供丰富的UI组件
 * - Axios: HTTP请求库，用于与后端API通信
 * - NProgress: 页面加载进度条插件
 *
 * 目录结构说明：
 * - src/api/          : API接口封装
 * - src/components/   : 公共组件
 * - src/directive/    : 自定义指令（如权限指令）
 * - src/icons/        : SVG图标
 * - src/layout/       : 页面布局组件
 * - src/router/       : 路由配置
 * - src/store/        : Vuex状态管理
 * - src/styles/       : 全局样式
 * - src/utils/        : 工具函数
 * - src/views/        : 页面视图组件
 *
 * 核心流程：
 * 1. main.js 是项目入口文件
 * 2. router/index.js 定义静态路由
 * 3. router/permission.js 处理路由权限验证
 * 4. store/modules/user.js 管理用户登录状态
 * 5. store/modules/permission.js 管理动态路由和权限
 * 6. api/request.js 封装Axios，统一处理请求和响应
 *
 * ===========================================
 */

import Vue from 'vue'
import App from './App.vue'
import router from './router'
import store from './store'

// 引入Element UI组件库和样式
import ElementUI from 'element-ui'
import 'element-ui/lib/theme-chalk/index.css'

// normalize.css: 统一不同浏览器的默认样式
import 'normalize.css/normalize.css'

// 引入全局样式文件
import '@/styles/index.scss'

// js-cookie: 用于处理Cookie的库
// 这里用于存储用户选择的Element UI组件大小
import Cookies from 'js-cookie'

// 引入字典组件，用于在页面中使用数据字典
import dict from './components/Dict'

// 引入权限指令，用于按钮级别的权限控制
import permission from '@/directive/permission'

// 引入图标组件
import '@/icons'

// 引入路由权限控制脚本，在路由跳转前进行权限验证
import '@/router/permission'

/**
 * 注册字典组件为全局组件
 * 使用方法: <dict tag="el-tag" data="dict_data" />
 */
Vue.use(dict)

/**
 * 注册权限指令为全局指令
 * 使用方法: v-permission="['admin', 'editor']"
 */
Vue.use(permission)

/**
 * 注册Element UI组件库
 * size: 设置Element UI组件的默认尺寸，可选值：'large', 'medium', 'small', 'mini'
 *       默认从Cookie中读取用户上次的选择，如果没有则使用'small'
 */
Vue.use(ElementUI, {
  size: Cookies.get('size') || 'small',
})

/**
 * 关闭Vue的生产提示
 * 在开发环境下，Vue会显示一些提示信息，生产环境下自动关闭
 */
Vue.config.productionTip = false

/**
 * 创建Vue实例
 *
 * render: h => h(App) 是 render: function(createElement) { return createElement(App) } 的简写
 *         这是一个渲染函数，用于将App组件渲染到#app元素中
 *
 * $mount('#app'): 将Vue实例挂载到id为app的DOM元素上
 */
new Vue({
  router,   // 注入路由实例，使整个应用可以使用路由功能
  store,    // 注入Vuex store，使整个应用可以访问全局状态
  render: h => h(App),  // 渲染App组件
}).$mount('#app')  // 将Vue实例挂载到HTML中的<div id="app"></div>元素
