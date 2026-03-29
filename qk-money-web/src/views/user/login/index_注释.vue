/**
 * ===========================================
 * 登录页面 - src/views/user/login/index.vue
 * ===========================================
 *
 * 本文件是用户登录页面组件
 *
 * Vue组件结构说明：
 * 一个.vue文件通常包含三部分：
 * 1. <template>: HTML模板，定义页面的结构
 * 2. <script>: JavaScript代码，定义组件的逻辑
 * 3. <style>: CSS样式，定义页面的外观
 *
 * 本页面功能：
 * 1. 显示登录表单（用户名、密码输入框）
 * 2. 密码显示/隐藏切换
 * 3. 表单验证
 * 4. 调用登录API
 * 5. 登录成功后跳转到目标页面
 *
 * ===========================================
 */

<template>
  <!-- 登录容器 - 全屏背景 -->
  <div class="login-container">
    <!-- el-form: Element UI的表单组件 -->
    <!-- ref="loginForm": 组件引用，用于在JS中访问表单实例 -->
    <!-- :model="loginForm": 绑定表单数据对象 -->
    <!-- :rules="loginRules": 绑定表单验证规则 -->
    <!-- class="login-form": 表单样式类 -->
    <!-- auto-complete="on": 浏览器自动完成功能（关闭） -->
    <el-form ref="loginForm" :model="loginForm" :rules="loginRules" class="login-form" auto-complete="on" label-position="left">

      <!-- 标题容器 -->
      <div class="title-container">
        <h3 class="title">Login Form</h3>
      </div>

      <!-- 用户名输入框 -->
      <el-form-item prop="username">
        <!-- 图标容器 -->
        <span class="svg-container">
          <!-- svg-icon: 自定义的SVG图标组件 -->
          <svg-icon icon-class="user" />
        </span>
        <!-- el-input: Element UI的输入框组件 -->
        <!-- ref="username": 引用 -->
        <!-- v-model="loginForm.username": 双向绑定到loginForm.username -->
        <!-- placeholder: 占位提示文本 -->
        <!-- name="username": 表单字段名 -->
        <!-- type="text": 文本类型 -->
        <!-- tabindex: Tab键顺序 -->
        <!-- auto-complete: 自动完成 -->
        <el-input
          ref="username"
          v-model="loginForm.username"
          placeholder="Username"
          name="username"
          type="text"
          tabindex="1"
          auto-complete="on"
        />
      </el-form-item>

      <!-- 密码输入框 -->
      <el-form-item prop="password">
        <span class="svg-container">
          <svg-icon icon-class="password" />
        </span>
        <!-- :key="passwordType": 使用动态key实现密码显示/隐藏切换时重新渲染 -->
        <!-- :type="passwordType": 动态绑定input类型，password或text -->
        <!-- @keyup.enter.native: 监听回车键事件，.native修饰符用于监听原生事件 -->
        <el-input
          :key="passwordType"
          ref="password"
          v-model="loginForm.password"
          :type="passwordType"
          placeholder="Password"
          name="password"
          tabindex="2"
          auto-complete="on"
          @keyup.enter.native="handleLogin"
        />
        <!-- 显示/隐藏密码按钮 -->
        <span class="show-pwd" @click="showPwd">
          <!-- 根据passwordType动态切换图标 -->
          <svg-icon :icon-class="passwordType === 'password' ? 'eye' : 'eye-open'" />
        </span>
      </el-form-item>

      <!-- 登录按钮 -->
      <!-- :loading="loading": 显示加载状态（防止重复提交） -->
      <!-- type="primary": 主按钮样式（蓝色） -->
      <!-- @click.native.prevent: .native修饰符+prevent阻止默认行为 -->
      <el-button :loading="loading" type="primary" style="width:100%;margin-bottom:30px;" @click.native.prevent="handleLogin">Login</el-button>

      <!-- 演示账号提示信息 -->
      <div class="tips">
        <span style="margin-right:20px;">[超级管理员]</span>
        <span style="margin-right:20px;">username: money</span>
        <span> password: 123</span>
      </div>
      <div class="tips">
        <span style="margin-right:20px;">[管理员]</span>
        <span style="margin-right:20px;">username: admin</span>
        <span> password: 123456</span>
      </div>
      <div class="tips">
        <span style="margin-right:20px;">[游客]</span>
        <span style="margin-right:20px;">username: guest</span>
        <span> password: 123456</span>
      </div>

    </el-form>
  </div>
</template>

