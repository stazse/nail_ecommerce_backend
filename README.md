# 优优我思 Nail Ecommerce

美甲电商平台，支持商品浏览、购物车、下单、后台管理等完整电商功能。

## 技术栈

| 层级 | 技术 |
|------|------|
| **后端** | Go 1.26, Gin, GORM, SQLite, JWT |
| **前端** | Vue 3, Vite, Element Plus, Pinia, Vue Router, Axios |
| **数据库** | SQLite (开发环境) |

## 项目结构

```
nail_ecommerce_backend/
├── server/                         # Go 后端
│   ├── main.go                     # 入口：路由注册、中间件、启动服务器
│   ├── config/config.go            # 配置管理（环境变量 + 默认值）
│   ├── database/
│   │   ├── connection.go           # 数据库初始化、自动迁移、管理员种子
│   │   └── models/                 # GORM 数据模型
│   │       ├── user.go             # 用户模型
│   │       ├── product.go          # 商品模型
│   │       ├── order.go            # 订单 + 订单项模型
│   │       └── cart.go             # 购物车模型
│   ├── api/
│   │   ├── response/response.go    # 统一响应格式 {code, msg, data}
│   │   ├── user/user.go            # 用户注册/登录
│   │   ├── product/product.go      # 商品 CRUD + 搜索
│   │   ├── cart/cart.go            # 购物车 CRUD
│   │   └── order/order.go          # 订单创建/查询/取消
│   └── middleware/auth.go          # JWT 认证 + 管理员权限中间件
├── web/                            # Vue 3 前端
│   ├── src/
│   │   ├── main.js                 # Vue 应用入口
│   │   ├── App.vue                 # 根组件（布局切换 + 全局样式）
│   │   ├── router/index.js         # 路由配置 + 导航守卫
│   │   ├── api/                    # API 封装（axios）
│   │   │   ├── user.js, product.js, cart.js, order.js
│   │   ├── store/models/           # Pinia 状态管理
│   │   │   ├── user.js, cart.js
│   │   ├── utils/request.js        # Axios 实例 + JWT 拦截器
│   │   ├── views/                  # 页面组件
│   │   │   ├── ProductList.vue     # 商品列表（首页）
│   │   │   ├── Login.vue, Register.vue, AdminLogin.vue
│   │   │   ├── Cart.vue, Checkout.vue, Orders.vue, Profile.vue
│   │   │   └── Admin.vue           # 后台管理面板
│   │   └── components/             # 复用组件
│   │       ├── AppLayout.vue       # 公共页面布局（导航栏 + 页脚）
│   │       ├── AddUserModal.vue, EditUserModal.vue
│   │       ├── DeleteConfirmModal.vue, AddProductModal.vue
│   └── vite.config.js
└── README.md
```

## 快速开始

### 前置要求

- Go 1.26.2（以 `server/go.mod` 为准）
- Node.js 18+

### 1. 启动后端

```bash
cd server
go run .
# 服务器启动在 http://localhost:8080
```

### 2. 启动前端（开发模式）

```bash
cd web
npm install
npm run dev
# 开发服务器启动在 http://localhost:3000
# API 请求自动代理到 localhost:8080
```

### 3. 访问

| 页面 | 地址 |
|------|------|
| 商品首页 | http://localhost:3000 |
| 用户登录 | http://localhost:3000/login |
| 用户注册 | http://localhost:3000/register |
| 管理员登录 | http://localhost:3000/admin/login |

**默认管理员账号**: `admin` / `123456`

默认账号仅用于本地开发。生产环境必须设置 `APP_ENV=production`、`JWT_SECRET` 和强密码
`ADMIN_PASSWORD`，否则后端会拒绝启动。完整配置项见 `.env.example`（Go 程序读取系统环境变量，
不会自动加载该文件）。

### 生产构建

```bash
cd web && npm run build
cd ../server && go run .
# 访问 http://localhost:8080 即可（后端同时 serve 前端静态文件）
```

## API 文档

### 公开接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/user/register` | 用户注册 |
| POST | `/api/user/login` | 用户登录（返回 JWT） |
| GET | `/api/product` | 商品列表（支持 `?page=&size=&status=`） |
| GET | `/api/product/search` | 搜索商品（`?keyword=xxx`） |
| GET | `/api/product/:id` | 获取上架商品详情 |

### 用户接口（需认证 Bearer Token）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/cart` | 获取购物车 |
| POST | `/api/cart` | 添加到购物车 |
| PUT | `/api/cart/:id` | 更新购物车数量 |
| DELETE | `/api/cart/:id` | 移除购物车项 |
| DELETE | `/api/cart` | 清空购物车 |
| POST | `/api/order` | 创建订单 |
| GET | `/api/order` | 我的订单列表 |
| GET | `/api/order/:id` | 订单详情 |
| PUT | `/api/order/:id/cancel` | 取消订单 |

### 管理员接口（需 Admin 角色）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/admin/dashboard` | 仪表盘统计 |
| GET | `/api/admin/users` | 用户列表（支持分页、搜索） |
| POST | `/api/admin/users` | 新增用户 |
| PUT | `/api/admin/users` | 更新用户 |
| DELETE | `/api/admin/users/:id` | 删除用户 |
| POST | `/api/admin/users/:id/reset-password` | 重置用户密码 |
| POST | `/api/admin/users/enable` | 启用/禁用用户 |
| POST | `/api/admin/users/role` | 设置用户角色 |
| POST | `/api/admin/products` | 新增商品（支持图片上传） |
| GET | `/api/admin/products` | 后台商品列表（支持分页和状态筛选） |
| PUT | `/api/admin/products` | 更新商品 |
| DELETE | `/api/admin/products/:id` | 删除商品 |
| POST | `/api/admin/products/:id/status` | 上下架商品 |
| GET | `/api/admin/orders` | 所有订单 |
| GET | `/api/admin/orders/:id` | 后台订单详情 |
| PUT | `/api/admin/orders/:id/status` | 更新订单状态（发货、完成或取消） |

### 统一响应格式

```json
{
  "code": 0,
  "msg": "success",
  "data": { ... }
}
```

`code: 0` 表示成功，非 0 表示错误。401 表示未认证，403 表示无权限。

## 功能特性

- 商品浏览与搜索
- 用户注册/登录（JWT 认证）
- 购物车管理
- 订单创建与跟踪
- 管理员后台（仪表盘、用户管理、商品管理、订单管理）
- 后台经营分析（销售趋势、订单状态、热销商品、库存预警）
- 商品图片上传
- 响应式布局
- 前后端分离架构
- 生产模式下后端 serve 前端静态文件
