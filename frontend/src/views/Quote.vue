<template>
  <div class="quote">
    <van-nav-bar title="超级报价" left-arrow @click-left="$router.back()">
      <template #right>
        <van-icon name="question-o" @click="showHelp = true" />
      </template>
    </van-nav-bar>

    <van-form @submit="onGenerateQuote">
      <!-- 客户选择 -->
      <van-cell-group title="客户信息">
        <CustomerPicker
          v-model="form.customer_id"
          required
          @select="onCustomerSelect"
        />
      </van-cell-group>

      <!-- 产品列表 -->
      <van-cell-group title="产品明细" class="mt-3">
        <div v-for="(item, index) in form.items" :key="index" class="product-item">
          <div class="item-header">
            <span class="item-index">产品 {{ index + 1 }}</span>
            <van-button 
              v-if="form.items.length > 1"
              size="mini" 
              type="danger" 
              plain 
              icon="delete-o"
              @click="removeProduct(index)"
            />
          </div>
          
          <ProductPicker
            v-model="item.product_id"
            required
            @select="(p) => onProductSelect(index, p)"
          />
          
          <van-field
            v-model="item.quantity"
            type="number"
            label="吨数"
            placeholder="请输入吨数"
            required
          >
            <template #extra v-if="item.inventoryInfo">
              <span :class="['field-tip', item.inventoryInfo.available < item.quantity ? 'warning' : 'success']">
                可售: {{ item.inventoryInfo.available?.toFixed(2) }}吨
              </span>
            </template>
          </van-field>
          
          <van-field name="source_type" label="货源">
            <template #input>
              <van-radio-group v-model="item.source_type" direction="horizontal">
                <van-radio name="own">
                  自有
                  <template v-if="item.inventoryInfo && item.source_type === 'own'">
                    <van-tag type="success" size="small" style="margin-left: 4px;">
                      剩{{ item.inventoryInfo.available?.toFixed(1) }}吨
                    </van-tag>
                  </template>
                </van-radio>
                <van-radio name="peer">调货</van-radio>
              </van-radio-group>
            </template>
          </van-field>
          
          <van-field
            v-if="item.source_type === 'peer'"
            v-model="item.peer_cost"
            type="number"
            label="调货成本"
            placeholder="元/吨"
          />
          
          <van-field
            v-model="item.custom_price"
            type="number"
            label="自定义单价"
            placeholder="可选，留空自动计算"
          />
        </div>
        
        <van-button 
          type="primary" 
          plain 
          icon="plus" 
          block 
          class="add-product-btn"
          @click="addProduct"
        >
          添加产品
        </van-button>
      </van-cell-group>

      <!-- 报价参数 -->
      <van-cell-group title="其他费用" class="mt-3">
        <van-field
          v-model="form.shipping_fee"
          type="number"
          label="运费"
          placeholder="请输入运费(元)"
        />

        <van-field name="tax_included" label="含税">
          <template #input>
            <van-switch v-model="form.tax_included" />
          </template>
        </van-field>

        <van-field
          v-model="form.profit_rate"
          type="number"
          label="期望利润率"
          placeholder="百分比"
        >
          <template #button>
            <span class="unit">%</span>
          </template>
        </van-field>
      </van-cell-group>

      <!-- 报价汇总 -->
      <div v-if="quoteSummary" class="quote-summary">
        <van-cell-group title="报价汇总">
          <div v-for="(item, index) in quoteSummary.items" :key="index" class="summary-item">
            <div class="item-name">{{ item.productName }} {{ item.spec }}</div>
            <div class="item-detail">
              <span>{{ item.quantity }}吨</span>
              <span>×</span>
              <span>¥{{ item.unitPrice?.toFixed(2) }}</span>
              <span>=</span>
              <span class="subtotal">¥{{ item.subtotal?.toFixed(2) }}</span>
            </div>
          </div>
          
          <van-divider />
          
          <van-cell title="产品小计" :value="'¥' + quoteSummary.subtotal?.toFixed(2)" />
          <van-cell title="运费" :value="'¥' + quoteSummary.shippingFee?.toFixed(2)" />
          <van-cell title="总金额" :value="'¥' + quoteSummary.totalAmount?.toFixed(2)" value-class="total-amount" />
          <van-cell title="预期利润" :value="'¥' + quoteSummary.profit?.toFixed(2)" 
            :value-class="quoteSummary.profit > 0 ? 'profit-positive' : 'profit-negative'" />
        </van-cell-group>
      </div>

      <!-- 操作按钮 -->
      <div class="action-buttons">
        <van-button round block type="primary" native-type="submit" :loading="generating">
          {{ quoteSummary ? '重新计算' : '生成报价' }}
        </van-button>
        
        <van-button 
          v-if="quoteSummary" 
          round 
          block 
          type="success" 
          @click="confirmQuote" 
          :loading="confirming"
          class="mt-3"
        >
          确认成交 (创建订单)
        </van-button>
      </div>
    </van-form>

    <!-- 帮助弹窗 -->
    <van-popup v-model:show="showHelp" position="bottom" round style="padding: 20px;">
      <h3>报价说明</h3>
      <p>1. 可添加多个产品，每个产品可单独设置货源和价格</p>
      <p>2. 自有库存会自动获取加权平均成本</p>
      <p>3. 同行调货需填写调货成本</p>
      <p>4. 自定义单价可覆盖自动计算价格</p>
      <p>5. 确认成交会自动锁定库存</p>
    </van-popup>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { generateQuote, confirmQuote as confirmQuoteAPI, getInventoryList } from '@/api'
