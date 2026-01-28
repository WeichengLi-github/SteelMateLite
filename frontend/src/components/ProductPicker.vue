<template>
  <div class="product-picker">
    <van-field
      v-model="displayValue"
      readonly
      :label="label"
      :placeholder="placeholder"
      :required="required"
      @click="showPicker = true"
    />
    
    <van-popup v-model:show="showPicker" position="bottom" round>
      <div class="picker-header">
        <div v-if="currentLevel === 'spec'" class="back-btn" @click="goBack">
          <van-icon name="arrow-left" /> 返回选类型
        </div>
        <van-search 
          v-model="searchKeyword" 
          :placeholder="currentLevel === 'type' ? '搜索产品类型' : '搜索规格'" 
          show-action
        >
          <template #action>
            <div @click="showPicker = false">取消</div>
          </template>
        </van-search>
      </div>
      
      <!-- 第一级：产品类型 -->
      <div v-if="currentLevel === 'type'" class="product-list">
        <van-cell-group>
          <van-cell
            v-for="type in filteredTypes"
            :key="type"
            :title="type"
            :label="`${getTypeCount(type)} 种规格`"
            is-link
            @click="selectType(type)"
          >
            <template #icon>
              <van-icon name="apps-o" color="#1989fa" class="type-icon" />
            </template>
          </van-cell>
        </van-cell-group>
        
        <van-empty v-if="filteredTypes.length === 0" description="未找到匹配类型" />
      </div>
      
      <!-- 第二级：具体规格 -->
      <div v-else class="product-list">
        <div class="current-type">
          <van-tag type="primary" size="large">{{ selectedType }}</van-tag>
        </div>
        
        <van-cell-group>
          <van-cell
            v-for="product in filteredSpecs"
            :key="product.id"
            :title="product.spec"
            :label="`理论重量: ${product.weight_per_unit}kg/米`"
            clickable
            @click="selectProduct(product)"
          >
            <template #right-icon>
              <van-icon v-if="modelValue === product.id" name="success" color="#1989fa" />
            </template>
          </van-cell>
        </van-cell-group>
        
        <van-empty v-if="filteredSpecs.length === 0" description="未找到匹配规格" />
      </div>
    </van-popup>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { getProducts } from '@/api'
import { showToast } from 'vant'

const props = defineProps({
  modelValue: {
    type: [Number, null],
    default: null
  },
  label: {
    type: String,
    default: '钢材规格'
  },
  placeholder: {
    type: String,
    default: '点击选择产品'
  },
  required: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue', 'select'])

const showPicker = ref(false)
const searchKeyword = ref('')
const products = ref([])
const loading = ref(false)
const currentLevel = ref('type') // 'type' or 'spec'
const selectedType = ref('')

// 获取所有产品类型（去重）
const productTypes = computed(() => {
  const types = [...new Set(products.value.map(p => p.name))]
  return types.sort()
})

// 过滤后的类型列表
const filteredTypes = computed(() => {
  if (!searchKeyword.value) return productTypes.value
  const keyword = searchKeyword.value.toLowerCase()
  return productTypes.value.filter(t => t.toLowerCase().includes(keyword))
})

// 过滤后的规格列表
const filteredSpecs = computed(() => {
  let specs = products.value.filter(p => p.name === selectedType.value)
  if (searchKeyword.value) {
    const keyword = searchKeyword.value.toLowerCase()
    specs = specs.filter(p => p.spec.toLowerCase().includes(keyword))
  }
  return specs
})

// 获取某类型下的规格数量
const getTypeCount = (type) => {
  return products.value.filter(p => p.name === type).length
}

// 显示值
const displayValue = computed(() => {
  if (!props.modelValue) return ''
  const product = products.value.find(p => p.id === props.modelValue)
  return product ? `${product.name} ${product.spec}` : ''
})

const loadProducts = async () => {
  if (products.value.length > 0) return
  
  loading.value = true
  try {
    products.value = await getProducts()
  } catch (error) {
    showToast('加载产品列表失败')
  } finally {
    loading.value = false
  }
}

const selectType = (type) => {
  selectedType.value = type
  currentLevel.value = 'spec'
  searchKeyword.value = ''
}

const goBack = () => {
  currentLevel.value = 'type'
  selectedType.value = ''
  searchKeyword.value = ''
}

const selectProduct = (product) => {
  emit('update:modelValue', product.id)
  emit('select', product)
  showPicker.value = false
  searchKeyword.value = ''
  // 重置到类型选择
  currentLevel.value = 'type'
  selectedType.value = ''
}

// 打开弹窗时重置状态
watch(showPicker, (newVal) => {
  if (newVal) {
    currentLevel.value = 'type'
    selectedType.value = ''
    searchKeyword.value = ''
  }
})

onMounted(() => {
  loadProducts()
})
</script>

<style scoped>
.picker-header {
  position: sticky;
  top: 0;
  background: white;
  z-index: 1;
}

.back-btn {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  color: #1989fa;
  font-size: 14px;
  cursor: pointer;
  border-bottom: 1px solid #eee;
}

.back-btn .van-icon {
  margin-right: 4px;
}

.product-list {
  max-height: 50vh;
  overflow-y: auto;
}

.type-icon {
  margin-right: 10px;
  font-size: 20px;
}

.current-type {
  padding: 12px 16px;
  background: #f7f8fa;
}
</style>
