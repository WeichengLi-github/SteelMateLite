import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: () => import('../views/Home.vue')
  },
  {
    path: '/stock-in',
    name: 'StockIn',
    component: () => import('../views/StockIn.vue')
  },
  {
    path: '/customers',
    name: 'CustomerManagement',
    component: () => import('../views/CustomerManagement.vue')
  },
  {
    path: '/products',
    name: 'ProductManagement',
    component: () => import('../views/ProductManagement.vue')
  },
  {
    path: '/peers',
    name: 'PeerManagement',
    component: () => import('../views/PeerManagement.vue')
  },
  {
    path: '/quotes',
    name: 'QuoteList',
    component: () => import('../views/QuoteList.vue')
  },
  {
    path: '/quotes/create',
    name: 'QuoteManagement',
    component: () => import('../views/QuoteManagement.vue')
  },
  {
    path: '/quote-list', // 兼容旧路径
    redirect: '/quotes'
  },
  {
    path: '/quotes/:id',
    name: 'QuoteDetail',
    component: () => import('../views/QuoteDetail.vue')
  },
  {
    path: '/orders',
    name: 'OrderManagement',
    component: () => import('../views/OrderManagement.vue')
  },
  {
    path: '/orders/:id',
    name: 'OrderDetail',
    component: () => import('../views/OrderDetail.vue')
  },
  {
    path: '/inventory',
    name: 'InventoryBoard',
    component: () => import('../views/InventoryBoard.vue')
  },
  {
    path: '/check-tasks',
    name: 'CheckTasks',
    component: () => import('../views/CheckTasks.vue')
  },
  {
    path: '/my',
    name: 'My',
    component: () => import('../views/My.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
