<template>
  <div class="market-price-page">
    <!-- 顶部导航 -->
    <van-nav-bar
      title="每日行情"
      left-arrow
      @click-left="$router.back()"
    >
      <template #right>
        <van-icon name="chart-trending-o" size="20" @click="showTrend = true" />
      </template>
    </van-nav-bar>

    <!-- Tab切换 -->
    <van-tabs v-model:active="activeTab" sticky>
      <van-tab title="AI识别" name="ai" />
      <van-tab title="手动录入" name="manual" />
      <van-tab title="今日行情" name="today" />
      <van-tab title="价格趋势" name="trend" />
    </van-tabs>

    <!-- AI识别入口 -->
    <div v-if="activeTab === 'ai'" class="tab-content">
      <van-cell-group inset class="form-group">
        <van-cell title="供应商" is-link :value="selectedVendor?.name || '可选（AI会自动识别）'" @click="showVendorPicker = true" />
        <van-cell title="日期" is-link :value="priceDate" @click="showDatePicker = true" />
      </van-cell-group>

      <van-cell-group inset class="form-group ai-upload-area">
        <div class="ai-upload-content">
          <van-uploader
            :after-read="onImageUpload"
            :max-count="1"
            accept="image/*"
          >
            <div class="upload-trigger">
              <van-icon name="photograph" size="48" color="#1989fa" />
              <p>{{ parsing ? '正在识别...' : '点击上传供应商报价单图片' }}</p>
              <p class="upload-hint">支持 JPG、PNG 格式，AI 将自动识别价格信息</p>
            </div>
          </van-uploader>
        </div>
      </van-cell-group>

      <van-cell-group v-if="parseResult" inset class="form-group">
        <van-cell title="识别结果">
          <template #label>
            <div class="parse-result">
              识别到 {{ parseResult.prices?.length || 0 }} 条价格数据
              <van-button size="mini" type="success" @click="applyParseResult">应用并保存</van-button>
            </div>
          </template>
        </van-cell>
      </van-cell-group>
    </div>

    <!-- 手动录入 -->
    <div v-if="activeTab === 'manual'" class="tab-content">
      <van-cell-group inset class="form-group">
        <van-cell title="供应商" is-link :value="selectedVendor?.name || '请选择'" @click="showVendorPicker = true" />
        <van-cell title="日期" is-link :value="priceDate" @click="showDatePicker = true" />
      </van-cell-group>

      <van-cell-group inset class="form-group">
        <van-cell title="选择产品" is-link :value="selectedProduct?.name || '请选择'" @click="showProductPicker = true" />
        <van-field
          v-model="priceInput.price"
          type="number"
          label="价格"
          placeholder="元/吨"
        />
        <van-cell title="价格类型" is-link :value="priceTypeLabel" @click="showPriceTypePicker = true" />
        <van-field
          v-model="priceInput.remark"
          label="备注"
          placeholder="可选"
        />
      </van-cell-group>

      <div class="submit-btn">
        <van-button type="primary" block @click="submitPrice" :loading="submitting">
          保存价格
        </van-button>
      </div>

      <!-- 今日已录入预览 -->
      <van-cell-group v-if="todayPrices.length > 0" inset class="form-group">
        <van-cell title="今日已录入" :value="`${todayPrices.length} 条`" is-link @click="activeTab = 'today'" />
      </van-cell-group>
    </div>

    <!-- 今日行情（默认显示全部产品） -->
    <div v-if="activeTab === 'today'" class="tab-content">
      <!-- 级联筛选 -->
      <van-dropdown-menu>
        <van-dropdown-item v-model="filterCategory" :options="categoryOptions" @change="loadTodayPrices" />
        <van-dropdown-item v-model="filterProductId" :options="specOptions" @change="loadTodayPrices" />
      </van-dropdown-menu>

      <!-- 今日横向对比图 (仅当选择具体产品时显示) -->
      <div v-if="filterProductId && todayPrices.length > 0" class="chart-container" ref="todayChartRef" style="height: 300px; margin-top: 12px;"></div>

      <van-empty v-if="todayPrices.length === 0" description="暂无数据，请先录入价格" />

      <!-- 分组展示 -->
      <van-collapse v-else v-model="activeNames" style="margin-top: 12px;">
         <van-collapse-item v-for="group in groupedTodayPrices" :key="group.name" :title="group.name + ' (' + group.specs.length + '种规格)'" :name="group.name">
            <div v-for="specGroup in group.specs" :key="specGroup.spec" class="spec-group" style="padding: 0 0 10px 0;">
                <div style="font-weight: bold; padding: 8px 16px; background: #f7f8fa; font-size: 13px;">{{ specGroup.spec }}</div>
                <van-cell
                  v-for="price in specGroup.prices"
                  :key="price.id"
                  :title="price.vendor?.name"
                  :label="priceTypeMap[price.price_type]"
                >
                  <template #right-icon>
                    <span class="price-value">¥{{ price.price.toFixed(0) }}</span>
                  </template>
                </van-cell>
            </div>
         </van-collapse-item>
      </van-collapse>
    </div>

    <!-- 价格趋势 -->
    <div v-if="activeTab === 'trend'" class="tab-content">
      <van-dropdown-menu>
        <van-dropdown-item v-model="trendProductId" :options="productColumns" @change="loadTrend" placeholder="请选择产品" />
      </van-dropdown-menu>

      <van-empty v-if="!trendProductId" description="请选择产品查看趋势" />
      
      <div v-else class="trend-content">
        <!-- 历史趋势图 -->
        <div class="chart-container" ref="trendChartRef" style="height: 350px;"></div>

        <!-- 底部对比卡片 -->
        <van-cell-group v-if="compareData" inset class="compare-card">
          <van-cell title="库存成本对比" is-link arrow-direction="down" />
          <van-cell title="今日市场价" :value="`¥${compareData.market_price.toFixed(0)}/吨`" />
          <van-cell title="自有库存成本" :value="compareData.inventory_cost ? `¥${compareData.inventory_cost.toFixed(0)}/吨` : '暂无库存'" />
          <van-cell 
            v-if="compareData.inventory_cost"
            title="差价空间"
            :class="{ 'profit': compareData.has_profit_space, 'loss': !compareData.has_profit_space }"
          >
            <template #value>
              <span :style="{ color: compareData.has_profit_space ? '#07c160' : '#ee0a24' }">
                {{ compareData.has_profit_space ? '+' : '' }}¥{{ compareData.price_diff.toFixed(0) }}
                ({{ compareData.price_diff_rate.toFixed(1) }}%)
              </span>
            </template>
          </van-cell>
        </van-cell-group>
      </div>
    </div>

    <!-- 供应商选择器 -->
    <van-popup v-model:show="showVendorPicker" position="bottom">
      <div class="picker-header">
        <van-button size="small" type="primary" plain icon="plus" class="add-btn" @click="showAddVendorDialog = true">
          新建供应商
        </van-button>
      </div>
      <van-picker
        :columns="vendorColumns"
        @confirm="onVendorConfirm"
        @cancel="showVendorPicker = false"
        show-toolbar
        title="选择供应商"
      />
    </van-popup>

    <!-- 新建供应商弹窗 -->
    <van-dialog v-model:show="showAddVendorDialog" title="新建供应商" show-cancel-button @confirm="handleAddVendor">
      <van-form ref="addVendorForm">
        <van-cell-group inset>
          <van-field
            v-model="newVendorName"
            name="vendorName"
            label="名称"
            placeholder="请输入供应商名称"
            :rules="[{ required: true, message: '请输入名称' }]"
          />
        </van-cell-group>
      </van-form>
    </van-dialog>

    <!-- 日期选择器 -->
    <van-popup v-model:show="showDatePicker" position="bottom">
      <van-date-picker
        v-model="datePickerValue"
        @confirm="onDateConfirm"
        @cancel="showDatePicker = false"
        title="选择日期"
        :max-date="new Date()"
      />
    </van-popup>

    <!-- 产品选择器 -->
    <van-popup v-model:show="showProductPicker" position="bottom">
      <van-picker
        :columns="productColumns"
        @confirm="onProductConfirm"
        @cancel="showProductPicker = false"
        show-toolbar
        title="选择产品"
      />
    </van-popup>

    <!-- 价格类型选择器 -->
    <van-popup v-model:show="showPriceTypePicker" position="bottom">
      <van-picker
        :columns="priceTypeColumns"
        @confirm="onPriceTypeConfirm"
        @cancel="showPriceTypePicker = false"
        show-toolbar
        title="价格类型"
      />
    </van-popup>

    <!-- 价格趋势图弹窗 -->
    <van-popup v-model:show="showTrend" position="bottom" :style="{ height: '70%' }">
      <div class="trend-popup">
        <van-nav-bar title="价格趋势" left-text="关闭" @click-left="showTrend = false" />
        <div class="trend-filter">
          <van-dropdown-menu>
            <van-dropdown-item v-model="trendProductId" :options="productOptions" @change="loadTrend" />
            <van-dropdown-item v-model="trendDays" :options="daysOptions" @change="loadTrend" />
          </van-dropdown-menu>
        </div>
        <!-- 趋势图容器 -->
        <div ref="trendChart" class="trend-chart" style="height: 300px; margin-top: 20px;"></div>
      </div>
    </van-popup>

    <!-- AI 校对弹窗 (新) -->
    <VendorSheetReview
      v-model="showReviewDialog"
      :sheet-id="currentSheetId"
      @updated="onReviewComplete"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { showToast, showSuccessToast } from 'vant'
