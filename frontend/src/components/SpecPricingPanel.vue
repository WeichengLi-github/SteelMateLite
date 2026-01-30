<template>
  <div class="spec-pricing-panel">
    <!-- 规格分组展示 -->
    <el-card class="spec-groups-card">
      <template #header>
        <div class="card-header">
          <span>规格聚合调价</span>
          <el-button type="primary" size="small" @click="refreshGroups" :loading="loading">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <el-table :data="specGroups" style="width: 100%" v-loading="loading">
        <el-table-column prop="product_name" label="品名" width="120" />
        <el-table-column prop="standard_size" label="规格" width="100" />
        <el-table-column prop="thickness" label="厚度(mm)" width="100">
          <template #default="{ row }">
            {{ row.thickness > 0 ? row.thickness.toFixed(2) : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="数量汇总" width="150">
          <template #default="{ row }">
            {{ row.item_count }}行 / {{ row.total_weight.toFixed(2) }}吨
          </template>
        </el-table-column>
        <el-table-column prop="avg_unit_price" label="均价(元/吨)" width="120">
          <template #default="{ row }">
            {{ row.avg_unit_price.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="avg_cost_price" label="成本价" width="100">
          <template #default="{ row }">
            {{ row.avg_cost_price.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="100">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="openPricingDialog(row)">
              调价
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 调价弹窗 -->
    <el-dialog v-model="dialogVisible" title="规格调价" width="500px">
      <el-form :model="pricingForm" label-width="100px">
        <el-form-item label="目标规格">
          <div class="spec-info">
            <el-tag>{{ selectedGroup?.product_name }}</el-tag>
            <el-tag type="info">{{ selectedGroup?.standard_size }}</el-tag>
            <el-tag type="warning" v-if="selectedGroup?.thickness">
              {{ selectedGroup?.thickness }}mm
            </el-tag>
          </div>
        </el-form-item>

        <el-form-item label="调价方式">
          <el-radio-group v-model="pricingForm.type">
            <el-radio value="percent">百分比加价</el-radio>
            <el-radio value="fixed">固定金额加价</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item :label="pricingForm.type === 'percent' ? '加价比例(%)' : '加价金额(元/吨)'">
          <el-input-number
            v-model="pricingForm.value"
            :min="pricingForm.type === 'percent' ? -50 : -500"
            :max="pricingForm.type === 'percent' ? 100 : 1000"
            :step="pricingForm.type === 'percent' ? 0.5 : 10"
          />
        </el-form-item>

        <el-divider content-position="left">
          <el-icon><Edit /></el-icon>
          二次修饰（可选）
        </el-divider>

        <el-form-item label="显示规格">
          <el-input
            v-model="pricingForm.displaySpec"
            placeholder="覆盖报价单显示的规格，如：3.0mm (下差)"
          />
          <div class="form-tip">
            留空则使用原规格。可用于"无奸不商"场景：库存2.75mm，报价单显示3.0mm。
          </div>
        </el-form-item>

        <!-- 调价预览 -->
        <el-form-item label="调价预览" v-if="selectedGroup">
          <div class="preview-info">
            <p>影响行数：<strong>{{ selectedGroup.item_count }}</strong> 行</p>
            <p>总重量：<strong>{{ selectedGroup.total_weight.toFixed(2) }}</strong> 吨</p>
            <p>
              原均价：{{ selectedGroup.avg_unit_price.toFixed(2) }} 元/吨
              →
              <span class="new-price">{{ calculateNewPrice().toFixed(2) }}</span> 元/吨
            </p>
            <p>
              预计额外利润：
              <span :class="calculateExtraProfit() >= 0 ? 'profit-up' : 'profit-down'">
                {{ calculateExtraProfit() >= 0 ? '+' : '' }}{{ calculateExtraProfit().toFixed(2) }} 元
              </span>
            </p>
          </div>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="applyPricing" :loading="applying">
          应用调价
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, defineProps, defineEmits } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Edit } from '@element-plus/icons-vue'
import axios from 'axios'

const props = defineProps({
  orderId: {
    type: Number,
    required: true
  }
})

const emit = defineEmits(['updated'])

const loading = ref(false)
const applying = ref(false)
const dialogVisible = ref(false)
const specGroups = ref([])
const selectedGroup = ref(null)

const pricingForm = ref({
  type: 'percent',
  value: 5,
  displaySpec: ''
})

// 获取规格分组
const refreshGroups = async () => {
  loading.value = true
  try {
    const response = await axios.get(`/api/orders/${props.orderId}/spec-groups`)
    specGroups.value = response.data.data.groups || []
  } catch (error) {
    ElMessage.error('获取规格分组失败：' + (error.response?.data?.message || error.message))
  } finally {
    loading.value = false
  }
}

// 打开调价弹窗
const openPricingDialog = (group) => {
  selectedGroup.value = group
  pricingForm.value = {
    type: 'percent',
    value: 5,
    displaySpec: ''
  }
  dialogVisible.value = true
}

// 计算新价格预览
const calculateNewPrice = () => {
  if (!selectedGroup.value) return 0
  const base = selectedGroup.value.avg_unit_price
  if (pricingForm.value.type === 'percent') {
    return base * (1 + pricingForm.value.value / 100)
  } else {
    return base + pricingForm.value.value
  }
}

// 计算额外利润预览
const calculateExtraProfit = () => {
  if (!selectedGroup.value) return 0
  const priceDiff = calculateNewPrice() - selectedGroup.value.avg_unit_price
  return priceDiff * selectedGroup.value.total_weight
}

// 应用调价
const applyPricing = async () => {
  if (!selectedGroup.value) return

  applying.value = true
  try {
    const response = await axios.patch(`/api/orders/${props.orderId}/price`, {
      criteria: {
        product_name: selectedGroup.value.product_name,
        standard_size: selectedGroup.value.standard_size,
        thickness: selectedGroup.value.thickness
      },
      rule: {
        type: pricingForm.value.type,
        value: pricingForm.value.value,
        display_spec: pricingForm.value.displaySpec
      }
    })

    const result = response.data.data
    ElMessage.success(
      `调价成功！影响 ${result.affected_items} 行，额外利润 ${result.extra_profit.toFixed(2)} 元`
    )
    dialogVisible.value = false
    emit('updated')
    refreshGroups()
  } catch (error) {
    ElMessage.error('调价失败：' + (error.response?.data?.message || error.message))
  } finally {
    applying.value = false
  }
}

onMounted(() => {
  refreshGroups()
})
</script>

<style scoped>
.spec-pricing-panel {
  margin-top: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.spec-info {
  display: flex;
  gap: 8px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.preview-info {
  background: #f5f7fa;
  padding: 12px;
  border-radius: 4px;
}

.preview-info p {
  margin: 4px 0;
}

.new-price {
  font-weight: bold;
  color: #e6a23c;
}

.profit-up {
  color: #67c23a;
  font-weight: bold;
}

.profit-down {
  color: #f56c6c;
  font-weight: bold;
}
</style>
