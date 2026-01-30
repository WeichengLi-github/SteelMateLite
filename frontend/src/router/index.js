import { createRouter, createWebHistory } from 'vue-router'

const routes = [
    {
        path: '/',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { title: '工作台' }
    },
    {
        path: '/inventory',
        name: 'Inventory',
        component: () => import('@/views/Inventory.vue'),
        meta: { title: '视觉库存' }
    },
    {
        path: '/inventory/upload',
        name: 'InventoryUpload',
        component: () => import('@/views/InventoryUpload.vue'),
        meta: { title: '拍照入库' }
    },
    {
        path: '/quote',
        name: 'Quote',
        component: () => import('@/views/Quote.vue'),
        meta: { title: '超级报价' }
    },
    {
        path: '/orders',
        name: 'Orders',
        component: () => import('@/views/Orders.vue'),
        meta: { title: '订单管理' }
    },
    {
        path: '/orders/:id',
        name: 'OrderDetail',
        component: () => import('@/views/OrderDetail.vue'),
        meta: { title: '订单详情' }
    },
    {
        path: '/customers',
        name: 'Customers',
        component: () => import('@/views/Customers.vue'),
        meta: { title: '客户管理' }
    },
    {
        path: '/customers/create',
        name: 'CustomerCreate',
        component: () => import('@/views/CustomerCreate.vue'),
        meta: { title: '新建客户' }
    },
    {
        path: '/reconciliation',
        name: 'Reconciliation',
        component: () => import('@/views/Reconciliation.vue'),
        meta: { title: '同行对账' }
    },
    {
        path: '/market-price',
        name: 'MarketPrice',
        component: () => import('@/views/MarketPrice.vue'),
        meta: { title: '每日行情' }
    },
    {
        path: '/products',
        name: 'ProductManagement',
        component: () => import('@/views/ProductManagement.vue'),
        meta: { title: '产品管理' }
    },
    // PC端管理后台
    {
        path: '/admin',
        component: () => import('@/views/admin/AdminLayout.vue'),
        children: [
            {
                path: '',
                redirect: '/admin/dashboard'
            },
            {
                path: 'dashboard',
                name: 'AdminDashboard',
                component: () => import('@/views/admin/Dashboard.vue'),
                meta: { title: '管理后台 - 数据概览' }
            },
            {
                path: 'orders',
                name: 'AdminOrders',
                component: () => import('@/views/admin/OrdersManagement.vue'),
                meta: { title: '管理后台 - 订单管理' }
            },
            {
                path: 'customers',
                name: 'AdminCustomers',
                component: () => import('@/views/admin/CustomersManagement.vue'),
                meta: { title: '管理后台 - 客户管理' }
            },
            {
                path: 'inventory',
                name: 'AdminInventory',
                component: () => import('@/views/admin/InventorySummary.vue'),
                meta: { title: '管理后台 - 库存汇总' }
            },
            {
                path: 'finance',
                name: 'AdminFinance',
                component: () => import('@/views/admin/FinanceManagement.vue'),
                meta: { title: '管理后台 - 财务管理' }
            }
        ]
    }
]

const router = createRouter({
    history: createWebHistory(),
    routes
})

router.beforeEach((to, from, next) => {
    document.title = to.meta.title || 'SteelMate Lite'
    next()
})

export default router
