<template>
  <div class="inventory-summary">
    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="8">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-value">{{ productTypeCount }}</div>
          <div class="stat-label">产品类型</div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="stat-card" shadow="hover">
          <div class="stat-value">{{ totalSpecs }}</div>
          <div class="stat-label">规格种类</div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="stat-card locked" shadow="hover">
          <div class="stat-value">{{ totalLocked.toFixed(2) }}</div>
          <div class="stat-label">总锁定库存(吨)</div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 按类型分组展示 -->
    <el-card v-for="(specs, typeName) in groupedInventory" :key="typeName" class="type-card">
      <template #header>
        <div class="type-header">
          <span class="type-name">{{ typeName }}</span>
          <el-tag type="info">{{ Object.keys(specs).length }} 种规格</el-tag>
        </div>
      </template>

      <el-table :data="Object.values(specs)" stripe>
        <el-table-column label="规格" width="120">
          <template #default="scope">
            <span class="spec-name">{{ scope.row.spec }}</span>
          </template>
        </el-table-column>
        <el-table-column label="库存(吨)" width="120">
          <template #default="scope">
            {{ scope.row.totalWeight.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column label="锁定(吨)" width="120">
          <template #default="scope">
            <span :class="{ 'locked-weight': scope.row.lockedWeight > 0 }">
              {{ scope.row.lockedWeight.toFixed(2) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="可售(吨)" width="120">
          <template #default="scope">
            <span :class="{ 'low-stock': scope.row.availableWeight < 5 }">
              {{ scope.row.availableWeight.toFixed(2) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="批次数" width="100">
          <template #default="scope">
            {{ scope.row.batchCount }}
          </template>
        </el-table-column>
        <el-table-column label="平均成本" width="130">
          <template #default="scope">
            ¥{{ scope.row.avgCost.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column label="库存价值">
          <template #default="scope">
            ¥{{ (scope.row.totalWeight * scope.row.avgCost).toFixed(0) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-empty v-if="Object.keys(groupedInventory).length === 0 && !loading" description="暂无库存数据" />

    <!-- 导出按钮 -->
    <div class="actions" v-if="Object.keys(groupedInventory).length > 0">
      <el-button type="success" @click="exportData">导出Excel</el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getInventoryList } from '@/api'

const loading = ref(false)
const inventoryData = ref({ batches: [], total_locked: 0 })

// 产品类型数量
const productTypeCount = computed(() => {
  return Object.keys(groupedInventory.value).length
})

// 规格种类总数
const totalSpecs = computed(() => {
  let count = 0
  for (const specs of Object.values(groupedInventory.value)) {
    count += Object.keys(specs).length
  }
  return count
})

// 总锁定库存
const totalLocked = computed(() => {
  return inventoryData.value.total_locked || 0
})

// 按类型→规格分组库存
const groupedInventory = computed(() => {
  const batches = inventoryData.value.batches || []
  const grouped = {}
  
  for (const batch of batches) {
    const typeName = batch.Product?.name || '未知类型'
    const spec = batch.Product?.spec || '未知规格'
    
    if (!grouped[typeName]) {
      grouped[typeName] = {}
    }
    
    if (!grouped[typeName][spec]) {
      grouped[typeName][spec] = {
        spec,
        productId: batch.product_id,
        totalWeight: 0,
        lockedWeight: 0,
        availableWeight: 0,
        batchCount: 0,
        totalCost: 0
      }
    }
    
    const specData = grouped[typeName][spec]
    specData.totalWeight += batch.quantity_weight || 0
    specData.lockedWeight += batch.locked_weight || 0
    specData.availableWeight = specData.totalWeight - specData.lockedWeight
    specData.batchCount += 1
    specData.totalCost += (batch.batch_cost || 0) * (batch.quantity_weight || 0)
  }
  
  // 计算平均成本
  for (const specs of Object.values(grouped)) {
    for (const specData of Object.values(specs)) {
      specData.avgCost = specData.totalWeight > 0 
        ? specData.totalCost / specData.totalWeight 
        : 0
    }
  }
  
  return grouped
})

const loadInventory = async () => {
  loading.value = true
  try {
    // 不传product_id获取所有库存
    inventoryData.value = await getInventoryList()
  } catch (error) {
    ElMessage.error('加载库存失败')
  } finally {
    loading.value = false
  }
}

const exportData = () => {
  const headers = ['产品类型', '规格', '库存(吨)', '锁定(吨)', '可售(吨)', '批次数', '平均成本', '库存价值']
  const rows = []
  
  for (const [typeName, specs] of Object.entries(groupedInventory.value)) {
    for (const specData of Object.values(specs)) {
      rows.push([
        typeName,
        specData.spec,
        specData.totalWeight.toFixed(2),
        specData.lockedWeight.toFixed(2),
        specData.availableWeight.toFixed(2),
        specData.batchCount,
        specData.avgCost.toFixed(2),
        (specData.totalWeight * specData.avgCost).toFixed(0)
      ])
    }
  }
  
  const csv = [headers.join(','), ...rows.map(r => r.join(','))].join('\n')
  const blob = new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `库存汇总_${new Date().toLocaleDateString()}.csv`
  a.click()
  URL.revokeObjectURL(url)
  ElMessage.success('导出成功')
}

onMounted(() => {
  loadInventory()
})
</script>

<style scoped>
.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  text-align: center;
  padding: 20px 0;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #1989fa;
}

.stat-card.locked .stat-value {
  color: #e6a23c;
}

.stat-label {
  color: #666;
  margin-top: 8px;
}

.type-card {
  margin-bottom: 20px;
}

.type-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.type-name {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}

.spec-name {
  font-weight: 500;
}

.locked-weight {
  color: #e6a23c;
  font-weight: bold;
}

.low-stock {
  color: #f56c6c;
  font-weight: bold;
}

.actions {
  margin-top: 20px;
  text-align: right;
}
</style>