import * as api from '../api'
import * as echarts from 'echarts'
import { VendorSheetReview } from '../components'

// 状态
const activeTab = ref('ai')
const showReviewDialog = ref(false)
const currentSheetId = ref(null)
const parsing = ref(false)
const submitting = ref(false)
const parseResult = ref(null)

// 数据
const vendors = ref([])
const products = ref([])
const todayPrices = ref([])
const compareData = ref(null)
const activeNames = ref([]) // 折叠面板状态

// Chart Refs
const todayChartRef = ref(null)
const trendChartRef = ref(null)
let todayChart = null
let trendChart = null

// 选择器显示状态
const showVendorPicker = ref(false)
const showAddVendorDialog = ref(false)
const showDatePicker = ref(false)
const showProductPicker = ref(false)
const showPriceTypePicker = ref(false)
const showTrend = ref(false)

// 新建供应商
const newVendorName = ref('')

// 录入表单
const selectedVendor = ref(null)
const selectedProduct = ref(null)
// 默认使用今天（本地时间）
const today = new Date()
const year = today.getFullYear()
const month = String(today.getMonth() + 1).padStart(2, '0')
const day = String(today.getDate()).padStart(2, '0')
const priceDate = ref(`${year}-${month}-${day}`)
const datePickerValue = ref([
  new Date().getFullYear().toString(),
  (new Date().getMonth() + 1).toString().padStart(2, '0'),
  new Date().getDate().toString().padStart(2, '0')
])
const priceInput = ref({
  price: '',
  price_type: 'taxed',
  remark: ''
})

