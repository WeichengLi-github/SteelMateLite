<template>
  <div class="order-management">
    <van-nav-bar title="订单管理" left-arrow @click-left="onClickLeft" />

    <!-- 头部统计 -->
    <div class="header-card">
      <div class="metrics">
        <div class="metric-item">
          <div class="label">{{ activeTab === 'LOCKED' ? '待发货订单' : '已发货订单' }}</div>
          <div class="value">{{ orders.length }}</div>
        </div>
        <div class="divider"></div>
        <div class="metric-item">
          <div class="label">总金额 (元)</div>
          <div class="value">¥ {{ formatMoney(totalAmount) }}</div>
        </div>
      </div>
    </div>

    <van-tabs v-model:active="activeTab" @change="onTabChange" sticky offset-top="0">
      <van-tab title="待发货" name="LOCKED">
        <div class="list-container">
          <div v-for="order in orders" :key="order.id" class="card-item" @click="router.push(`/orders/${order.id}`)">
            <div class="card-header">
              <span class="card-title">{{ order.customerName || '未命名客户' }}</span>
              <span class="card-status status-pending">待发货</span>
            </div>
            <div class="card-body">
              <div class="info-row">
                <span class="label">订单号:</span>
                <span class="val">{{ order.orderNo }}</span>
              </div>
              <div class="info-row">
                <span class="label">创建时间:</span>
                <span class="val">{{ formatDate(order.createdAt) }}</span>
              </div>
              <div class="info-row highlight">
                <span class="label">订单金额:</span>
                <span class="val price">¥ {{ formatMoney(order.totalAmount) }}</span>
              </div>
            </div>
            <div class="card-footer" @click.stop>
              <div class="btn-group">
                <van-button size="small" type="primary" plain @click="handleContract(order)">导出合同</van-button>
                <van-button size="small" type="primary" class="main-action" @click="handleShip(order.id)">确认发货</van-button>
              </div>
            </div>
          </div>
        </div>
      </van-tab>
      <van-tab title="已发货" name="SHIPPED">
        <div class="list-container">
          <div v-for="order in orders" :key="order.id" class="card-item" @click="router.push(`/orders/${order.id}`)">
            <div class="card-header">
              <span class="card-title">{{ order.customerName }}</span>
              <span class="card-status status-shipped">已发货</span>
            </div>
            <div class="card-body">
              <div class="info-row">
                <span class="label">订单号:</span>
                <span class="val">{{ order.orderNo }}</span>
              </div>
              <div class="info-row">
                <span class="label">发货时间:</span>
                <span class="val">{{ formatDate(order.updatedAt) }}</span>
              </div>
              <div class="info-row highlight">
                <span class="label">订单金额:</span>
                <span class="val price">¥ {{ formatMoney(order.totalAmount) }}</span>
              </div>
            </div>
            <div class="card-footer" @click.stop>
              <van-button size="small" type="primary" plain block @click="handleContract(order)">查看合同</van-button>
            </div>
          </div>
        </div>
      </van-tab>
    </van-tabs>

    <van-empty v-if="orders.length === 0 && !loading" description="暂无订单" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { showSuccessToast, showFailToast, showConfirmDialog } from 'vant'
import { getOrderList, confirmShipment, getOrderContract } from '../api/order'

const router = useRouter()
const onClickLeft = () => history.back()
const activeTab = ref('LOCKED')
const orders = ref([])
const loading = ref(false)

const onTabChange = () => {
  onLoad()
}

const onLoad = async () => {
  loading.value = true
  try {
    const list = await getOrderList({ status: activeTab.value })
    orders.value = list
  } catch (e) {
    console.error(e)
    showFailToast('加载失败')
  } finally {
    loading.value = false
  }
}

const totalAmount = computed(() => {
  return orders.value.reduce((sum, o) => sum + (o.totalAmount || 0), 0)
})

const formatMoney = (val) => {
  if (!val) return '0.00'
  return Number(val).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return dateStr.substring(0, 16).replace('T', ' ')
}

onMounted(() => {
  onLoad()
})

const handleShip = async (id) => {
  await showConfirmDialog({
    title: '确认发货',
    message: '确认司机已点齐货物并拉走吗？发货后将正式扣减库存。'
  })
  
  try {
    await confirmShipment(id)
    showSuccessToast('发货成功，已生成理货任务')
    onLoad()
  } catch (e) {
    console.error(e)
  }
}

const handleContract = async (order) => {
  showSuccessToast('正在生成销售合同 PDF...')
  try {
    const res = await getOrderContract(order.id)
    if (res && res.url) {
      window.open(res.url, '_blank')
    }
  } catch (e) {
    console.error(e)
    showFailToast('生成失败')
  }
}
</script>

<style scoped>
.order-management {
  padding-bottom: 20px;
  background-color: #f7f8fa;
  min-height: 100vh;
}

.header-card {
  background: linear-gradient(135deg, #1989fa, #0056b3);
  color: #fff;
  padding: 20px;
  margin-bottom: 10px;
}

.metrics {
  display: flex;
  justify-content: space-around;
  align-items: center;
}

.metric-item {
  text-align: center;
}

.metric-item .label {
  font-size: 12px;
  opacity: 0.8;
  margin-bottom: 5px;
}

.metric-item .value {
  font-size: 20px;
  font-weight: bold;
}

.divider {
  width: 1px;
  height: 30px;
  background-color: rgba(255, 255, 255, 0.3);
}

.list-container {
  padding: 10px;
}

.card-item {
  background: #fff;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}

.card-title {
  font-weight: bold;
  font-size: 16px;
  color: #333;
}

.card-status {
  font-size: 12px;
  padding: 2px 6px;
  border-radius: 4px;
}

.status-pending { background: #fff8e1; color: #ff9800; }
.status-shipped { background: #f0f9eb; color: #07c160; }

.info-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 14px;
  color: #666;
}

.info-row.highlight {
  margin-top: 10px;
  padding-top: 6px;
  border-top: 1px dashed #eee;
}

.price {
  color: #ee0a24;
  font-weight: bold;
  font-size: 16px;
}

.card-footer {
  margin-top: 15px;
}

.btn-group {
  display: flex;
  justify-content: space-between;
  gap: 10px;
}

.btn-group .van-button {
  flex: 1;
}

.main-action {
  box-shadow: 0 2px 6px rgba(25, 137, 250, 0.3);
}
</style>
