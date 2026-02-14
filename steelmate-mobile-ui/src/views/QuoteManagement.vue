<template>
  <div class="quote-management">
    <van-nav-bar title="超级报价单" left-arrow @click-left="onClickLeft" />

    <van-form @submit="onSubmit">
      <!-- 客户选择 -->
      <div class="card-section">
        <div class="card-title">1. 选择客户</div>
        <van-cell-group inset>
          <van-field
            v-model="form.customerName"
            is-link
            readonly
            label="客户"
            placeholder="点击选择客户"
            @click="showCustomerPicker = true"
            :rules="[{ required: true, message: '请选择客户' }]"
          />
        </van-cell-group>
      </div>

      <!-- 报价明细列表 -->
      <div class="card-section">
        <div class="card-title">2. 报价明细</div>
        
        <div v-for="(item, index) in form.items" :key="index" class="product-card">
          <div class="p-header">
            <span class="p-name">{{ getProductName(item.productId) }}</span>
            <span class="p-tag" :class="item.targetWeight > 0 ? 'tag-fill' : 'tag-empty'">
              {{ item.targetWeight }} 吨
            </span>
          </div>
          <div class="p-body">
            <div class="info-row">
              <span>销售单价: <span class="price">¥{{ item.unitPrice }}</span></span>
              <span>小计: <span class="price">¥{{ item.subtotal || 0 }}</span></span>
            </div>
          </div>
          <div class="p-footer">
             <van-button size="small" type="primary" plain class="action-btn" @click="editItem(index)">调整货源 & 定价</van-button>
             <van-button size="small" type="danger" plain class="action-btn" @click="removeItem(index)">删除</van-button>
          </div>
        </div>
        
        <van-button block type="primary" icon="plus" plain style="margin-top: 10px; border-radius: 8px;" @click="showProductPicker = true">添加产品</van-button>
      </div>

      <!-- 汇总展示 -->
      <van-submit-bar :price="totalAmount * 100" button-text="生成报价单" @submit="onSubmit" :loading="submitting">
        <template #default>
          <div class="total-weight">总重: {{ totalWeight }} 吨</div>
        </template>
      </van-submit-bar>
    </van-form>

    <!-- 客户选择弹出层 -->
    <van-popup v-model:show="showCustomerPicker" position="bottom">
      <van-picker
        :columns="customerColumns"
        @confirm="onConfirmCustomer"
        @cancel="showCustomerPicker = false"
      />
    </van-popup>

    <!-- 产品选择弹出层 -->
    <van-popup v-model:show="showProductPicker" position="bottom" :style="{ height: '70%' }" round>
      <div class="product-picker-header">
        <div class="pp-title">选择产品</div>
        <van-icon name="cross" @click="showProductPicker = false" />
      </div>
      <ProductSelector :products="products" @select="onSelectProduct" />
    </van-popup>

    <!-- 货源分配弹出层 (核心逻辑) -->
    <van-popup v-model:show="showSourcingPopup" position="right" :style="{ width: '100%', height: '100%' }">
      <div class="sourcing-container">
        <van-nav-bar title="货源分配" left-arrow @click-left="showSourcingPopup = false" />
        
        <!-- 顶部看板 -->
        <div class="header-card">
          <div class="metrics">
            <div class="metric-item">
              <div class="label">目标重量 (吨)</div>
              <div class="value">{{ currentItem.targetWeight }}</div>
            </div>
            <div class="divider"></div>
            <div class="metric-item">
              <div class="label">加权进价 (元)</div>
              <div class="value">¥ {{ currentWeightedCost }}</div>
            </div>
          </div>
        </div>

        <van-tabs v-model:active="activeTab" sticky>
          <van-tab title="自有库存">
            <div class="batch-list">
              <div v-for="batch in availableBatches" :key="batch.id" class="batch-card">
                <div class="b-left">
                  <van-image 
                    :src="getImgUrl(batch.latestImagePath)" 
                    width="60" 
                    height="60" 
                    radius="4" 
                    fit="cover"
                    class="b-img"
                    v-if="batch.latestImagePath"
                  />
                  <div class="b-info">
                     <div class="b-no">{{ batch.batchNo }}</div>
                     <div class="b-price">进价: <span class="price">¥{{ batch.purchasePrice }}</span></div>
                     <div class="b-stock">可用: {{ batch.currentWeight - batch.lockedWeight }} 吨</div>
                  </div>
                </div>
                <div class="b-right">
                  <van-field
                    v-model="batchAllocations[batch.id]"
                    type="number"
                    label="分"
                    label-width="1.5em"
                    placeholder="0"
                    input-align="center"
                    class="alloc-input-field"
                    @update:model-value="updateAllocations"
                  />
                </div>
              </div>
              <van-empty v-if="availableBatches.length === 0" description="暂无可用库存" />
            </div>
          </van-tab>
          <van-tab title="同行调货">
            <div class="extra-sourcing-card">
               <van-field
                v-model="peerAllocation.peerName"
                label="同行"
                is-link
                readonly
                placeholder="选择同行"
                @click="showPeerPicker = true"
              />
              <van-field
                v-model="peerAllocation.weight"
                type="number"
                label="调货重量"
                placeholder="吨"
                @update:model-value="updateAllocations"
              />
              <van-field
                v-model="peerAllocation.costPrice"
                type="number"
                label="调货单价"
                placeholder="元/吨"
                @update:model-value="updateAllocations"
              />
            </div>
          </van-tab>
          <van-tab title="工厂直发">
            <div class="extra-sourcing-card">
              <van-field
                v-model="directAllocation.weight"
                type="number"
                label="直发重量"
                placeholder="吨"
                @update:model-value="updateAllocations"
              />
              <van-field
                v-model="directAllocation.costPrice"
                type="number"
                label="厂家单价"
                placeholder="元/吨"
                @update:model-value="updateAllocations"
              />
            </div>
          </van-tab>
        </van-tabs>

        <div class="pricing-area">
          <div class="section-title">定价策略</div>
          <van-radio-group v-model="currentItem.priceStrategy" direction="horizontal" class="strategy-radio">
            <van-radio name="MARGIN">按利润比</van-radio>
            <van-radio name="MANUAL">手动定价</van-radio>
          </van-radio-group>
          
          <div class="strategy-input">
            <van-field
              v-if="currentItem.priceStrategy === 'MARGIN'"
              v-model="currentItem.marginRate"
              label="利润比例"
              placeholder="如 0.015"
              type="number"
              border
            >
              <template #extra>%</template>
            </van-field>
            <van-field
              v-else
              v-model="currentItem.unitPrice"
              label="销售单价"
              placeholder="元/吨"
              type="number"
              border
            />
          </div>
          
           <van-button block type="primary" class="confirm-btn" @click="confirmSourcing">
             确定分配 ({{ currentItem.targetWeight }}吨)
           </van-button>
        </div>
      </div>
    </van-popup>

    <!-- 同行选择弹出层 -->
    <van-popup v-model:show="showPeerPicker" position="bottom" teleport="body">
      <van-picker
        :columns="peerColumns"
        @confirm="onConfirmPeer"
        @cancel="showPeerPicker = false"
      />
    </van-popup>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { showSuccessToast, showFailToast, showLoadingToast } from 'vant'