import { showToast, showDialog, showSuccessToast } from 'vant'
import ProductPicker from '@/components/ProductPicker.vue'
import CustomerPicker from '@/components/CustomerPicker.vue'

const router = useRouter()
const generating = ref(false)
const confirming = ref(false)
const showHelp = ref(false)
const quoteSummary = ref(null)
const selectedCustomer = ref(null)

// 创建空产品项
const createEmptyItem = () => ({
  product_id: null,
  product: null,
  quantity: '',
  source_type: 'own',
  peer_cost: '',
  custom_price: '',
  inventoryInfo: null
})

const form = reactive({
  customer_id: null,
  items: [createEmptyItem()],
  shipping_fee: '0',
  tax_included: true,
  profit_rate: '8'
})

const onCustomerSelect = (customer) => {
  selectedCustomer.value = customer
}

const onProductSelect = async (index, product) => {
  form.items[index].product = product
  
  // 获取库存信息
  try {
    const inventory = await getInventoryList(product.id)
    if (inventory) {
      form.items[index].inventoryInfo = {
        available: inventory.available_weight || 0,
        avgCost: inventory.avg_cost || 0,
        totalWeight: inventory.total_weight || 0,
        lockedWeight: inventory.locked_weight || 0
      }
    }
  } catch (e) {
    form.items[index].inventoryInfo = null
  }
}

const addProduct = () => {
  form.items.push(createEmptyItem())
}

const removeProduct = (index) => {
  if (form.items.length > 1) {
    form.items.splice(index, 1)
  }
}

