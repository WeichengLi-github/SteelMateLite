<template>
  <div class="home">
    <!-- 顶部数据卡片 -->
    <div class="header-card">
      <div class="brand">SteelMate Plus</div>
      <div class="metrics">
        <div class="metric-item">
          <div class="label">库存总重 (吨)</div>
          <div class="value">{{ summary.totalWeight || '0.000' }}</div>
        </div>
        <div class="divider"></div>
        <div class="metric-item">
          <div class="label">库存总值 (元)</div>
          <div class="value">¥ {{ formatMoney(summary.totalValue) }}</div>
        </div>
      </div>
    </div>

    <!-- 快捷功能 -->
    <van-cell-group inset title="常用功能" style="margin-top: 15px;">
      <van-grid :column-num="3" clickable>
        <van-grid-item icon="gold-coin-o" text="报价管理" to="/quotes" />
        <van-grid-item icon="logistics" text="入库单" to="/stock-in" />
        <van-grid-item icon="orders-o" text="订单管理" to="/orders" />
        <van-grid-item icon="photo-o" text="库房相册" to="/inventory" />
        <van-grid-item icon="todo-list-o" text="理货任务" to="/check-tasks" />
        <van-grid-item icon="friends-o" text="客户管理" to="/customers" />
        <van-grid-item icon="bag-o" text="产品管理" to="/products" />
        <van-grid-item icon="cluster-o" text="同行管理" to="/peers" />
      </van-grid>
    </van-cell-group>

    <!-- 最近动态 -->
    <van-cell-group inset title="最近入库" style="margin-top: 15px;">
      <van-list>
        <van-cell v-for="batch in recentBatches" :key="batch.id" 
          :title="batch.batchNo" 
          :value="batch.currentWeight + ' 吨'" 
          :label="formatTime(batch.createdAt)"
        />
      </van-list>
    </van-cell-group>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getStockSummary, getBatches } from '../api/stock'

const summary = ref({})
const recentBatches = ref([])

onMounted(async () => {
  loadData()
})

const loadData = async () => {
  try {
    const res = await getStockSummary()
    summary.value = res
    
    const batches = await getBatches()
    recentBatches.value = batches.slice(0, 3)
  } catch (e) {
    console.error(e)
  }
}

const formatMoney = (val) => {
  if (!val) return '0.00'
  return Number(val).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

const formatTime = (timeStr) => {
  if (!timeStr) return ''
  return timeStr.replace('T', ' ').substring(0, 16)
}
</script>

<style scoped>
.home {
  padding-bottom: 20px;
  background-color: #f7f8fa;
  min-height: 100vh;
}

.header-card {
  background: linear-gradient(135deg, #1989fa, #0056b3);
  color: #fff;
  padding: 24px 20px;
  margin: 15px; /* Add margin */
  border-radius: 12px; /* All corners rounded */
  box-shadow: 0 4px 12px rgba(25, 137, 250, 0.3);
}

.brand {
  font-size: 20px;
  font-weight: bold;
  margin-bottom: 20px;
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
  font-size: 24px;
  font-weight: bold;
}

.divider {
  width: 1px;
  height: 40px;
  background-color: rgba(255, 255, 255, 0.3);
}
</style>