import { useRouter } from 'vue-router'
import { getCustomerList } from '../api/customer'
import { getProductList } from '../api/product'
import { getPeerList } from '../api/peer'
import { getStockBatches } from '../api/stock'
import { saveQuote } from '../api/quote'
import ProductSelector from '../components/ProductSelector.vue'

const router = useRouter()
const onClickLeft = () => history.back()

const submitting = ref(false)
const showCustomerPicker = ref(false)
const showProductPicker = ref(false)
const showSourcingPopup = ref(false)
const showPeerPicker = ref(false)

const customers = ref([])
const products = ref([])
const peers = ref([])

const form = reactive({
  customerName: '',
  customerId: '',
  items: []
})

// 当前编辑的项目索引
const currentItemIndex = ref(-1)
const currentItem = ref({
  productId: '',
  targetWeight: 0,
  unitPrice: 0,
  priceStrategy: 'MARGIN',
  marginRate: 0.015,
  allocations: []
})

const activeTab = ref(0)
const availableBatches = ref([])
const batchAllocations = reactive({})
const peerAllocation = reactive({ peerId: '', peerName: '', weight: '', costPrice: '' })
const directAllocation = reactive({ weight: '', costPrice: '' })

// 加载基础数据
onMounted(async () => {
  customers.value = await getCustomerList()
  products.value = await getProductList()
  peers.value = await getPeerList()
})

