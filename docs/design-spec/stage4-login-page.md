# Stage 4 · 登录页规格

> 已实施（2026-12-21）。落地：`logv/src/views/Login.vue`、`logv/src/router/index.js`（路由守卫）。
> 布局独立于控制台外壳（无侧栏 / 顶栏 / 底部导航）；`data-testid` 契约：`login-brand` / `login-brand-title` / `login-brand-subtitle` / `login-form` / `login-username` / `login-password` / `login-submit`。

## 1. 宽屏（≥900px）左右分屏

```
.login-wrap (flex, min-height 100vh, 底 --bg)
├── .login-side  360px  深色品牌区(--ink 底)
│   ├ .side-logo      48px 圆角 13，暖红渐变(140° brand-500→700) + 柔光阴影
│   ├ .side-title     24/700 白
│   ├ .side-sub       13.5 #98A2B3
│   ├ .side-feats     3 条卖点（CircleCheck --brand-400 + 13.5 #E4E7EC）
│   └ .side-note      margin-top:auto，12 #667085「私有化部署 · 数据不出内网 · 单机即可运行」
└── .login-main  居中（padding 32/24）
    └ .login-card  白卡 max-width 420 · 1px --line · 14px 圆角 · --shadow-card · padding 36/34/30
        ├ .card-title  20/700 「欢迎回来」
        ├ .card-sub    12 --muted
        ├ form         label 13/600 ink-2；输入高 42(EP large)、10px 圆角
        │               错误态 EP 默认；登录按钮 44 高、600、字距 .08em、primary
        └ .login-footer 提示 12 faint + 版本号 11.5 mono #D0D5DD「Ydsz Trace v2.0」
```

## 2. 窄屏（<900px）折叠为顶部横条

- `.login-wrap` 改纵向；`.login-side` 变通栏横条（padding 20/24，Logo 38 + 标题 18），隐藏副标题 / 卖点 / 声明。
- 表单卡 padding 收至 28/24；`.main` padding 24/16。
- **底部 MobileNav 不出现**（App.vue：`showTabBar = route.path !== '/login'`）。

## 3. 状态

| 状态 | 表现 |
|---|---|
| 空表单提交 | ElMessage warning「请输入用户名和密码」 |
| 请求中 | 按钮 loading（禁止重复提交） |
| 成功 | ElMessage success；写入用户/角色 → 跳 `redirect` 或 `/conversation` |
| 失败 | ElMessage error（网络失败给出「确认服务端已启动」提示） |
| 会话失效 | http 拦截器清态并回 `/login?redirect=…` |

## 4. 验收清单

- [ ] 宽屏：左 360px 深色品牌区 + 右侧白卡，居中不拉伸。
- [ ] 窄屏：顶部横条 + 卡片，无横向滚动、无底部导航。
- [ ] 登录成功跳转默认首页；失败提示友好。
- [ ] `data-testid` 与既有测试一致。
