<template>
  <div class="inventory-board">
    <van-nav-bar title="库房相册" left-arrow @click-left="onClickLeft" />
    
    <!-- 头部统计 -->
    <div class="header-card">
      <div class="metrics">
        <div class="metric-item">
          <div class="label">当前总重 (吨)</div>
          <div class="value">{{ currentStats.totalWeight }}</div>
        </div>
        <div class="divider"></div>
        <div class="metric-item">
          <div class="label">其中锁定 (吨)</div>
          <div class="value">{{ currentStats.lockedWeight }}</div>
        </div>
      </div>
    </div>

    <!-- 筛选器 -->
    <van-sticky offset-top="0">
      <div class="filters">
        <van-field
          v-model="productSearch"
          placeholder="搜索品类 (全部)"
          @click="showPicker = true"
          readonly
          is-link
          input-align="center"
          :border="false"
          style="background-color: #f7f8fa; border-radius: 8px; padding: 5px 10px;"
        />
      </div>
    </van-sticky>

    <!-- 瀑布流/相册列表 -->
    <div class="gallery">
      <div v-for="batch in batches" :key="batch.id" class="batch-card">
        <van-image
          width="100%"
          height="150"
          fit="cover"
          :src="getFullUrl(batch.latestImagePath)"
          @click="previewImage(getFullUrl(batch.latestImagePath))"
        />
        <div class="card-info">
          <div class="batch-no">{{ batch.batchNo }}</div>
          <div class="product-name">{{ getProductName(batch.productId) }}</div>
          <div class="stock-row">
            <span class="price">¥{{ batch.purchasePrice }}</span>
            <span class="weight">余 {{ (batch.currentWeight - batch.lockedWeight).toFixed(3) }} 吨</span>
          </div>
          <div class="location">位置: {{ batch.locationNote || '未标注' }}</div>
        </div>
      </div>
      <van-empty v-if="batches.length === 0" description="暂无符合条件的库存" />
    </div>

    <!-- 品类选择弹出层 -->
    <van-popup v-model:show="showPicker" position="bottom">
      <van-picker
        :columns="productColumns"
        @confirm="onConfirmProduct"
        @cancel="showPicker = false"
      />
    </van-popup>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { showImagePreview } from 'vant'
import { getProductList } from '../api/product'
import { getBatches } from '../api/stock'

const onClickLeft = () => history.back()

const showPicker = ref(false)
const productSearch = ref('全部品类')
const currentProductId = ref(null)
const products = ref([])
const batches = ref([])

onMounted(async () => {
  products.value = await getProductList()
  loadBatches()
})

const productColumns = computed(() => [
  { text: '全部品类', value: null },
  ...products.value.map(p => ({ text: `${p.name} ${p.spec}`, value: p.id }))
])

const loadBatches = async () => {
  batches.value = await getBatches({ productId: currentProductId.value })
}

const currentStats = computed(() => {
  let total = 0
  let locked = 0
  batches.value.forEach(b => {
    total += parseFloat(b.currentWeight) || 0
    locked += parseFloat(b.lockedWeight) || 0
  })
  return {
    totalWeight: total.toFixed(3),
    lockedWeight: locked.toFixed(3)
  }
})

const onConfirmProduct = ({ selectedOptions }) => {
  const p = selectedOptions[0]
  productSearch.value = p.text
  currentProductId.value = p.value
  showPicker.value = false
  loadBatches()
}

const previewImage = (url) => {
  if (url) showImagePreview([url])
}

const getProductName = (id) => {
  const p = products.value.find(x => x.id === id)
  return p ? `${p.name} ${p.spec}` : '未知产品'
}

const getFullUrl = (path) => {
  if (!path) return '/placeholder.png'
  if (path.startsWith('http') || path.startsWith('/') || path.startsWith('data:')) {
    return path
  }
  return `/files/${path}`
}
</script>

<style scoped>
.inventory-board {
  min-height: 100vh;
  background-color: #f7f8fa;
  padding-bottom: 20px;
}

.header-card {
  background: linear-gradient(135deg, #1989fa, #0056b3);
  color: #fff;
  padding: 20px;
  margin-bottom: 0;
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

.filters {
  background: #fff;
  padding: 10px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.gallery {
  display: flex;
  flex-wrap: wrap;
  padding: 10px;
  gap: 10px;
}

.batch-card {
  width: calc(50% - 5px);
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.card-info {
  padding: 8px;
}

.batch-no {
  font-size: 10px;
  color: #999;
}

.product-name {
  font-weight: bold;
  font-size: 14px;
  margin: 4px 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.stock-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 4px;
}

.price {
  color: #ee0a24;
  font-size: 14px;
  font-weight: bold;
}

.weight {
  font-size: 12px;
  color: #666;
}

.location {
  font-size: 11px;
  color: #666;
  margin-top: 4px;
  border-top: 1px dashed #eee;
  padding-top: 4px;
}
</style>
