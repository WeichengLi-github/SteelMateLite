<template>
  <el-dialog
    v-model="visible"
    title="选择货源"
    width="800px"
    :before-close="handleClose"
  >
    <!-- 产品信息 -->
    <div class="product-info" v-if="product">
      <span class="product-name">{{ product.name }}</span>
      <span class="product-spec">{{ product.spec }}</span>
    </div>

    <!-- 排序控制 -->
    <div class="sort-control">
      <span>排序方式：</span>
      <el-radio-group v-model="sortBy" size="small">
        <el-radio-button value="price_no_tax">不含税价↑</el-radio-button>
        <el-radio-button value="price_taxed">含税价↑</el-radio-button>
        <el-radio-button value="updated_at">更新时间↓</el-radio-button>
      </el-radio-group>
    </div>

    <!-- 货源列表 -->
    <el-table
      :data="sortedSources"
      v-loading="loading"
      stripe
      highlight-current-row
      @row-click="handleSelect"
      style="width: 100%"
    >
      <el-table-column label="类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.type === 'OWN' ? 'success' : 'warning'" size="small">
            {{ row.type === 'OWN' ? '现货' : '外部报价' }}
          </el-tag>
        </template>
      </el-table-column>
      
      <el-table-column prop="product_name" label="品名" width="120" />
      <el-table-column prop="spec" label="规格" width="100" />
      <el-table-column prop="vendor_name" label="供应商" width="120" />
      
      <el-table-column label="不含税价" width="110" sortable sort-by="price_no_tax">
        <template #default="{ row }">
          <span class="price-no-tax">¥{{ row.price_no_tax.toFixed(0) }}</span>
        </template>
      </el-table-column>
      
      <el-table-column label="含税价" width="100">
        <template #default="{ row }">
          <span class="price-taxed">¥{{ row.price_taxed.toFixed(0) }}</span>
        </template>
      </el-table-column>
      
      <el-table-column label="可用量" width="90">
        <template #default="{ row }">
          <span v-if="row.quantity > 0">{{ row.quantity.toFixed(2) }}吨</span>
          <span v-else class="unlimited">不限量</span>
        </template>
      </el-table-column>
      
      <el-table-column label="更新时间" width="100">
        <template #default="{ row }">
          {{ formatDate(row.updated_at) }}
        </template>
      </el-table-column>
      
      <el-table-column label="操作" width="80" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" size="small" @click.stop="handleConfirm(row)">
            选择
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-empty v-if="!loading && sources.length === 0" description="暂无可用货源" />
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { getSourceList } from '@/api'

const props = defineProps({
  modelValue: Boolean,
  productId: Number,
  product: Object
})

const emit = defineEmits(['update:modelValue', 'select'])

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const loading = ref(false)
const sources = ref([])
const sortBy = ref('price_no_tax')

// 排序后的货源列表
const sortedSources = computed(() => {
  const sorted = [...sources.value]
  switch (sortBy.value) {
    case 'price_no_tax':
      return sorted.sort((a, b) => a.price_no_tax - b.price_no_tax)
    case 'price_taxed':
      return sorted.sort((a, b) => a.price_taxed - b.price_taxed)
    case 'updated_at':
      return sorted.sort((a, b) => new Date(b.updated_at) - new Date(a.updated_at))
    default:
      return sorted
  }
})

// 加载货源列表
const loadSources = async () => {
  if (!props.productId) return
  
  loading.value = true
  try {
    const res = await getSourceList(props.productId)
    sources.value = res.data?.sources || res.sources || []
  } catch (e) {
    console.error('加载货源失败', e)
    sources.value = []
  } finally {
    loading.value = false
  }
}

// 监听 productId 变化
watch(() => props.productId, (val) => {
  if (val && props.modelValue) {
    loadSources()
  }
}, { immediate: true })

// 监听弹窗显示
watch(() => props.modelValue, (val) => {
  if (val && props.productId) {
    loadSources()
  }
})

// 格式化日期
const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return `${d.getMonth() + 1}/${d.getDate()}`
}

// 选择货源
const handleSelect = (row) => {
  // 行点击仅高亮，不自动选择
}

const handleConfirm = (source) => {
  emit('select', source)
  visible.value = false
}

const handleClose = () => {
  visible.value = false
}
</script>

<style scoped>
.product-info {
  margin-bottom: 16px;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 8px;
}

.product-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-right: 12px;
}

.product-spec {
  color: #606266;
}

.sort-control {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  color: #606266;
  font-size: 14px;
}

.price-no-tax {
  font-weight: 600;
  color: #409eff;
}

.price-taxed {
  color: #606266;
}

.unlimited {
  color: #909399;
  font-size: 12px;
}
</style>