// 筛选
const filterCategory = ref('')
const filterProductId = ref('')
const trendProductId = ref('')

// 价格类型映射
const priceTypeMap = {
  'taxed': '含税价',
  'bare': '不含税'
}

const priceTypeColumns = [
  { text: '含税价', value: 'taxed' },
  { text: '不含税', value: 'bare' }
]



// 计算属性
const vendorColumns = computed(() => 
  vendors.value.map(v => ({ text: v.name, value: v.id }))
)

const productColumns = computed(() =>
  products.value.map(p => ({ text: `${p.name} ${p.spec}`, value: p.id }))
)

// 品类选项（一级筛选）
const categoryOptions = computed(() => {
  // 提取去重后的产品名称
  const names = [...new Set(products.value.map(p => p.name))]
  return [
    { text: '全部品类', value: '' },
    ...names.map(name => ({ text: name, value: name }))
  ]
})

// 规格选项（二级筛选）
const specOptions = computed(() => {
  let list = products.value
  if (filterCategory.value) {
    list = list.filter(p => p.name === filterCategory.value)
  }
  return [
    { text: '全部规格', value: '' },
    ...list.map(p => ({ text: `${p.spec}${p.name === filterCategory.value ? '' : ' (' + p.name + ')'}`, value: p.id }))
  ]
})

// 兼容旧的 productOptions，防止报错
const productOptions = computed(() => specOptions.value)

const priceTypeLabel = computed(() =>
  priceTypeMap[priceInput.value.price_type] || '请选择'
)

