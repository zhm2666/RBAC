/**
 * ===========================================
 * Vuex Store 主文件 - src/store/index.js
 * ===========================================
 *
 * 本文件是Vuex Store的入口文件，负责整合所有Vuex模块
 *
 * Vuex是什么？
 * Vuex是Vue.js的状态管理模式，用于集中管理应用的所有组件状态
 * 类似于后端的数据库，但存储在浏览器内存中（刷新页面会重置）
 *
 * 为什么需要Vuex？
 * 1. 组件间共享数据：多个组件需要使用相同的数据
 * 2. 状态管理：跟踪数据的变化，便于调试
 * 3. 单向数据流：数据总是单向流动，易于理解
 *
 * Vuex核心概念：
 * - State: 单一状态树，整个应用的状态存储在一个大对象中
 * - Getters: 从state派生的计算属性，类似computed
 * - Mutations: 同步修改state的唯一方式
 * - Actions: 可以包含异步操作，通过提交mutations来修改state
 * - Modules: 将store分割成多个模块，每个模块有自己的state、getters、mutations、actions
 *
 * ===========================================
 */

import Vue from "vue";
import Vuex from "vuex";

// 导入 getters，计算属性
import getters from './getters'

// 在Vue中注册Vuex插件
Vue.use(Vuex);

/**
 * 动态导入所有Vuex模块
 *
 * Webpack的require.context()特性：
 * 这是一个Webpack的特殊API，可以在构建时动态导入匹配某个模式的所有文件
 *
 * 参数说明：
 * - './modules': 要搜索的目录
 * - true: 是否搜索子目录
 * - /\.js$/': 匹配的文件模式（以.js结尾的文件）
 *
 * 例如：./modules/app.js、./modules/user.js 都会被导入
 */
const modulesFiles = require.context('./modules', true, /\.js$/)

// you do not need `import app from './modules/app'`
// it will auto require all vuex module from modules file
// 上面的注释说明：不需要手动一个个导入，require.context会自动导入所有模块

/**
 * 遍历导入的模块文件，生成模块对象
 *
 * reduce函数的工作原理：
 * modulesFiles.keys() 返回匹配的文件路径数组，如 ['./app.js', './user.js']
 * reduce遍历这个数组，将每个文件路径映射为模块名，并将模块内容存储到modules对象中
 *
 * 转换过程：
 * - './app.js' => 'app'
 * - './user.js' => 'user'
 */
const modules = modulesFiles.keys().reduce((modules, modulePath) => {
  // set './app.js' => 'app'
  // 正则表达式解释：
  // ^\.\/ 匹配开头的 './'
  // (.*) 捕获组，匹配任意字符（模块名）
  // \.\w+$ 匹配结尾的 '.js'
  // $1 替换为捕获组的内容（模块名）
  const moduleName = modulePath.replace(/^\.\/(.*)\.\w+$/, '$1')

  // 加载模块文件的内容
  const value = modulesFiles(modulePath)

  // 将模块内容添加到modules对象中
  // value.default 是ES6模块的默认导出
  modules[moduleName] = value.default

  return modules
}, {})

/**
 * 创建并导出Vuex Store实例
 *
 * modules: 包含所有动态导入的模块
 *   - app: 应用设置（侧边栏状态、设备类型等）
 *   - user: 用户状态（登录信息、Token、角色等）
 *   - permission: 权限状态（路由、权限等）
 *   - settings: 系统设置（主题、固定头部等）
 *   - tagsView: 标签页视图状态
 *
 * getters: 整个store的计算属性
 *   用于从state派生出一些数据，或者组合多个state的数据
 */
export default new Vuex.Store({
  modules,   // 导入的所有Vuex模块
  getters     // 整个store的计算属性
})
