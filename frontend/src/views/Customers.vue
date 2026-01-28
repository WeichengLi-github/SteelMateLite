<template>
  <div class="customers">
    <van-nav-bar title="客户管理" left-arrow @click-left="$router.back()">
      <template #right>
        <van-icon name="plus" @click="$router.push('/customers/create')" />
      </template>
    </van-nav-bar>

    <van-search v-model="keyword" placeholder="搜索客户" @search="onSearch" />

    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list>
        <van-cell 
          v-for="customer in customerList" 
          :key="customer.id"
          :title="customer.company_name"
          :label="customer.phone"
          :value="customer.contact_name"
        />
      </van-list>
    </van-pull-refresh>

    <van-empty v-if="customerList.length === 0" description="暂无客户" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getCustomers } from '@/api'
import { showToast } from 'vant'

const keyword = ref('')
const refreshing = ref(false)
const customerList = ref([])

const loadCustomers = async () => {
  try {
    customerList.value = await getCustomers(keyword.value)
  } catch (error) {
    showToast('加载客户失败')
  } finally {
    refreshing.value = false
  }
}

const onSearch = () => {
  loadCustomers()
}

const onRefresh = () => {
  loadCustomers()
}

onMounted(() => {
  loadCustomers()
})
</script>

<style scoped>
.customers {
  min-height: 100vh;
}
</style>
