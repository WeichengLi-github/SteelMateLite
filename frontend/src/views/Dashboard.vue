<template>
  <div class="dashboard">
    <van-nav-bar title="SteelMate Lite">
      <template #right>
        <van-icon name="setting-o" @click="goToAdmin" />
      </template>
    </van-nav-bar>
    
    <div class="dashboard-content">
      <!-- 今日统计卡片 -->
      <div class="stats-header">
        <div class="stat-card primary">
          <div class="stat-value">{{ stats.todayOrders }}</div>
          <div class="stat-label">今日订单</div>
        </div>
        <div class="stat-card success">
          <div class="stat-value">¥{{ formatAmount(stats.todayAmount) }}</div>
          <div class="stat-label">今日销售</div>
        </div>
      </div>

      <!-- 功能入口 -->
      <van-grid :column-num="2" :border="false" :gutter="10" class="action-grid">
        <van-grid-item @click="$router.push('/inventory/upload')">
          <template #icon>
            <div class="grid-icon" style="background: linear-gradient(135deg, #667eea, #764ba2)">
              <van-icon name="photograph" />
            </div>
          </template>
          <template #text>
            <span class="grid-text">拍照入库</span>
          </template>
        </van-grid-item>
        <van-grid-item @click="$router.push('/quote')">
          <template #icon>
            <div class="grid-icon" style="background: linear-gradient(135deg, #f093fb, #f5576c)">
              <van-icon name="balance-list-o" />
            </div>
          </template>
          <template #text>
            <span class="grid-text">开一单</span>
          </template>
        </van-grid-item>
        <van-grid-item @click="$router.push('/orders')">
          <template #icon>
            <div class="grid-icon" style="background: linear-gradient(135deg, #4facfe, #00f2fe)">
              <van-icon name="orders-o" />
            </div>
          </template>
          <template #text>
            <span class="grid-text">订单管理</span>
          </template>
        </van-grid-item>
        <van-grid-item @click="$router.push('/customers')">
          <template #icon>
            <div class="grid-icon" style="background: linear-gradient(135deg, #43e97b, #38f9d7)">
              <van-icon name="friends-o" />
            </div>
          </template>
          <template #text>
            <span class="grid-text">客户管理</span>
          </template>
        </van-grid-item>
      </van-grid>

      <!-- 快捷入口 -->
      <van-cell-group title="快捷功能" style="margin-top: 16px;">
        <van-cell title="每日行情" is-link @click="$router.push('/market-price')" icon="chart-trending-o" />
        <van-cell title="库存总览" is-link @click="$router.push('/inventory')" icon="bar-chart-o" />
        <van-cell title="同行对账" is-link @click="$router.push('/reconciliation')" icon="share-o" />
      </van-cell-group>

      <!-- 待办事项 -->
      <van-cell-group title="待办事项" style="margin-top: 16px;">
        <van-cell title="待发货订单" :value="stats.pendingOrders + '单'" is-link @click="goToOrders('shipping')" />
        <van-cell title="待收款" :value="'¥' + formatAmount(stats.pendingPayments)" is-link value-class="red-value" />
        <van-cell title="低库存预警" :value="stats.lowStockCount + '项'" is-link v-if="stats.lowStockCount > 0" value-class="orange-value" />
      </van-cell-group>

      <!-- 库存统计 -->
      <van-cell-group title="库存统计" style="margin-top: 16px;">
        <van-cell title="已锁定库存" :value="stats.lockedInventory.toFixed(2) + '吨'" value-class="orange-value" icon="lock" />
        <van-cell title="产品规格数" :value="stats.productCount + '种'" icon="apps-o" />
      </van-cell-group>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getOrders, getUnpaidOrders } from '@/api'
import request from '@/api/request'

const router = useRouter()

const stats = ref({
  todayOrders: 0,
  todayAmount: 0,
  pendingOrders: 0,
  lockedInventory: 0,
  productCount: 0,
  pendingPayments: 0,
  lowStockCount: 0
})

const formatAmount = (amount) => {
  if (amount >= 10000) {
    return (amount / 10000).toFixed(2) + '万'
  }
  return amount.toFixed(2)
}

const goToAdmin = () => {
  window.location.href = '/admin'
}

const goToOrders = (status) => {
  router.push(`/orders?status=${status}`)
}

const loadStats = async () => {
  try {
    // 获取待发货订单数
    const shippingOrders = await getOrders({ status: 'shipping' })
    stats.value.pendingOrders = shippingOrders.total || (shippingOrders.data?.length || 0)
    
    // 获取今日订单
    const today = new Date().toISOString().split('T')[0]
    const todayOrders = await getOrders({ page: 1, size: 100 })
    if (todayOrders.data) {
      const todayData = todayOrders.data.filter(o => 
        o.created_at && o.created_at.startsWith(today)
      )
      stats.value.todayOrders = todayData.length
      stats.value.todayAmount = todayData.reduce((sum, o) => sum + (o.total_amount || 0), 0)
    }
    
    // 获取未收款金额
    try {
      const unpaidData = await getUnpaidOrders()
      if (Array.isArray(unpaidData)) {
        stats.value.pendingPayments = unpaidData.reduce((sum, o) => sum + (o.unpaid_amount || 0), 0)
      }
    } catch (e) {
      console.warn('未收款数据加载失败')
    }
    
    // 获取库存汇总
    try {
      const inventoryRes = await request.get('/inventory/list')
      if (inventoryRes) {
        stats.value.lockedInventory = inventoryRes.total_locked || 0
        // 统计产品规格数
        const batches = inventoryRes.batches || []
        const uniqueProducts = new Set(batches.map(b => b.product_id))
        stats.value.productCount = uniqueProducts.size
      }
    } catch (e) {
      console.warn('库存数据加载失败')
    }
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

onMounted(() => {
  loadStats()
})
</script>

<style scoped>
.dashboard {
  min-height: 100vh;
  background: #f5f5f5;
}

.dashboard-content {
  padding: 16px;
}

.stats-header {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.stat-card {
  flex: 1;
  padding: 20px;
  border-radius: 12px;
  color: white;
  text-align: center;
}

.stat-card.primary {
  background: linear-gradient(135deg, #667eea, #764ba2);
}

.stat-card.success {
  background: linear-gradient(135deg, #11998e, #38ef7d);
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 12px;
  opacity: 0.9;
}

.action-grid {
  background: white;
  border-radius: 12px;
  padding: 12px;
}

.grid-icon {
  width: 50px;
  height: 50px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 24px;
  margin-bottom: 8px;
}

.grid-text {
  font-size: 14px;
  color: #333;
}

:deep(.red-value) {
  color: #ee0a24 !important;
  font-weight: bold;
}

:deep(.orange-value) {
  color: #ff976a !important;
  font-weight: bold;
}
</style>