const customerColumns = computed(() => 
  customers.value.map(c => ({ text: c.companyName, value: c.id }))
)

// productColumns removed

const peerColumns = computed(() => 
  peers.value.map(p => ({ text: p.companyName, value: p.id }))
)

const onConfirmCustomer = ({ selectedOptions }) => {
  form.customerName = selectedOptions[0].text
  form.customerId = selectedOptions[0].value
  showCustomerPicker.value = false
}

const onConfirmPeer = ({ selectedOptions }) => {
  peerAllocation.peerName = selectedOptions[0].text
  peerAllocation.peerId = selectedOptions[0].value
  showPeerPicker.value = false
}

const onSelectProduct = async (product) => {
  const newItem = {
    productId: product.id,
    targetWeight: 0,
    unitPrice: 0,
    priceStrategy: 'MARGIN',
    marginRate: 0.015,
    allocations: []
  }
  form.items.push(newItem)
  currentItemIndex.value = form.items.length - 1
  currentItem.value = newItem
  showProductPicker.value = false
  await openSourcing(newItem)
}

const openSourcing = async (item) => {
  // 加载批次
  availableBatches.value = await getStockBatches({ productId: item.productId })
  // 初始化分配量
  // 清零旧的分配
  Object.keys(batchAllocations).forEach(key => delete batchAllocations[key])
  Object.assign(peerAllocation, { peerId: '', peerName: '', weight: '', costPrice: '' })
  Object.assign(directAllocation, { weight: '', costPrice: '' })

  if (item.allocations) {
    item.allocations.forEach(a => {
      if (a.sourceType === 'STOCK') batchAllocations[a.sourceId] = a.allocatedWeight
      if (a.sourceType === 'PEER') Object.assign(peerAllocation, a)
      if (a.sourceType === 'DIRECT') Object.assign(directAllocation, a)
    })
  }
  showSourcingPopup.value = true
}

const editItem = (index) => {
  currentItemIndex.value = index
  currentItem.value = form.items[index]
  openSourcing(form.items[index])
}

const removeItem = (index) => {
  form.items.splice(index, 1)
}

const currentWeightedCost = computed(() => {
  let totalCost = 0
  let totalWeight = 0
  
  // 自有
  Object.keys(batchAllocations).forEach(id => {
    const w = parseFloat(batchAllocations[id]) || 0
    const b = availableBatches.value.find(x => x.id == id)
    if (w > 0 && b) {
      totalCost += w * b.purchasePrice
      totalWeight += w
    }
  })
  
  // 调货
  if (parseFloat(peerAllocation.weight) > 0) {
    totalCost += parseFloat(peerAllocation.weight) * (parseFloat(peerAllocation.costPrice) || 0)
    totalWeight += parseFloat(peerAllocation.weight)
  }
  
  // 直发
  if (parseFloat(directAllocation.weight) > 0) {
    totalCost += parseFloat(directAllocation.weight) * (parseFloat(directAllocation.costPrice) || 0)
    totalWeight += parseFloat(directAllocation.weight)
  }
  
  if (totalWeight === 0) return 0
  return (totalCost / totalWeight).toFixed(2)
})

const confirmSourcing = () => {
  const allocations = []
  let totalWeight = 0

  // 整理数据
  Object.keys(batchAllocations).forEach(id => {
    const w = parseFloat(batchAllocations[id]) || 0
    if (w > 0) {
      const b = availableBatches.value.find(x => x.id == id)
      allocations.push({ sourceType: 'STOCK', sourceId: id, allocatedWeight: w, costPrice: b.purchasePrice })
      totalWeight += w
    }
  })

  if (parseFloat(peerAllocation.weight) > 0) {
    allocations.push({ ...peerAllocation, sourceType: 'PEER', allocatedWeight: parseFloat(peerAllocation.weight) })
    totalWeight += parseFloat(peerAllocation.weight)
  }

  if (parseFloat(directAllocation.weight) > 0) {
    allocations.push({ ...directAllocation, sourceType: 'DIRECT', allocatedWeight: parseFloat(directAllocation.weight) })
    totalWeight += parseFloat(directAllocation.weight)
  }

  currentItem.value.allocations = allocations
  currentItem.value.targetWeight = totalWeight
  
  // 计算售价
  if (currentItem.value.priceStrategy === 'MARGIN') {
    currentItem.value.unitPrice = (currentWeightedCost.value * (1 + parseFloat(currentItem.value.marginRate))).toFixed(2)
  }
  
  currentItem.value.subtotal = (currentItem.value.targetWeight * currentItem.value.unitPrice).toFixed(2)
  
  showSourcingPopup.value = false
}

