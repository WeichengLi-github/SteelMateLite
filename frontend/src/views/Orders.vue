<template>
  <div class="orders">
    <van-nav-bar title="订单管理">
      <template #right>
        <van-icon name="search" @click="showSearch = !showSearch" />
      </template>
    </van-nav-bar>

    <!-- 搜索和筛选 -->
    <div v-if="showSearch" class="search-bar">
      <van-search 
        v-model="searchKeyword" 
        placeholder="搜索订单号/客户名" 
        @search="onSearch"
        @clear="onSearch"
      />
    </div>

    <!-- 状态筛选Tab -->
    <van-tabs v-model:active="activeStatus" @change="onStatusChange" sticky>
      <van-tab title="全部" name="" />
      <van-tab title="待确认" name="pending" />
      <van-tab title="已锁货" name="locked" />
      <van-tab title="待发货" name="shipping" />
      <van-tab title="已完成" name="completed" />
    </van-tabs>

    <!-- 订单列表 -->
    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list
        v-model:loading="loading"
        :finished="finished"
        finished-text="没有更多了"
        @load="loadMore"
      >
        <div class="order-list">
          <div 
            v-for="order in filteredOrders" 
            :key="order.id" 
            class="order-card"
            @click="goToDetail(order)"
          >
            <div class="order-header">
              <span class="order-no">{{ order.order_no }}</span>
              <van-tag :type="getStatusType(order.status)">
                {{ getStatusText(order.status) }}
              </van-tag>
            </div>
            
            <div class="order-customer">
              <van-icon name="user-o" />
              <span>{{ order.Customer?.company_name || '未知客户' }}</span>
            </div>
            
            <div class="order-items">
              <div v-for="item in order.Items?.slice(0, 2)" :key="item.id" class="item-row">
                <span class="item-name">{{ item.Product?.name }} {{ item.Product?.spec }}</span>
                <span class="item-qty">{{ item.quantity_weight }}吨</span>
              </div>
              <div v-if="order.Items?.length > 2" class="more-items">
                +{{ order.Items.length - 2 }} 项产品...
              </div>
            </div>
            
            <div class="order-footer">
              <div class="order-amount">
                <span class="label">订单金额</span>
                <span class="value">¥{{ order.total_amount?.toFixed(2) }}</span>
              </div>
              <div class="order-paid" v-if="order.paid_amount > 0">
                <span class="label">已付</span>
                <span class="value paid">¥{{ order.paid_amount?.toFixed(2) }}</span>
              </div>
              <div class="order-unpaid" v-if="order.total_amount > order.paid_amount">
                <span class="label">待收</span>
                <span class="value unpaid">¥{{ (order.total_amount - order.paid_amount)?.toFixed(2) }}</span>
              </div>
            </div>
            
            <div class="order-time">
              {{ formatDate(order.created_at) }}
            </div>
          </div>
        </div>
        
        <van-empty v-if="!loading && filteredOrders.length === 0" description="暂无订单" />
      </van-list>
    </van-pull-refresh>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { getOrders } from '@/api'
import { showToast } from 'vant'
import { getOrderStatus, formatDate as formatDateUtil } from '@/utils/validators'

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const refreshing = ref(false)
const finished = ref(false)
const showSearch = ref(false)
const searchKeyword = ref('')
const activeStatus = ref('')
const orders = ref([])
const page = ref(1)
const pageSize = 20

// 状态辅助函数
const getStatusText = (status) => getOrderStatus(status).text
const getStatusType = (status) => getOrderStatus(status).tagType

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return formatDateUtil(dateStr, 'datetime')
}

// 过滤订单
const filteredOrders = computed(() => {
  if (!searchKeyword.value) return orders.value
  const keyword = searchKeyword.value.toLowerCase()
  return orders.value.filter(o => 
    o.order_no?.toLowerCase().includes(keyword) ||
    o.Customer?.company_name?.toLowerCase().includes(keyword)
  )
})

const loadOrders = async (reset = false) => {
  if (reset) {
    page.value = 1
    orders.value = []
    finished.value = false
  }
  
  loading.value = true
  
  try {
    const result = await getOrders({
      status: activeStatus.value,
      page: page.value,
      size: pageSize
    })
    
    const newOrders = result.data || result || []
    
    if (reset) {
      orders.value = newOrders
    } else {
      orders.value = [...orders.value, ...newOrders]
    }
    
    if (newOrders.length < pageSize) {
      finished.value = true
    }
  } catch (error) {
    showToast('加载订单失败')
    finished.value = true
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

const loadMore = () => {
  if (!finished.value && !loading.value) {
    page.value++
    loadOrders()
  }
}

const onRefresh = () => {
  loadOrders(true)
}

const onStatusChange = () => {
  loadOrders(true)
}

const onSearch = () => {
  // 本地过滤，不需要请求
}

const goToDetail = (order) => {
  router.push(`/orders/${order.id}`)
}

onMounted(() => {
  // 从URL参数获取状态筛选
  if (route.query.status) {
    activeStatus.value = route.query.status
  }
  loadOrders(true)
})
</script>

<style scoped>
.orders {
  min-height: 100vh;
  background: #f5f5f5;
}

.search-bar {
  background: white;
}

.order-list {
  padding: 12px;
}

.order-card {
  background: white;
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.order-no {
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.order-customer {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #666;
  font-size: 14px;
  margin-bottom: 12px;
}

.order-items {
  background: #f8f8f8;
  border-radius: 8px;
  padding: 10px 12px;
  margin-bottom: 12px;
}

.item-row {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  color: #666;
  margin-bottom: 4px;
}

.item-row:last-child {
  margin-bottom: 0;
}

.item-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-qty {
  color: #333;
  font-weight: 500;
  margin-left: 12px;
}

.more-items {
  color: #999;
  font-size: 12px;
  margin-top: 4px;
}

.order-footer {
  display: flex;
  gap: 16px;
  padding-top: 12px;
  border-top: 1px solid #eee;
}

.order-footer > div {
  display: flex;
  flex-direction: column;
}

.order-footer .label {
  font-size: 12px;
  color: #999;
}

.order-footer .value {
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.order-footer .value.paid {
  color: #07c160;
}

.order-footer .value.unpaid {
  color: #ee0a24;
}

.order-time {
  font-size: 12px;
  color: #999;
  margin-top: 8px;
  text-align: right;
}
</style>
