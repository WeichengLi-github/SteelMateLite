<template>
  <div class="inventory">
    <van-nav-bar 
      title="视觉库存" 
      left-arrow 
      @click-left="$router.back()"
    >
      <template #right>
        <van-icon name="photograph" @click="$router.push('/inventory/upload')" />
      </template>
    </van-nav-bar>

    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <!-- 产品选择 -->
      <van-cell-group title="选择产品">
        <ProductPicker
          v-model="selectedProductId"
          placeholder="点击选择产品查看库存"
          @select="onProductSelect"
        />
      </van-cell-group>

      <!-- 库存总览 -->
      <div v-if="inventoryData" class="inventory-summary">
        <div class="summary-cards">
          <div class="summary-card total">
            <div class="card-value">{{ inventoryData.total_weight?.toFixed(2) || 0 }}</div>
            <div class="card-label">总库存(吨)</div>
          </div>
          <div class="summary-card available">
            <div class="card-value">{{ inventoryData.available_weight?.toFixed(2) || 0 }}</div>
            <div class="card-label">可售(吨)</div>
          </div>
          <div class="summary-card locked">
            <div class="card-value">{{ inventoryData.locked_weight?.toFixed(2) || 0 }}</div>
            <div class="card-label">锁定(吨)</div>
          </div>
        </div>
        
        <div class="cost-info">
          <span class="label">加权平均成本：</span>
          <span class="value">¥{{ inventoryData.avg_cost?.toFixed(2) || 0 }}/吨</span>
        </div>
      </div>

      <!-- 批次列表 -->
      <van-cell-group title="库存批次" v-if="inventoryData?.batches?.length">
        <div 
          v-for="batch in inventoryData.batches" 
          :key="batch.id"
          class="batch-card"
          @click="viewBatchDetail(batch)"
        >
          <div class="batch-header">
            <span class="batch-id">批次 #{{ batch.id }}</span>
            <span class="batch-date">{{ formatDate(batch.created_at) }}</span>
          </div>
          
          <div class="batch-info">
            <div class="info-row">
              <span class="info-label">入库数量</span>
              <span class="info-value">{{ batch.quantity_weight?.toFixed(2) }}吨</span>
            </div>
            <div class="info-row">
              <span class="info-label">可售数量</span>
              <span class="info-value available">{{ (batch.quantity_weight - (batch.locked_weight || 0)).toFixed(2) }}吨</span>
            </div>
            <div class="info-row">
              <span class="info-label">进货成本</span>
              <span class="info-value cost">¥{{ batch.batch_cost?.toFixed(2) }}/吨</span>
            </div>
          </div>
          
          <div class="batch-location" v-if="batch.location_note">
            <van-icon name="location-o" />
            <span>{{ batch.location_note }}</span>
          </div>
          
          <div class="batch-images" v-if="batch.image_paths?.length">
            <van-image
              v-for="(img, idx) in batch.image_paths.slice(0, 3)"
              :key="idx"
              :src="`/api${img}`"
              width="60"
              height="60"
              fit="cover"
              radius="4"
            />
            <div v-if="batch.image_paths.length > 3" class="more-images">
              +{{ batch.image_paths.length - 3 }}
            </div>
          </div>
        </div>
      </van-cell-group>

      <van-empty v-else-if="selectedProductId && !loading" description="该产品暂无库存">
        <van-button size="small" type="primary" @click="$router.push('/inventory/upload')">
          立即入库
        </van-button>
      </van-empty>
      
      <van-empty v-else-if="!selectedProductId" description="请选择产品查看库存" />
    </van-pull-refresh>

    <!-- 快捷入库按钮 -->
    <div class="fab-button">
      <van-button type="primary" round icon="plus" @click="$router.push('/inventory/upload')">
        拍照入库
      </van-button>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { getInventoryList } from '@/api'
import { showToast } from 'vant'
import ProductPicker from '@/components/ProductPicker.vue'
import { formatDate as formatDateUtil } from '@/utils/validators'

const refreshing = ref(false)
const loading = ref(false)
const selectedProductId = ref(null)
const selectedProduct = ref(null)
const inventoryData = ref(null)

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return formatDateUtil(dateStr, 'date')
}

const onProductSelect = (product) => {
  selectedProduct.value = product
  loadInventory()
}

const loadInventory = async () => {
  if (!selectedProductId.value) return
  
  loading.value = true
  try {
    inventoryData.value = await getInventoryList(selectedProductId.value)
  } catch (error) {
    showToast('加载库存失败')
    inventoryData.value = null
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

const onRefresh = () => {
  if (selectedProductId.value) {
    loadInventory()
  } else {
    refreshing.value = false
  }
}

const viewBatchDetail = (batch) => {
  // 可以跳转到批次详情页或显示图片
  console.log('View batch:', batch)
}

// 监听产品变化
watch(selectedProductId, (newId) => {
  if (newId) {
    loadInventory()
  }
})
</script>

<style scoped>
.inventory {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 80px;
}

.inventory-summary {
  padding: 16px;
}

.summary-cards {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.summary-card {
  flex: 1;
  background: white;
  border-radius: 12px;
  padding: 16px 12px;
  text-align: center;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.summary-card.total {
  border-left: 4px solid #1989fa;
}

.summary-card.available {
  border-left: 4px solid #07c160;
}

.summary-card.locked {
  border-left: 4px solid #ff976a;
}

.card-value {
  font-size: 24px;
  font-weight: bold;
  color: #333;
}

.card-label {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}

.cost-info {
  background: white;
  border-radius: 8px;
  padding: 12px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.cost-info .label {
  color: #666;
}

.cost-info .value {
  color: #ee0a24;
  font-weight: bold;
  font-size: 18px;
}

.batch-card {
  background: white;
  margin: 12px 16px;
  border-radius: 12px;
  padding: 16px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.batch-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.batch-id {
  font-weight: 500;
  color: #333;
}

.batch-date {
  font-size: 12px;
  color: #999;
}

.batch-info {
  background: #f8f8f8;
  border-radius: 8px;
  padding: 12px;
}

.info-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
}

.info-row:last-child {
  margin-bottom: 0;
}

.info-label {
  color: #666;
  font-size: 14px;
}

.info-value {
  font-weight: 500;
  color: #333;
}

.info-value.available {
  color: #07c160;
}

.info-value.cost {
  color: #ee0a24;
}

.batch-location {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
  color: #666;
  font-size: 13px;
}

.batch-images {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  align-items: center;
}

.more-images {
  width: 60px;
  height: 60px;
  background: #f0f0f0;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #666;
  font-size: 14px;
}

.fab-button {
  position: fixed;
  bottom: 24px;
  right: 24px;
  z-index: 999;
}
</style>