const totalAmount = computed(() => 
  form.items.reduce((sum, item) => sum + (parseFloat(item.subtotal) || 0), 0)
)

const totalWeight = computed(() => 
  form.items.reduce((sum, item) => sum + (parseFloat(item.targetWeight) || 0), 0)
)

const onSubmit = async () => {
  if (form.items.length === 0) {
    showFailToast('请添加报价项')
    return
  }
  
  submitting.value = true
  try {
    await saveQuote(form)
    showSuccessToast('报价单已生成')
    router.push('/quotes')
  } catch (e) {
    console.error(e)
  } finally {
    submitting.value = false
  }
}

const getProductName = (id) => {
  const p = products.value.find(x => x.id === id)
  return p ? `${p.name} ${p.spec}` : '未知产品'
}

const getImgUrl = (path) => {
  if (!path) return '/placeholder.png'
  if (path.startsWith('http') || path.startsWith('/') || path.startsWith('data:')) {
    return path
  }
  // 如果是文件名，尝试添加/files/前缀（如果后端配置了静态资源映射）
  // 或者尝试添加 Base URL
  // 按照 InventoryBoard.vue 的逻辑：
  return `/files/${path}`
}
</script>

<style scoped>
.quote-management {
  padding-bottom: 80px;
  background-color: #f7f8fa;
  min-height: 100vh;
}

.card-section {
  padding: 10px;
}

.card-title {
  font-weight: bold;
  font-size: 16px;
  color: #333;
  margin-bottom: 10px;
  padding-left: 10px;
  border-left: 4px solid #1989fa;
}

.product-card {
  background: #fff;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.p-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}

.p-name {
  font-weight: bold;
  font-size: 16px;
}

.p-tag {
  font-size: 12px;
  padding: 2px 6px;
  border-radius: 4px;
}

.tag-fill { background: #e8f4ff; color: #1989fa; }
.tag-empty { background: #fee; color: #ee0a24; }

.info-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 14px;
  color: #666;
}

.p-footer {
  margin-top: 15px;
  display: flex;
  justify-content: flex-end;
}

.action-btn {
  margin-left: 10px;
}

.price {
  color: #ee0a24;
  font-weight: bold;
}

.total-weight {
  margin-right: 15px;
  font-size: 14px;
  color: #666;
}

/* Sourcing Popup Styles */
.sourcing-container {
  height: 100%;
  display: flex;
  flex-direction: column;
  background-color: #f7f8fa;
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

.batch-list {
  padding: 10px;
  padding-bottom: 200px; /* Space for footer */
}

.batch-card {
  background: #fff;
  border-radius: 8px;
  padding: 10px;
  margin-bottom: 10px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.b-left {
  display: flex;
  align-items: center;
  flex: 1;
}

.b-img {
  margin-right: 10px;
  background-color: #eee;
}

.b-info {
  font-size: 13px;
}

.b-no { font-weight: bold; margin-bottom: 2px; }
.b-price { color: #666; margin-bottom: 2px; }
.b-stock { color: #1989fa; }

.b-right {
  width: 100px;
}

.alloc-input-field {
  padding: 5px;
  background-color: #f2f3f5;
  border-radius: 4px;
}

.extra-sourcing-card {
  background: #fff;
  margin: 15px;
  border-radius: 8px;
  padding: 10px;
}

.pricing-area {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  padding: 15px;
  box-shadow: 0 -2px 10px rgba(0,0,0,0.05);
  z-index: 100;
}

.section-title {
  font-weight: bold;
  margin-bottom: 10px;
}

.strategy-radio {
  margin-bottom: 15px;
}

.strategy-input {
  margin-bottom: 15px;
  border: 1px solid #eee;
  border-radius: 4px;
}

.confirm-btn {
  box-shadow: 0 4px 12px rgba(25, 137, 250, 0.3);
}

.product-picker-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  border-bottom: 1px solid #eee;
}

.pp-title {
  font-weight: bold;
  font-size: 16px;
}
</style>
