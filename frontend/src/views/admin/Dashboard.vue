<template>
  <div class="dashboard">
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card class="stat-card stat-orders" shadow="hover">
          <div class="stat-icon">📋</div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.totalOrders }}</div>
            <div class="stat-label">总订单数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card stat-customers" shadow="hover">
          <div class="stat-icon">👥</div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.totalCustomers }}</div>
            <div class="stat-label">客户总数</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card stat-revenue" shadow="hover">
          <div class="stat-icon">💰</div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(stats.totalRevenue) }}</div>
            <div class="stat-label">总销售额</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card stat-unpaid" shadow="hover">
          <div class="stat-icon">⚠️</div>
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(stats.totalUnpaid) }}</div>
            <div class="stat-label">待收款</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>最近订单</span>
          </template>
          <el-table :data="recentOrders" size="small">
            <el-table-column prop="order_no" label="订单号" />
            <el-table-column label="客户">
              <template #default="scope">
                {{ scope.row.customer?.company_name || '-' }}
              </template>
            </el-table-column>
            <el-table-column prop="total_amount" label="金额">
              <template #default="scope">
                ¥{{ scope.row.total_amount?.toFixed(2) }}
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态">
              <template #default="scope">
                <el-tag size="small" :type="statusType(scope.row.status)">
                  {{ statusText(scope.row.status) }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>快捷操作</span>
          </template>
          <div class="quick-actions">
            <el-button type="primary" size="large" @click="$router.push('/admin/orders')">
              📋 订单管理
            </el-button>
            <el-button type="success" size="large" @click="$router.push('/admin/customers')">
              👥 客户管理
            </el-button>
            <el-button type="warning" size="large" @click="$router.push('/admin/inventory')">
              📦 库存汇总
            </el-button>
            <el-button type="danger" size="large" @click="$router.push('/admin/finance')">
              💰 财务管理
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getOrders, getCustomers, getUnpaidOrders } from '@/api'

const stats = reactive({
  totalOrders: 0,
  totalCustomers: 0,
  totalRevenue: 0,
  totalUnpaid: 0
})

const recentOrders = ref([])

const statusMap = {
  pending: { text: '待处理', type: 'info' },
  locked: { text: '已锁货', type: 'warning' },
  shipping: { text: '发货中', type: 'primary' },
  completed: { text: '已完成', type: 'success' },
  cancelled: { text: '已取消', type: 'danger' }
}

const statusText = (status) => statusMap[status]?.text || status
const statusType = (status) => statusMap[status]?.type || 'info'

const formatMoney = (value) => {
  if (!value) return '0'
  if (value >= 10000) {
    return (value / 10000).toFixed(1) + '万'
  }
  return value.toFixed(0)
}

const loadStats = async () => {
  try {
    // 获取订单统计
    const ordersResult = await getOrders({ page: 1, size: 100 })
    stats.totalOrders = ordersResult.total || ordersResult.data?.length || 0
    stats.totalRevenue = (ordersResult.data || []).reduce((sum, o) => sum + (o.total_amount || 0), 0)
    recentOrders.value = (ordersResult.data || []).slice(0, 5)
    
    // 获取客户统计
    const customers = await getCustomers()
    stats.totalCustomers = customers?.length || 0
    
    // 获取未收款统计
    const unpaid = await getUnpaidOrders()
    stats.totalUnpaid = (unpaid || []).reduce((sum, o) => sum + (o.unpaid_amount || 0), 0)
  } catch (error) {
    console.error('加载统计数据失败', error)
  }
}

onMounted(() => {
  loadStats()
})
</script>

<style scoped>
.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
}

.stat-icon {
  font-size: 40px;
  margin-right: 20px;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
}

.stat-label {
  color: #666;
  margin-top: 5px;
}

.stat-orders .stat-value { color: #409eff; }
.stat-customers .stat-value { color: #67c23a; }
.stat-revenue .stat-value { color: #e6a23c; }
.stat-unpaid .stat-value { color: #f56c6c; }

.quick-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 15px;
}

.quick-actions .el-button {
  height: 60px;
}
</style>
