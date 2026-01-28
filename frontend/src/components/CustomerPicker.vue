<template>
  <div class="customer-picker">
    <van-field
      v-model="displayValue"
      readonly
      :label="label"
      :placeholder="placeholder"
      :required="required"
      @click="showPicker = true"
    >
      <template #button v-if="showAddButton">
        <van-button size="small" type="primary" @click.stop="goToCreate">新建</van-button>
      </template>
    </van-field>
    
    <van-popup v-model:show="showPicker" position="bottom" round>
      <div class="picker-header">
        <van-search v-model="searchKeyword" placeholder="搜索客户名称/电话" show-action>
          <template #action>
            <div @click="showPicker = false">取消</div>
          </template>
        </van-search>
      </div>
      
      <div class="customer-list">
        <van-cell-group>
          <van-cell
            v-for="customer in filteredCustomers"
            :key="customer.id"
            :title="customer.company_name"
            :label="`${customer.contact_name || ''} ${customer.phone || ''}`"
            clickable
            @click="selectCustomer(customer)"
          >
            <template #right-icon>
              <van-icon v-if="modelValue === customer.id" name="success" color="#1989fa" />
            </template>
          </van-cell>
        </van-cell-group>
        
        <van-empty v-if="filteredCustomers.length === 0" description="未找到客户">
          <van-button size="small" type="primary" @click="goToCreate">新建客户</van-button>
        </van-empty>
      </div>
    </van-popup>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { getCustomers } from '@/api'
import { showToast } from 'vant'

const props = defineProps({
  modelValue: {
    type: [Number, null],
    default: null
  },
  label: {
    type: String,
    default: '选择客户'
  },
  placeholder: {
    type: String,
    default: '点击选择客户'
  },
  required: {
    type: Boolean,
    default: false
  },
  showAddButton: {
    type: Boolean,
    default: true
  }
})

const emit = defineEmits(['update:modelValue', 'select'])

const router = useRouter()
const showPicker = ref(false)
const searchKeyword = ref('')
const customers = ref([])
const loading = ref(false)

const displayValue = computed(() => {
  if (!props.modelValue) return ''
  const customer = customers.value.find(c => c.id === props.modelValue)
  return customer ? customer.company_name : ''
})

const filteredCustomers = computed(() => {
  if (!searchKeyword.value) return customers.value
  const keyword = searchKeyword.value.toLowerCase()
  return customers.value.filter(c => 
    c.company_name?.toLowerCase().includes(keyword) || 
    c.contact_name?.toLowerCase().includes(keyword) ||
    c.phone?.includes(searchKeyword.value)
  )
})

const loadCustomers = async () => {
  loading.value = true
  try {
    customers.value = await getCustomers()
  } catch (error) {
    showToast('加载客户列表失败')
  } finally {
    loading.value = false
  }
}

const selectCustomer = (customer) => {
  emit('update:modelValue', customer.id)
  emit('select', customer)
  showPicker.value = false
  searchKeyword.value = ''
}

const goToCreate = () => {
  showPicker.value = false
  router.push('/customers/create')
}

// 组件激活时刷新客户列表
const refresh = () => {
  loadCustomers()
}

defineExpose({ refresh })

onMounted(() => {
  loadCustomers()
})
</script>

<style scoped>
.picker-header {
  position: sticky;
  top: 0;
  background: white;
  z-index: 1;
}

.customer-list {
  max-height: 50vh;
  overflow-y: auto;
}
</style>