// 今日行情分组数据
const groupedTodayPrices = computed(() => {
  const groups = {}
  
  todayPrices.value.forEach(price => {
    // 优先使用产品名称分组
    const pName = price.product?.name || '未知品类'
    const pSpec = price.product?.spec || '未知规格'
    
    if (!groups[pName]) {
      groups[pName] = { name: pName, specs: {} }
    }
    
    // 二级分组：按规格+供应商？或者直接按规格
    // 这里的需求是：直观查看。
    // 我们按"规格"聚类：1.5寸热圆 -> [Vendor A, Vendor B]
    if (!groups[pName].specs[pSpec]) {
      groups[pName].specs[pSpec] = {
        spec: pSpec,
        productId: price.product_id,
        prices: []
      }
    }
    
    groups[pName].specs[pSpec].prices.push(price)
  })
  
  // 转换为数组
  return Object.values(groups).map(group => ({
    name: group.name,
    // 规格按名称排序
    specs: Object.values(group.specs).sort((a, b) => a.spec.localeCompare(b.spec))
  })).sort((a, b) => a.name.localeCompare(b.name))
})

// 初始化
onMounted(async () => {
  await Promise.all([loadVendors(), loadProducts()])
  loadTodayPrices()
})

// 加载供应商
async function loadVendors() {
  try {
    const res = await api.getVendors()
    // API 返回 { vendors: [...], count: n }，res 已经是 data
    vendors.value = res.vendors || res.data?.vendors || []
  } catch (e) {
    console.error('加载供应商失败', e)
  }
}

// 加载产品
async function loadProducts() {
  try {
    const res = await api.getProducts()
    // request.js 拦截器会解包 SuccessResponse 的 data，所以 res 直接就是数组
    if (Array.isArray(res)) {
      products.value = res
    } else {
      products.value = res.data || []
    }
  } catch (e) {
    console.error('加载产品失败', e)
  }
}

// 监听 Tab 切换，自动调整图表大小
watch(activeTab, (val) => {
  nextTick(() => {
    if (val === 'today') {
      loadTodayPrices()
    } else if (val === 'trend') {
      if (vendors.value.length > 0 && products.value.length > 0 && !trendProductId.value) {
         // 默认选中第一个产品
         trendProductId.value = products.value[0]?.id
         loadTrend()
      } else {
        resizeCharts()
      }
    }
  })
})

// 加载今日价格（支持全部产品 + 图表）
// 加载今日价格（支持全部产品 + 图表）
async function loadTodayPrices() {
  try {
    // filterProductId 为空字符串时表示"全部产品"
    const productId = filterProductId.value || ''
    const category = filterCategory.value || ''
    const res = await api.getMarketPrices(productId, priceDate.value, category)
    
    // API返回格式处理
    let prices = []
    if (res.prices) prices = res.prices
    else if (res.data && res.data.prices) prices = res.data.prices
    else if (Array.isArray(res)) prices = res // 极少数情况

    todayPrices.value = prices

    // 如果选择了特定产品，并且有数据，渲染横向对比图
    if (productId && prices.length > 0) {
      nextTick(() => renderTodayChart(prices))
    }
  } catch (e) {
    console.error('加载价格失败', e)
  }
}

// 渲染今日对比图
function renderTodayChart(prices) {
  if (!todayChartRef.value) return
  
  if (!todayChart) {
    todayChart = echarts.init(todayChartRef.value)
  }
  
  // 只展示前10条
  const displayData = prices.slice(0, 10)

  const vendors = displayData.map(p => p.vendor?.name || '未知')
  const values = displayData.map(p => p.price)

  const option = {
    title: {
      text: '今日各家报价对比',
      left: 'center',
      textStyle: { fontSize: 14 }
    },
    tooltip: { trigger: 'axis' },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    xAxis: { type: 'category', data: vendors, axisLabel: { interval: 0, rotate: 30 } },
    yAxis: { type: 'value', min: function(val) { return val.min - 50 } }, // 动态最小值
    series: [
      {
        data: values,
        type: 'bar',
        label: { show: true, position: 'top' },
        itemStyle: {
          color: function(params) {
            // 最低价标绿，最高价标红
            const min = Math.min(...values)
            const max = Math.max(...values)
            if (params.value === min) return '#07c160'
            if (params.value === max) return '#ee0a24'
            return '#1989fa'
          }
        }
      }
    ]
  }
  todayChart.setOption(option)
}

