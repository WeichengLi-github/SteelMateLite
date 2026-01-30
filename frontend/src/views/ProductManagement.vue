<template>
  <div class="product-management">
    <van-nav-bar title="产品管理" left-arrow @click-left="$router.back()">
      <template #right>
        <van-icon name="plus" size="20" style="margin-right: 16px" @click="showAddDialog = true" />
        <van-popover
          v-model:show="showActions"
          :actions="[{ text: '清空产品库', icon: 'delete-o', color: '#ee0a24' }]"
          @select="onSelectAction"
          placement="bottom-end"
        >
          <template #reference>
            <van-icon name="ellipsis" size="20" />
          </template>
        </van-popover>
      </template>
    </van-nav-bar>

    <van-search v-model="searchKeyword" placeholder="搜索产品名称或规格" @search="loadProducts" />

    <van-pull-refresh v-model="loading" @refresh="loadProducts">
      <van-empty v-if="products.length === 0 && !loading" description="暂无产品，点击右上角添加" />
      
      <van-cell-group v-else inset style="margin-top: 12px;">
        <van-cell 
          v-for="product in filteredProducts" 
          :key="product.id"
          :title="product.name" 
          :label="'规格: ' + product.spec"
          is-link
          @click="editProduct(product)"
        >
          <template #right-icon>
            <div style="display: flex; align-items: center;">
              <van-tag v-if="product.unit" plain type="primary" size="medium" style="margin-right: 12px">{{ product.unit }}</van-tag>
              <van-icon name="delete-o" size="18" color="#ee0a24" @click.stop="deleteProduct(product)" />
            </div>
          </template>
        </van-cell>
      </van-cell-group>
    </van-pull-refresh>

    <!-- 添加/编辑弹窗 -->
    <van-popup v-model:show="showAddDialog" position="bottom" round closeable style="padding: 20px;">
      <div class="form-title">{{ editingProduct ? '编辑产品' : '添加产品' }}</div>
      
      <van-form @submit="saveProduct">
        <van-cell-group inset>
          <van-field
            v-model="form.name"
            label="品名"
            placeholder="如：镀锌管、槽钢"
            :rules="[{ required: true, message: '请输入品名' }]"
          />
          <van-field
            v-model="form.spec"
            label="规格"
            placeholder="如：1.2寸 热圆、φ25"
            :rules="[{ required: true, message: '请输入规格' }]"
          />
          <van-field
            v-model="form.unit"
            label="单位"
            placeholder="如：吨、根"
          />
        </van-cell-group>
        
        <div style="margin: 16px;">
          <van-button round block type="primary" native-type="submit" :loading="saving">
            {{ editingProduct ? '保存修改' : '添加产品' }}
          </van-button>
        </div>
      </van-form>
    </van-popup>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { showSuccessToast, showConfirmDialog, showToast } from 'vant'
import * as api from '../api'

const loading = ref(false)
const saving = ref(false)
const products = ref([])
const searchKeyword = ref('')
const showAddDialog = ref(false)
const showActions = ref(false)
const editingProduct = ref(null)

const form = ref({
  name: '',
  spec: '',
  unit: '吨'
})

const filteredProducts = computed(() => {
  if (!searchKeyword.value) return products.value
  const kw = searchKeyword.value.toLowerCase()
  return products.value.filter(p => 
    p.name.toLowerCase().includes(kw) || 
    p.spec.toLowerCase().includes(kw)
  )
})

onMounted(() => {
  loadProducts()
})

async function loadProducts() {
  loading.value = true
  try {
    const res = await api.getProducts()
    products.value = Array.isArray(res) ? res : (res.data || [])
  } catch (e) {
    console.error('加载产品失败', e)
  } finally {
    loading.value = false
  }
}

function editProduct(product) {
  editingProduct.value = product
  form.value = {
    name: product.name,
    spec: product.spec,
    unit: product.unit || '吨'
  }
  showAddDialog.value = true
}

async function saveProduct() {
  saving.value = true
  try {
    if (editingProduct.value) {
      await api.updateProduct(editingProduct.value.id, form.value)
      showSuccessToast('修改成功')
    } else {
      await api.createProduct(form.value)
      showSuccessToast('添加成功')
    }
    showAddDialog.value = false
    editingProduct.value = null
    form.value = { name: '', spec: '', unit: '吨' }
    loadProducts()
  } catch (e) {
    showToast('保存失败: ' + e.message)
  } finally {
    saving.value = false
  }
}

async function deleteProduct(product) {
  try {
    await showConfirmDialog({
      title: '确认删除',
      message: `确定要删除 "${product.name} ${product.spec}" 吗？`
    })
    await api.deleteProduct(product.id)
    showSuccessToast('删除成功')
    loadProducts()
  } catch (e) {
    if (e !== 'cancel') {
      showToast('删除失败: ' + e.message)
    }
  }
}

function onSelectAction(action) {
  if (action.text === '清空产品库') {
    confirmClearProducts()
  }
}

async function confirmClearProducts() {
  try {
    await showConfirmDialog({
      title: '高危操作警告',
      message: '确定要清空所有产品数据吗？\n这将删除全部商品记录！\n(如果删除失败，可能因为有关联数据，请联系管理员)',
      confirmButtonColor: '#ee0a24'
    })
    
    // 第一次尝试普通删除（非强制）
    try {
        await api.clearProducts(false)
        showSuccessToast('产品库已清空，请重启服务以加载新种子数据')
        loadProducts()
    } catch (e) {
        // 捕获 API 返回的错误信息
        const errMsg = e.response?.data?.message || e.message
        
        // 如果提示需要强制删除
        if (errMsg && errMsg.includes('force=true')) {
             await showConfirmDialog({
                title: '存在关联数据',
                message: '无法直接删除：' + errMsg + '\n\n是否强制删除所有关联数据（订单、库存、行情）？\n此操作不可恢复！',
                confirmButtonColor: '#ee0a24'
            })
            await api.clearProducts(true)
            showSuccessToast('已强制清空所有数据，请重启服务')
            loadProducts()
        } else {
            throw e
        }
    }
  } catch (e) {
    if (e !== 'cancel') {
      showToast('清空失败: ' + (e.response?.data?.message || e.message))
    }
  }
}
</script>

<style scoped>
.product-management {
  min-height: 100vh;
  background: #f7f8fa;
}

.form-title {
  font-size: 18px;
  font-weight: bold;
  text-align: center;
  margin-bottom: 16px;
}
</style>