const onGenerateQuote = async () => {
  // 验证
  const validItems = form.items.filter(item => item.product_id && item.quantity > 0)
  if (validItems.length === 0) {
    showToast('请至少添加一个产品')
    return
  }

  for (const item of validItems) {
    if (item.source_type === 'peer' && (!item.peer_cost || parseFloat(item.peer_cost) <= 0)) {
      showToast('调货模式请填写调货成本')
      return
    }
  }

  generating.value = true

  try {
    // 计算每个产品的报价
    const items = []
    let totalCost = 0
    let totalSubtotal = 0

    for (const item of validItems) {
      const quantity = parseFloat(item.quantity)
      let unitCost = 0
      let unitPrice = 0
      
      if (item.source_type === 'peer') {
        unitCost = parseFloat(item.peer_cost)
      } else {
        unitCost = item.inventoryInfo?.avgCost || 0
      }
      
      // 自定义价格或自动计算
      if (item.custom_price && parseFloat(item.custom_price) > 0) {
        unitPrice = parseFloat(item.custom_price)
      } else {
        // 基于成本和利润率计算
        const profitRate = parseFloat(form.profit_rate) / 100
        unitPrice = unitCost * (1 + profitRate)
        if (form.tax_included) {
          unitPrice *= 1.13 // 含税
        }
      }
      
      const subtotal = quantity * unitPrice
      const cost = quantity * unitCost
      
      items.push({
        product_id: item.product_id,
        productName: item.product?.name || '',
        spec: item.product?.spec || '',
        quantity: quantity,
        unitPrice: unitPrice,
        unitCost: unitCost,
        subtotal: subtotal,
        source_type: item.source_type
      })
      
      totalCost += cost
      totalSubtotal += subtotal
    }

    const shippingFee = parseFloat(form.shipping_fee) || 0
    const totalAmount = totalSubtotal + shippingFee
    const profit = totalSubtotal - totalCost

    quoteSummary.value = {
      items: items,
      subtotal: totalSubtotal,
      shippingFee: shippingFee,
      totalAmount: totalAmount,
      totalCost: totalCost,
      profit: profit
    }

    showToast('报价计算完成')
  } catch (error) {
    showToast('报价计算失败：' + (error.message || '未知错误'))
  } finally {
    generating.value = false
  }
}

const confirmQuote = async () => {
  if (!form.customer_id) {
    showToast('请先选择客户')
    return
  }

  const customerName = selectedCustomer.value?.company_name || '客户'
  const itemCount = quoteSummary.value.items.length
  const totalAmount = quoteSummary.value.totalAmount

  showDialog({
    title: '确认成交',
    message: `确认创建订单？\n\n客户：${customerName}\n产品数量：${itemCount}种\n总金额：¥${totalAmount.toFixed(2)}`,
    confirmButtonText: '确认下单',
    showCancelButton: true
  }).then(async () => {
    confirming.value = true
    
    try {
      // 构建订单数据
      const orderItems = quoteSummary.value.items.map(item => ({
        product_id: item.product_id,
        quantity_weight: item.quantity,
        unit_price: item.unitPrice,
        subtotal: item.subtotal,
        source_type: item.source_type
      }))

      const result = await confirmQuoteAPI({
        customer_id: form.customer_id,
        items: orderItems,
        shipping_fee: quoteSummary.value.shippingFee,
        total_amount: quoteSummary.value.totalAmount
      })
      
      showSuccessToast('订单创建成功')
      
      setTimeout(() => {
        router.push(`/orders/${result.order_id}`)
      }, 1000)
    } catch (error) {
      showToast('创建订单失败：' + (error.message || '未知错误'))
    } finally {
      confirming.value = false
    }
  }).catch(() => {})
}
</script>

<style scoped>
.quote {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 20px;
}

.mt-3 {
  margin-top: 12px;
}

.product-item {
  background: white;
  margin: 12px;
  border-radius: 12px;
  padding: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.item-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.item-index {
  font-weight: 500;
  color: #1989fa;
}

.add-product-btn {
  margin: 12px;
}

.field-tip {
  font-size: 12px;
}

.field-tip.success {
  color: #07c160;
}

.field-tip.warning {
  color: #ee0a24;
}

.unit {
  color: #666;
}

.quote-summary {
  margin-top: 12px;
}

.summary-item {
  padding: 12px 16px;
  border-bottom: 1px solid #f0f0f0;
}

.summary-item:last-child {
  border-bottom: none;
}

.item-name {
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
}

.item-detail {
  display: flex;
  gap: 8px;
  font-size: 14px;
  color: #666;
}

.subtotal {
  color: #1989fa;
  font-weight: 500;
}

.total-amount {
  color: #ee0a24;
  font-size: 18px;
  font-weight: bold;
}

.profit-positive {
  color: #07c160;
  font-weight: bold;
}

.profit-negative {
  color: #ee0a24;
  font-weight: bold;
}

.action-buttons {
  padding: 16px;
  background: white;
  margin-top: 12px;
}
</style>