// 加载趋势数据
async function loadTrend() {
  if (!trendProductId.value) return

  try {
    console.log('开始加载趋势数据, ProductId:', trendProductId.value)
    
    // 并行请求：趋势数据 + 库存对比
    const [trendRes, compareRes] = await Promise.all([
      api.getPriceTrend(trendProductId.value, 30),
      api.getPriceCompare(trendProductId.value)
    ])
    
    console.log('趋势数据返回:', trendRes)
    
    compareData.value = compareRes.data || compareRes
    
    const trends = trendRes.data?.trends || trendRes.trends || {}
    const trendKeys = Object.keys(trends)
    console.log('解析后的 Trends Keys:', trendKeys)
    
    if (trendKeys.length === 0) {
      console.warn('ECharts警告: 没有趋势数据点')
    }

    nextTick(() => {
        console.log('渲染 Trend Chart, trendChartRef:', trendChartRef.value)
        renderTrendChart(trends)
    })

  } catch (e) {
    console.error('加载趋势失败', e)
    showToast('加载趋势失败')
  }
}

// 渲染历史趋势图
function renderTrendChart(trends) {
  if (!trendChartRef.value) return

  if (!trendChart) {
    trendChart = echarts.init(trendChartRef.value)
  }

  // 提取 Series
  const series = []
  const legendData = []
  let allDates = new Set()

  for (const [vendorName, dataPoints] of Object.entries(trends)) {
    legendData.push(vendorName)
    const data = dataPoints.map(p => {
      allDates.add(p.date)
      return [p.date, p.price]
    })
    
    series.push({
      name: vendorName,
      type: 'line',
      data: data,
      smooth: true,
      showSymbol: data.length < 20
    })
  }
  
  const dates = Array.from(allDates).sort()

  const option = {
    title: { text: '近30天价格走势', left: 'center', textStyle: { fontSize: 14 } },
    tooltip: { trigger: 'axis' },
    legend: { data: legendData, bottom: 0 },
    grid: { left: '3%', right: '4%', bottom: '15%', containLabel: true },
    xAxis: { type: 'category', data: dates },
    yAxis: { type: 'value', scale: true },
    series: series
  }
  
  trendChart.setOption(option, true)
}

function resizeCharts() {
  todayChart?.resize()
  trendChart?.resize()
}

// 窗口大小改变时重绘
window.addEventListener('resize', resizeCharts)
// 图片上传解析
async function onImageUpload(file) {
  parsing.value = true
  parseResult.value = null

  try {
    // 转Base64
    const reader = new FileReader()
    reader.onload = async (e) => {
      const base64 = e.target.result.split(',')[1]
      try {
        // 调用上传接口，后端会自动解析并保存
        // 如果已选择供应商，传 vendor_id
        const vendorId = selectedVendor.value ? selectedVendor.value.id : 0
        const res = await api.uploadVendorSheet({
          vendor_id: vendorId, // 0 表示未知，后端会尝试识别或创建
          image_base64: base64,
          tax_included: priceInput.value.price_type === 'taxed' // 默认假设
        })
        
        if (res.items_count > 0 || res.items?.length > 0) {
          showSuccessToast(`识别到 ${res.items_count || res.items.length} 条数据`)
          // 打开校对弹窗
          currentSheetId.value = res.sheet_id
          showReviewDialog.value = true
        } else {
          showToast('未能识别到有效价格')
        }
      } catch (err) {
        showToast('解析失败: ' + (err.response?.data?.error || err.message))
      } finally {
        parsing.value = false
      }
    }
    reader.readAsDataURL(file.file)
  } catch (e) {
    parsing.value = false
    showToast('上传失败')
  }
}

// 校对完成后刷新并同步到今日行情
async function onReviewComplete() {
  // 1. 获取完整的报价单数据
  if (!currentSheetId.value) return
  
  try {
    const res = await api.getVendorSheetItems(currentSheetId.value)
    const items = res.data?.items || res.items || []
    
    // 2. 筛选已匹配且有效的产品
    const matchedItems = items.filter(i => i.product_id && i.is_active !== false)
    
    if (matchedItems.length === 0) {
       loadTodayPrices()
       showReviewDialog.value = false
       return
    }

    // 3. 获取公共字段
    const vendorId = matchedItems[0]?.sheet?.vendor_id || selectedVendor.value?.id
    const currentPriceType = priceInput.value.price_type || 'hot_rolled'
    const defaultDate = priceDate.value || new Date().toISOString().split('T')[0]
    
    if (!vendorId) {
      console.error('无法确定供应商ID')
      showToast('无法确定供应商')
      loadTodayPrices()
      showReviewDialog.value = false
      return
    }

    // 4. 构建批量市场价格数据（符合后端 BatchMarketPriceInput 格式）
    const batchRequest = {
      vendor_id: vendorId,
      price_date: defaultDate,
      prices: matchedItems.map(item => ({
        product_id: item.product_id,
        vendor_id: vendorId,
        price_date: defaultDate,
        price_type: currentPriceType,
        price: parseFloat(item.price) || 0,
        remark: 'AI识别导入'
      }))
    }

    // 5. 提交批量保存
    if (batchRequest.prices.length > 0) {
      await api.batchCreatePrices(batchRequest)
      showSuccessToast(`已同步 ${batchRequest.prices.length} 条数据到今日行情`)
      // 自动切换到今日行情Tab
      activeTab.value = 'today'
    }
    
  } catch (e) {
    console.error('同步行情数据失败', e)
    showToast('同步数据失败: ' + (e.response?.data?.error || e.message))
  }

  loadTodayPrices()
  showReviewDialog.value = false
}

