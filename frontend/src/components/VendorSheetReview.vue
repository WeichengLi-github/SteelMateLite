<template>
  <el-dialog
    v-model="visible"
    title="AI 识别校对"
    width="900px"
    :before-close="handleClose"
  >
    <el-alert
      v-if="unmatchedCount > 0"
      :title="`有 ${unmatchedCount} 条记录未匹配产品，您可以现在校对，也可以直接关闭窗口稍后处理`"
      type="info"
      show-icon
      :closable="false"
      style="margin-bottom: 16px"
    />

    <el-table :data="items" stripe v-loading="loading" style="width: 100%">
      <el-table-column label="原始品名" prop="raw_name" width="140" />
      <el-table-column label="原始规格" prop="raw_spec" width="120" />
      <el-table-column label="厂家" prop="raw_factory" width="100" />
      
      <el-table-column label="价格" width="100">
        <template #default="{ row }">
          <span>¥{{ row.price.toFixed(0) }}</span>
          <el-tag size="small" :type="row.is_tax_included ? 'success' : 'info'" style="margin-left: 4px">
            {{ row.is_tax_included ? '含税' : '不含税' }}
          </el-tag>
        </template>
      </el-table-column>
      
      <el-table-column label="不含税价" width="90">
        <template #default="{ row }">
          <span class="price-no-tax">¥{{ row.price_no_tax.toFixed(0) }}</span>
        </template>
      </el-table-column>

      <el-table-column label="匹配产品" min-width="200">
        <template #default="{ row }">
          <div class="product-select">
            <el-tag v-if="row.product && !row.editing" :type="row.match_confidence === 1 ? 'success' : 'warning'" size="small">
              {{ row.match_confidence === 1 ? '已确认' : '自动匹配' }}
            </el-tag>
            <el-select
              v-model="row.selected_product_id"
              placeholder="选择产品"
              filterable
              clearable
              size="small"
              style="width: 180px; margin-left: 8px"
              @change="(val) => handleProductChange(row, val)"
              @focus="() => row.editing = true"
            >
              <el-option
                v-for="p in products"
                :key="p.id"
                :label="`${p.name} ${p.spec}`"
                :value="p.id"
              />
            </el-select>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="80" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="row.selected_product_id && row.selected_product_id !== row.product_id"
            type="primary"
            size="small"
            :loading="row.saving"
            @click="saveMatch(row)"
          >
            保存
          </el-button>
          <el-button
            v-if="row.is_active"
            type="danger"
            size="small"
            text
            @click="deactivateItem(row)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <template #footer>
      <div class="dialog-footer">
        <span class="summary">
          <span v-if="savingAll">正在保存...</span>
          <span v-else>共 {{ items.length }} 条，已匹配 {{ matchedCount }} 条</span>
        </span>
        <div class="footer-actions">
          <el-button @click="handleClose">
            {{ unmatchedCount > 0 ? '完成 (暂忽略未匹配)' : '关闭' }}
          </el-button>
          <el-button type="primary" @click="saveAllMatches" :loading="savingAll" :disabled="unmatchedCount === items.length">
            批量保存匹配
          </el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { getVendorSheetItems, updateVendorItem, getProducts } from '@/api'
import { ElMessage } from 'element-plus'

const props = defineProps({
  modelValue: Boolean,
  sheetId: Number
})

const emit = defineEmits(['update:modelValue', 'updated'])

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const loading = ref(false)
const savingAll = ref(false)
const items = ref([])
const products = ref([])

const matchedCount = computed(() => items.value.filter(i => i.product || i.selected_product_id).length)
const unmatchedCount = computed(() => items.value.filter(i => !i.product && !i.selected_product_id).length)

// 加载数据
const loadData = async () => {
  if (!props.sheetId) return

  loading.value = true
  try {
    // 加载货源条目
    const itemsRes = await getVendorSheetItems(props.sheetId)
    items.value = (itemsRes.data?.items || itemsRes.items || []).map(item => ({
      ...item,
      selected_product_id: item.product_id || null, // 初始化为已匹配的产品ID
      editing: false,
      saving: false
    }))

    // 加载产品列表
    const productsRes = await getProducts()
    // 拦截器返回的是数组（如果标准格式）或原始对象
    products.value = Array.isArray(productsRes) ? productsRes : (productsRes.data || [])
  } catch (e) {
    console.error('加载数据失败', e)
  } finally {
    loading.value = false
  }
}

// 监听 sheetId 变化
watch(() => props.sheetId, (val) => {
  if (val && props.modelValue) {
    loadData()
  }
}, { immediate: true })

watch(() => props.modelValue, (val) => {
  if (val && props.sheetId) {
    loadData()
  }
})

// 处理产品选择变化
const handleProductChange = (row, productId) => {
  row.selected_product_id = productId
}

// 保存单个匹配
const saveMatch = async (row) => {
  if (!row.selected_product_id) return

  row.saving = true
  try {
    await updateVendorItem(row.id, { product_id: row.selected_product_id })
    
    // 更新本地状态
    const product = products.value.find(p => p.id === row.selected_product_id)
    row.product = product
    row.product_id = row.selected_product_id
    row.match_confidence = 1.0
    
    ElMessage.success('保存成功')
    emit('updated')
  } catch (e) {
    ElMessage.error('保存失败: ' + e.message)
  } finally {
    row.saving = false
  }
}

// 批量保存
const saveAllMatches = async () => {
  const toSave = items.value.filter(i => !i.product && i.selected_product_id)
  if (toSave.length === 0) {
    ElMessage.info('没有需要保存的匹配')
    return
  }

  savingAll.value = true
  let successCount = 0

  for (const row of toSave) {
    try {
      await updateVendorItem(row.id, { product_id: row.selected_product_id })
      const product = products.value.find(p => p.id === row.selected_product_id)
      row.product = product
      row.product_id = row.selected_product_id
      row.match_confidence = 1.0
      successCount++
    } catch (e) {
      console.error('保存失败', e)
    }
  }

  savingAll.value = false
  ElMessage.success(`成功保存 ${successCount} 条匹配`)
  emit('updated')
}

// 停用条目
const deactivateItem = async (row) => {
  try {
    await updateVendorItem(row.id, { is_active: false })
    row.is_active = false
    ElMessage.success('已删除')
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

const handleClose = () => {
  emit('updated') // 触发同步，无论是否有保存操作
  visible.value = false
}
</script>

<style scoped>
.matched-product {
  display: flex;
  align-items: center;
  gap: 8px;
}

.confidence {
  color: #909399;
  font-size: 12px;
}

.unmatched-product {
  display: flex;
  align-items: center;
}

.price-no-tax {
  font-weight: 600;
  color: #409eff;
}

.dialog-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.footer-actions {
  display: flex;
  gap: 12px;
}

.summary {
  color: #606266;
  font-size: 14px;
}
</style>
