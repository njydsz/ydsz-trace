<template>
  <div class="login-wrap">
    <!-- 左：品牌区 -->
    <aside class="login-side" data-testid="login-brand">
      <div class="side-logo flex items-center justify-center">
        <el-icon :size="24"><Monitor /></el-icon>
      </div>
      <h1 class="side-title" data-testid="login-brand-title">Ydsz Trace</h1>
      <p class="side-sub" data-testid="login-brand-subtitle">AI 驱动的日志排障定位平台</p>
      <ul class="side-feats">
        <li v-for="feat in features" :key="feat">
          <el-icon :size="15"><CircleCheck /></el-icon>
          <span>{{ feat }}</span>
        </li>
      </ul>
      <p class="side-note">私有化部署 · 数据不出内网 · 单机即可运行</p>
    </aside>

    <!-- 右：表单区 -->
    <main class="login-main">
      <div class="login-card">
        <h2 class="card-title">欢迎回来</h2>
        <p class="card-sub">登录控制台，继续你的日志分析工作</p>

        <el-form :model="form" label-position="top" @submit.prevent="onSubmit" class="login-form" data-testid="login-form">
          <el-form-item>
            <template #label><span class="form-label">用户名</span></template>
            <el-input
              v-model="form.username"
              size="large"
              placeholder="请输入管理员用户名"
              :prefix-icon="User"
              class="login-input"
              data-testid="login-username"
            />
          </el-form-item>
          <el-form-item>
            <template #label><span class="form-label">密码</span></template>
            <el-input
              v-model="form.password"
              type="password"
              size="large"
              show-password
              placeholder="请输入密码"
              :prefix-icon="Lock"
              @keyup.enter="onSubmit"
              class="login-input"
              data-testid="login-password"
            />
          </el-form-item>

          <el-button
            type="primary"
            size="large"
            class="login-btn w-full"
            :loading="loading"
            data-testid="login-submit"
            @click="onSubmit"
          >
            登&nbsp;&nbsp;录
          </el-button>
        </el-form>

        <div class="login-footer">
          <p class="footer-tip">账号由平台管理员开通；忘记密码请联系管理员重置。</p>
          <p class="footer-ver">Ydsz Trace v2.0</p>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup>
/**
 * 登录页 V2「暖阳工作台」— 左右分屏。
 *
 * 左侧深色品牌区（Logo + 定位 + 卖点），右侧浅灰底 + 白色表单卡。
 * 登录成功后写 token，按 router query redirect 回跳。
 */
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { User, Lock, Monitor, CircleCheck } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { login } from '@/api/auth'
import { useAuth } from '@/store/auth'

const form = ref({ username: '', password: '' })
const loading = ref(false)
const auth = useAuth()
const route = useRoute()
const router = useRouter()

const features = [
  '自然语言检索，跨节点秒级定位',
  '链路追踪与异常时间线自动归因',
  '本地嵌入模型，排障全程不出内网',
]

async function onSubmit() {
  if (!form.value.username || !form.value.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const { data } = await login(form.value.username, form.value.password)
    if (data && data.code === 0) {
      auth.setUser(data.data?.username || form.value.username)
      // 设置用户角色（与后端 session 对齐）
      if (data.data?.role) {
        auth.setRole(data.data.role)
      }
      ElMessage.success(data.msg || '登录成功')
      router.push(route.query.redirect || '/conversation')
    } else {
      ElMessage.error(data?.msg || '登录失败')
    }
  } catch {
    ElMessage.error('登录请求失败，请确认服务端已启动且可访问')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-wrap {
  display: flex;
  min-height: 100vh;
  background: var(--bg);
}

/* ===== 左：品牌区 ===== */
.login-side {
  width: 360px;
  flex: none;
  background: var(--ink);
  color: #fff;
  padding: 44px 36px;
  display: flex;
  flex-direction: column;
}
.side-logo {
  width: 48px;
  height: 48px;
  border-radius: 13px;
  background: linear-gradient(140deg, var(--brand-500) 0%, var(--brand-700) 100%);
  box-shadow: 0 6px 16px rgba(232, 69, 44, 0.35);
}
.side-title {
  margin: 20px 0 0;
  font-size: 24px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: #fff;
}
.side-sub {
  margin: 8px 0 0;
  font-size: var(--fs-base);
  color: #98a2b3;
  line-height: 1.5;
}
.side-feats {
  list-style: none;
  margin: 36px 0 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.side-feats li {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: var(--fs-base);
  color: #e4e7ec;
}
.side-feats .el-icon {
  color: var(--brand-400);
  flex-shrink: 0;
}
.side-note {
  margin-top: auto;
  padding-top: 24px;
  font-size: var(--fs-sm);
  color: #667085;
  line-height: 1.6;
}

/* ===== 右：表单区 ===== */
.login-main {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px 24px;
  min-width: 0;
}
.login-card {
  width: 100%;
  max-width: 420px;
  background: #fff;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow-card);
  padding: 36px 34px 30px;
}
.card-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: var(--ink);
  letter-spacing: -0.2px;
}
.card-sub {
  margin: 6px 0 0;
  font-size: var(--fs-sm);
  color: var(--muted);
}

/* ===== 表单 ===== */
.login-form {
  margin-top: 24px;
}
.login-form :deep(.el-form-item__label) {
  padding-bottom: 4px;
}
.form-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--ink-2);
}
.login-input :deep(.el-input__wrapper) {
  border-radius: var(--radius-sm) !important;
  padding: 4px 14px !important;
}

/* ===== 按钮 ===== */
.login-btn {
  height: 44px !important;
  border-radius: var(--radius-sm) !important;
  font-size: 15px !important;
  font-weight: 600 !important;
  letter-spacing: 0.08em;
  margin-top: 8px;
}

/* ===== 底部 ===== */
.login-footer {
  margin-top: 22px;
  text-align: center;
}
.footer-tip {
  font-size: var(--fs-sm);
  color: var(--faint);
  margin: 0;
  line-height: 1.6;
}
.footer-ver {
  font-size: var(--fs-xs);
  color: var(--gray-300);
  margin: 8px 0 0;
  font-family: var(--mono);
}

/* ===== 窄屏：品牌区折叠为顶部横条 ===== */
@media (max-width: 900px) {
  .login-wrap {
    flex-direction: column;
  }
  .login-side {
    width: 100%;
    padding: 20px 24px;
    flex-direction: row;
    align-items: center;
    gap: 14px;
  }
  .side-logo {
    width: 38px;
    height: 38px;
    border-radius: 10px;
  }
  .side-title {
    margin: 0;
    font-size: 18px;
  }
  .side-sub,
  .side-feats,
  .side-note {
    display: none;
  }
  .login-main {
    padding: 24px 16px;
  }
  .login-card {
    padding: 28px 24px 24px;
  }
}
</style>
