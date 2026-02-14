<template>
  <div class="quote-list">
    <van-nav-bar title="报价记录" left-arrow @click-left="onClickLeft" />

    <!-- 头部统计 -->
    <div class="header-card">
      <div class="metrics">
        <div class="metric-item">
          <div class="label">报价单总数</div>
          <div class="value">{{ quotes.length }}</div>
        </div>
        <div class="divider"></div>
        <div class="metric-item">
          <div class="label">总金额 (元)</div>
          <div class="value">¥ {{ formatMoney(totalAmount) }}</div>
        </div>
      </div>
    </div>

    <van-tabs v-model:active="activeTab" @change="onTabChange" sticky offset-top="0">
      <van-tab title="待转订单" name="DRAFT">
        <div class="list-container">
          <div v-for="quote in quotes" :key="quote.id" class="card-item" @click="router.push(`/quotes/${quote.id}`)">
            <div class="card-header">
              <span class="card-title">{{ quote.customerName || '未命名客户' }}</span>
              <span class="card-status status-draft">待处理</span>
            </div>
            <div class="card-body">
              <div class="info-row">
                <span class="label">报价单号:</span>
                <span class="val">{{ quote.quoteNo }}</span>
              </div>
              <div class="info-row">
                <span class="label">创建时间:</span>
                <span class="val">{{ formatDate(quote.createdAt) }}</span>
              </div>
              <div class="info-row highlight">
                <span class="label">总金额:</span>
                <span class="val price">¥ {{ formatMoney(quote.totalAmount) }}</span>
              </div>
            </div>
            <div class="card-footer" @click.stop>
               <van-button size="small" type="primary" block @click="handleConvertToOrder(quote)">转为正式订单</van-button>
            </div>
          </div>
        </div>
      </van-tab>
      <van-tab title="已转化" name="CONVERTED">
        <div class="list-container">
            <div v-for="quote in quotes" :key="quote.id" class="card-item" @click="router.push(`/quotes/${quote.id}`)">
              <div class="card-header">
                <span class="card-title">{{ quote.customerName }}</span>
                <span class="card-status status-done">已完成</span>
              </div>
              <div class="card-body">
                <div class="info-row">
                   <span class="label">报价单号:</span>
                   <span class="val">{{ quote.quoteNo }}</span>
                </div>
                <div class="info-row">
                   <span class="label">创建时间:</span>
                   <span class="val">{{ formatDate(quote.createdAt) }}</span>
                </div>
                 <div class="info-row highlight">
                  <span class="label">总金额:</span>
                  <span class="val price">¥ {{ formatMoney(quote.totalAmount) }}</span>
                </div>
              </div>
              <div class="card-footer" @click.stop> <!-- Prevent card click when clicking buttons -->
                <van-button size="small" type="primary" plain block @click="handleImageQuote(quote)">查看电子报价单 (PDF)</van-button>
              </div>
            </div>
        </div>
      </van-tab>
    </van-tabs>

    <van-empty v-if="quotes.length === 0 && !loading" description="暂无报价记录" />

    <div class="fab-container">
      <van-button round type="primary" icon="plus" class="fab-btn" @click="router.push('/quotes/create')">
        新建报价
      </van-button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { showSuccessToast, showFailToast, showConfirmDialog } from 'vant'
import { getQuoteList, getQuotePdf } from '../api/quote'
import { convertQuoteToOrder } from '../api/order'

const router = useRouter()
const onClickLeft = () => history.back()

const activeTab = ref('DRAFT')
const quotes = ref([])
const loading = ref(false)

const onTabChange = () => {
  onLoad()
}

const onLoad = async () => {
  loading.value = true
  try {
    const list = await getQuoteList({ status: activeTab.value })
    quotes.value = list
  } catch (e) {
    console.error(e)
    showFailToast('加载失败')
  } finally {
    loading.value = false
  }
}

const totalAmount = computed(() => {
  return quotes.value.reduce((sum, q) => sum + (q.totalAmount || 0), 0)
})

const formatMoney = (val) => {
  if (!val) return '0.00'
  return Number(val).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

onMounted(() => {
  onLoad()
})

const handleConvertToOrder = async (quote) => {
  await showConfirmDialog({
    title: '转为订单',
    message: `确定要将报价单 ${quote.quoteNo} 转为正式订单吗？转为订单后将锁定相关库存。`
  })

  try {
    await convertQuoteToOrder(quote.id)
    showSuccessToast('转换成功')
    onLoad()
  } catch (e) {
    console.error(e)
  }
}

const handleImageQuote = async (quote) => {
  showSuccessToast('正在生成 PDF...')
  try {
    const res = await getQuotePdf(quote.id)
    if (res && res.url) {
      window.open(res.url, '_blank')
    }
  } catch (e) {
    console.error(e)
    showFailToast('生成失败')
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return dateStr.substring(0, 16).replace('T', ' ')
}
</script>

<style scoped>
.quote-list {
  padding-bottom: 80px;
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

.status-draft { background: #e8f4ff; color: #1989fa; }
.status-done { background: #f0f9eb; color: #07c160; }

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

.fab-container {
  position: fixed;
  right: 20px;
  bottom: 30px;
  z-index: 99;
}

.fab-btn {
  box-shadow: 0 4px 12px rgba(25, 137, 250, 0.4);
}
</style>
