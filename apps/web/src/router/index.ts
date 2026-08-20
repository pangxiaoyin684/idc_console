import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/login/index.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('../views/dashboard/index.vue'),
    meta: { requiresAuth: true }
  },
  // 算力与实例
  {
    path: '/instances',
    name: 'Instances',
    component: () => import('../views/instance/index.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/instances/create',
    name: 'InstanceCreate',
    component: () => import('../views/instance/create.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/instances/:vmid',
    name: 'InstanceDetails',
    component: () => import('../views/instance/details.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/recycle',
    name: 'Recycle',
    component: () => import('../views/instance/recycle.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/packages',
    name: 'Packages',
    component: () => import('../views/instance/packages.vue'),
    meta: { requiresAuth: true }
  },
  // 基础设施
  {
    path: '/nodes',
    name: 'Nodes',
    component: () => import('../views/node/index.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/nodes/:id',
    name: 'NodeDetails',
    component: () => import('../views/node/details.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/areas',
    name: 'Areas',
    component: () => import('../views/node/areas.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/node-groups',
    name: 'NodeGroups',
    component: () => import('../views/node/groups.vue'),
    meta: { requiresAuth: true }
  },
  // 网络与 IPAM (支持二级详情页)
  {
    path: '/ipam',
    name: 'IPAM',
    component: () => import('../views/ipam/index.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/ipam/subnets/:id',
    name: 'SubnetDetail',
    component: () => import('../views/ipam/subnet_detail.vue'),
    meta: { requiresAuth: true }
  },
  // 镜像与安全
  {
    path: '/iso',
    name: 'ISO',
    component: () => import('../views/iso/index.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/security',
    name: 'Security',
    component: () => import('../views/security/index.vue'),
    meta: { requiresAuth: true }
  },
  // 运维与系统
  {
    path: '/logs',
    name: 'Logs',
    component: () => import('../views/logs/index.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/users',
    name: 'Users',
    component: () => import('../views/users/index.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/system',
    name: 'System',
    component: () => import('../views/system/index.vue'),
    meta: { requiresAuth: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  if (to.meta.requiresAuth && !token) {
    next('/login')
  } else {
    next()
  }
})

export default router