// 应用识别结果 - 全自动保存（使用AI提取的供应商和产品信息）
async function applyParseResult() {
  if (!parseResult.value?.prices?.length) {
    showToast('没有可保存的价格数据')
    return
  }

  submitting.value = true
  
  try {
    // 1. 自动处理供应商：使用AI识别的vendor_name
    let vendorId = null
    const aiVendorName = parseResult.value.vendor_name
    
    if (aiVendorName) {
      // 先查找是否已存在该供应商
      let existingVendor = vendors.value.find(v => 
        v.name === aiVendorName || v.name.includes(aiVendorName) || aiVendorName.includes(v.name)
      )
      
      if (!existingVendor) {
        // 自动创建新供应商
        try {
          const res = await api.createVendor({ name: aiVendorName })
          existingVendor = res.vendor
          await loadVendors() // 刷新列表
          showSuccessToast(`已自动创建供应商: ${aiVendorName}`)
        } catch (e) {
          console.error('创建供应商失败', e)
        }
      }
      
      if (existingVendor) {
        vendorId = existingVendor.id
      }
    }
    
    // 如果AI没识别到供应商，使用用户手动选择的
    if (!vendorId && selectedVendor.value) {
      vendorId = selectedVendor.value.id
    }
    
    if (!vendorId) {
      showToast('无法确定供应商，请先选择一个供应商')
      submitting.value = false
      return
    }

    // 2. 构建批量价格数据（同时保存含税和不含税价格）
    const matchedPrices = []
    const unmatchedSpecs = []
    const priceDate = parseResult.value.price_date || new Date().toISOString().split('T')[0]

    for (const p of parseResult.value.prices) {
      // 根据产品名称+规格匹配产品库
      const product = products.value.find(prod => {
        const nameMatch = p.product_name && (
          prod.name === p.product_name || 
          prod.name.includes(p.product_name) || 
          p.product_name.includes(prod.name)
        )
        const specMatch = p.spec && (
          prod.spec === p.spec || 
          prod.spec?.includes(p.spec) || 
          p.spec.includes(prod.spec)
        )
        return nameMatch || specMatch
      })
      
      if (product) {
        // 含税价
        if (p.taxed_price != null) {
          matchedPrices.push({
            product_id: product.id,
            vendor_id: vendorId,
            price_date: priceDate,
            price_type: 'taxed',
            price: parseFloat(p.taxed_price)
          })
        }
        // 不含税价
        if (p.bare_price != null) {
          matchedPrices.push({
            product_id: product.id,
            vendor_id: vendorId,
            price_date: priceDate,
            price_type: 'bare',
            price: parseFloat(p.bare_price)
          })
        }
        // 兼容旧格式（单一price字段）
        if (p.price != null && p.taxed_price == null && p.bare_price == null) {
          matchedPrices.push({
            product_id: product.id,
            vendor_id: vendorId,
            price_date: priceDate,
            price_type: p.price_type || 'taxed',
            price: parseFloat(p.price)
          })
        }
      } else {
        unmatchedSpecs.push(`${p.product_name || ''}${p.spec || ''}`)
      }
    }

    if (matchedPrices.length === 0) {
      showToast(`无法匹配任何产品: ${unmatchedSpecs.slice(0,3).join(', ')}`)
      submitting.value = false
      return
    }

    // 3. 批量保存
    await api.batchCreatePrices({ prices: matchedPrices })
    showSuccessToast(`成功保存 ${matchedPrices.length} 条价格记录`)
    
    if (unmatchedSpecs.length > 0) {
      setTimeout(() => {
        showToast(`${unmatchedSpecs.length} 条未匹配: ${unmatchedSpecs.slice(0,2).join(', ')}...`)
      }, 1500)
    }
    
    parseResult.value = null
    loadTodayPrices()
    
  } catch (e) {
    showToast('保存失败: ' + e.message)
  } finally {
    submitting.value = false
  }
}