<script>
export default {
  name: 'Login',  // 组件名称，用于递归组件和调试

  data() {
    return {
      /**
       * data函数返回组件的响应式数据
       * 响应式意味着当数据变化时，页面会自动更新
       */
      // 登录表单数据
      loginForm: {
        username: 'money',  // 默认用户名（方便演示）
        password: '123'     // 默认密码
      },

      // 表单验证规则
      loginRules: {
        // 用户名校验规则
        username: [
          { required: true, message: '请输入用户名', trigger: 'blur' }  // blur: 失去焦点时触发验证
        ],
        // 密码校验规则
        password: [
          { required: true, message: '请输入密码', trigger: 'blur' }
        ]
      },

      // 登录按钮加载状态
      loading: false,

      // 密码输入框类型：password（显示***）或text（显示原文）
      passwordType: 'password',

      // 登录后要重定向到的目标路径
      // 从URL查询参数中获取，如 /login?redirect=/dashboard
      redirect: undefined
    }
  },

  // watch选项用于监听数据变化
  watch: {
    // 监听$route对象，当路由变化时执行
    $route: {
      handler: function (route) {
        // 从路由查询参数中提取redirect值
        this.redirect = route.query && route.query.redirect
      },
      // immediate: true 表示在组件创建时立即执行回调
      immediate: true
    }
  },

  methods: {
    /**
     * 切换密码显示/隐藏
     *
     * 原理：通过切换input的type属性实现
     * - type="password": 显示为星号或圆点
     * - type="text": 显示原文
     */
    showPwd() {
      if (this.passwordType === 'password') {
        // 切换为显示原文
        this.passwordType = ''
      } else {
        // 切换为显示星号
        this.passwordType = 'password'
      }
      // $nextTick: 等到下次DOM更新循环结束之后执行回调
      // 这里用于确保input元素已经重新渲染后再聚焦
      this.$nextTick(() => {
        this.$refs.password.focus()
      })
    },

    /**
     * 处理登录按钮点击事件
     *
     * 流程：
     * 1. 验证表单
     * 2. 显示加载状态
     * 3. 调用Vuex的login action
     * 4. 登录成功后跳转到目标页面
     * 5. 处理错误
     */
    handleLogin() {
      // validate()是el-form组件提供的方法，用于触发表单验证
      // valid参数表示表单是否通过验证
      this.$refs.loginForm.validate(valid => {
        if (valid) {
          // 表单验证通过

          // 显示加载状态，禁用按钮，防止重复提交
          this.loading = true

          // 调用Vuex的user/login action
          // dispatch('模块名/action名', payload) 用于触发actions
          this.$store.dispatch('user/login', this.loginForm).then(() => {
            // 登录成功

            // 跳转到目标页面
            // 如果没有redirect参数，默认跳转到首页 '/'
            this.$router.push({ path: this.redirect || '/' })

            // 关闭加载状态
            this.loading = false
          }).catch(() => {
            // 登录失败，关闭加载状态
            this.loading = false
          })
        } else {
          // 表单验证失败
          console.log('error submit!!')
          return false
        }
      })
    }
  }
}
</script>

<!-- 全局样式（会影响全局） -->
<style lang="scss">
/* 修复input 背景不协调 和光标变色 */
/* Detail see https://github.com/PanJiaChen/vue-element-admin/pull/927 */

// SCSS变量定义
$bg: #283443;        // 背景色（深蓝灰）
$light_gray: #fff;   // 浅灰色文字
$cursor: #fff;       // 光标颜色

// 使用@supports检测浏览器是否支持特定CSS特性
@supports (-webkit-mask: none) and (not (cater-color: $cursor)) {
  .login-container .el-input input {
    color: $cursor;  // 设置输入文字颜色
  }
}

/* reset element-ui css - 重置Element UI样式 */
.login-container {
  .el-input {
    display: inline-block;
    height: 47px;
    width: 85%;

    input {
      background: transparent;     // 透明背景
      border: 0px;                 // 无边框
      -webkit-appearance: none;     // 去除浏览器默认样式
      border-radius: 0px;          // 无圆角
      padding: 12px 5px 12px 15px; // 内边距
      color: $light_gray;          // 文字颜色
      height: 47px;                // 高度
      caret-color: $cursor;        // 光标颜色

      // 自动填充背景处理
      &:-webkit-autofill {
        box-shadow: 0 0 0px 1000px $bg inset !important;  // 使用背景色填充
        -webkit-text-fill-color: $cursor !important;       // 文字颜色
      }
    }
  }

  .el-form-item {
    border: 1px solid rgba(255, 255, 255, 0.1);  // 半透明白色边框
    background: rgba(0, 0, 0, 0.1);              // 半透明黑色背景
    border-radius: 5px;                          // 圆角
    color: #454545;
  }
}
</style>

<!-- scoped样式（只影响当前组件） -->
<style lang="scss" scoped>
// SCSS变量定义
$bg: #2d3a4b;       // 背景色
$dark_gray: #889aa4; // 深灰色
$light_gray: #eee;   // 浅灰色

.login-container {
  min-height: 100%;   // 最小高度100%
  width: 100%;
  background-color: $bg;  // 背景色
  overflow: hidden;    // 隐藏溢出内容

  .login-form {
    position: relative;
    width: 520px;
    max-width: 100%;  // 最大宽度100%，适配移动端
    padding: 160px 35px 0;  // 内边距
    margin: 0 auto;   // 水平居中
    overflow: hidden;
  }

  .tips {
    font-size: 14px;
    color: #fff;  // 白色文字
    margin-bottom: 10px;

    span {
      &:first-of-type {
        margin-right: 16px;
      }
    }
  }

  .svg-container {
    padding: 6px 5px 6px 15px;  // 内边距
    color: $dark_gray;           // 图标颜色
    vertical-align: middle;       // 垂直居中
    width: 30px;
    display: inline-block;
  }

  .title-container {
    position: relative;

    .title {
      font-size: 26px;           // 标题字号
      color: $light_gray;         // 标题颜色
      margin: 0px auto 40px auto; // 外边距
      text-align: center;          // 居中对齐
      font-weight: bold;           // 加粗
    }
  }

  .show-pwd {
    position: absolute;  // 绝对定位
    right: 10px;         // 距右边10px
    top: 7px;            // 距顶部7px
    font-size: 16px;     // 字号
    color: $dark_gray;   // 颜色
    cursor: pointer;     // 鼠标指针
    user-select: none;   // 禁止选择
  }
}
</style>