// 提交价格
async function submitPrice() {
  if (!selectedVendor.value) {
    showToast('请选择供应商')
    return
  }
  if (!selectedProduct.value) {
    showToast('请选择产品')
    return
  }
  if (!priceInput.value.price) {
    showToast('请输入价格')
    return
  }

  submitting.value = true
  try {
    await api.createPrice({
      product_id: selectedProduct.value.id,
      vendor_id: selectedVendor.value.id,
      price_date: priceDate.value,
      price_type: priceInput.value.price_type,
      price: parseFloat(priceInput.value.price),
      remark: priceInput.value.remark
    })
    showSuccessToast('保存成功')
    priceInput.value.price = ''
    priceInput.value.remark = ''
    loadTodayPrices()
  } catch (e) {
    showToast('保存失败: ' + e.message)
  } finally {
    submitting.value = false
  }
}

// 新建供应商
async function handleAddVendor() {
  if (!newVendorName.value) return
  
  try {
    const res = await api.createVendor({ name: newVendorName.value })
    showSuccessToast('供应商创建成功')
    newVendorName.value = ''
    
    // 刷新列表并选中新建项
    await loadVendors()
    const newVendor = res.data.vendor
    if (newVendor) {
      selectedVendor.value = newVendor
    }
    showVendorPicker.value = false
  } catch (e) {
    showToast('创建失败: ' + (e.response?.data?.error || e.message))
  }
}

// 选择器确认
function onVendorConfirm({ selectedOptions }) {
  selectedVendor.value = vendors.value.find(v => v.id === selectedOptions[0].value)
  showVendorPicker.value = false
}

function onDateConfirm({ selectedValues }) {
  priceDate.value = selectedValues.join('-')
  showDatePicker.value = false
}

function onProductConfirm({ selectedOptions }) {
  selectedProduct.value = products.value.find(p => p.id === selectedOptions[0].value)
  showProductPicker.value = false
}

function onPriceTypeConfirm({ selectedOptions }) {
  priceInput.value.price_type = selectedOptions[0].value
  showPriceTypePicker.value = false
}

// 监听趋势弹窗
watch(showTrend, (val) => {
  if (val && trendProductId.value) {
    loadTrend()
  }
})
</script>

<style scoped>
.market-price-page {
  min-height: 100vh;
  background: #f7f8fa;
  padding-bottom: 60px;
}

.tab-content {
  padding: 12px;
}

.form-group {
  margin-bottom: 12px;
}

.submit-btn {
  padding: 16px;
}

.price-value {
  color: #ee0a24;
  font-weight: bold;
  font-size: 16px;
}

.parse-result {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.compare-card {
  margin-top: 12px;
}

.trend-popup {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.trend-filter {
  flex-shrink: 0;
}

.trend-chart {
  flex: 1;
  min-height: 300px;
}

.picker-header {
  padding: 10px 16px;
  display: flex;
  justify-content: flex-end;
  background-color: #fff;
  border-bottom: 1px solid #f5f6f7;
}

/* AI 上传区域样式 */
.ai-upload-area {
  background: #fff;
}

.ai-upload-content {
  padding: 20px;
  display: flex;
  justify-content: center;
}

.upload-trigger {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  border: 2px dashed #dcdee0;
  border-radius: 12px;
  background: linear-gradient(135deg, #f0f7ff 0%, #e8f4ff 100%);
  cursor: pointer;
  transition: all 0.3s ease;
  width: 100%;
  max-width: 300px;
}

.upload-trigger:hover {
  border-color: #1989fa;
  background: linear-gradient(135deg, #e8f4ff 0%, #d0e8ff 100%);
}

.upload-trigger p {
  margin: 12px 0 0;
  font-size: 14px;
  color: #323233;
}

.upload-trigger .upload-hint {
  margin-top: 8px;
  font-size: 12px;
  color: #969799;
}
</style>
