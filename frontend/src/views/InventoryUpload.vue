<template>
  <div class="inventory-upload">
    <van-nav-bar 
      title="拍照入库" 
      left-arrow 
      @click-left="$router.back()"
    />

    <van-form @submit="onSubmit" ref="formRef">
      <!-- 产品选择 -->
      <van-cell-group title="产品信息">
        <ProductPicker
          v-model="form.product_id"
          required
          @select="onProductSelect"
        />
        
        <van-field
          v-model="form.quantity_pcs"
          type="digit"
          label="支数/件数"
          placeholder="请输入数量（可选）"
          :formatter="formatter"
        >
          <template #extra>
            <span class="field-tip">根据实际情况填写</span>
          </template>
        </van-field>
        
        <van-field
          v-model="form.quantity_weight"
          type="number"
          label="实际吨数"
          placeholder="请输入吨数"
          required
          :rules="[{ required: true, message: '请输入吨数' }, { validator: validateWeight, message: '吨数必须大于0' }]"
        >
          <template #extra v-if="selectedProduct && form.quantity_pcs">
            <span class="field-tip">
              理论重量: {{ calculateTheoreticalWeight }}吨
            </span>
          </template>
        </van-field>
        
        <van-field
          v-model="form.batch_cost"
          type="number"
          label="进货成本"
          placeholder="请输入成本(元/吨)"
          required
          :rules="[{ required: true, message: '请输入成本' }, { validator: validateCost, message: '成本必须大于0' }]"
        >
          <template #extra v-if="form.quantity_weight && form.batch_cost">
            <span class="field-tip">
              总成本: ¥{{ totalCost }}
            </span>
          </template>
        </van-field>
      </van-cell-group>

      <!-- 位置信息 -->
      <van-cell-group title="位置信息" class="mt-3">
        <van-field
          v-model="form.location_note"
          label="位置备注"
          type="textarea"
          placeholder="如：仓库A区3排"
          rows="2"
          maxlength="100"
          show-word-limit
        />
      </van-cell-group>

      <!-- 图片上传 -->
      <van-cell-group title="拍照上传" class="mt-3">
        <div class="upload-wrapper">
          <van-uploader
            v-model="fileList"
            multiple
            :max-count="5"
            :max-size="10 * 1024 * 1024"
            :after-read="afterRead"
            @oversize="onOversize"
            capture="environment"
          >
            <van-button icon="photograph" type="primary" size="large">
              拍照/选择图片
            </van-button>
          </van-uploader>
          <p class="upload-tip">最多5张，每张不超过10MB</p>
        </div>
      </van-cell-group>

      <!-- 提交按钮 -->
      <div class="submit-wrapper">
        <van-button 
          round 
          block 
          type="success" 
          native-type="submit" 
          :loading="uploading"
          :disabled="!canSubmit"
        >
          {{ uploading ? '正在上传...' : '提交入库' }}
        </van-button>
      </div>
    </van-form>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { uploadInventory } from '@/api'
import { showToast, showSuccessToast, showLoadingToast, closeToast } from 'vant'
import ProductPicker from '@/components/ProductPicker.vue'
import { formatAmount } from '@/utils/validators'

const router = useRouter()
const formRef = ref(null)
const fileList = ref([])
const uploading = ref(false)
const selectedProduct = ref(null)

const form = reactive({
  product_id: null,
  quantity_pcs: '',
  quantity_weight: '',
  batch_cost: '',
  location_note: ''
})

// 格式化输入
const formatter = (value) => value.replace(/[^\d]/g, '')

// 验证器
const validateWeight = (value) => parseFloat(value) > 0
const validateCost = (value) => parseFloat(value) > 0

// 计算属性
const calculateTheoreticalWeight = computed(() => {
  if (!selectedProduct.value || !form.quantity_pcs) return 0
  const weight = (selectedProduct.value.weight_per_unit * parseInt(form.quantity_pcs) * 6 / 1000).toFixed(3)
  return weight
})

const totalCost = computed(() => {
  const weight = parseFloat(form.quantity_weight) || 0
  const cost = parseFloat(form.batch_cost) || 0
  return formatAmount(weight * cost)
})

const canSubmit = computed(() => {
  return form.product_id && 
         form.quantity_weight > 0 && 
         form.batch_cost > 0 && 
         fileList.value.length > 0
})

// 事件处理
const onProductSelect = (product) => {
  selectedProduct.value = product
}

const afterRead = (file) => {
  file.status = 'done'
  file.message = ''
}

const onOversize = () => {
  showToast('图片大小不能超过10MB')
}

const onSubmit = async () => {
  if (!form.product_id) {
    showToast('请选择产品')
    return
  }
  
  if (!form.quantity_weight || parseFloat(form.quantity_weight) <= 0) {
    showToast('请输入正确的吨数')
    return
  }
  
  if (!form.batch_cost || parseFloat(form.batch_cost) <= 0) {
    showToast('请输入正确的成本')
    return
  }
  
  if (fileList.value.length === 0) {
    showToast('请至少上传一张图片')
    return
  }

  uploading.value = true
  showLoadingToast({
    message: '正在上传...',
    forbidClick: true,
    duration: 0
  })

  try {
    const formData = new FormData()
    formData.append('product_id', form.product_id)
    formData.append('quantity_pcs', form.quantity_pcs || 0)
    formData.append('quantity_weight', parseFloat(form.quantity_weight))
    formData.append('batch_cost', parseFloat(form.batch_cost))
    formData.append('location_note', form.location_note)

    fileList.value.forEach((item) => {
      if (item.file) {
        formData.append('images[]', item.file)
      }
    })

    await uploadInventory(formData)
    closeToast()
    showSuccessToast('入库成功')
    
    setTimeout(() => {
      router.back()
    }, 1000)
  } catch (error) {
    closeToast()
    showToast('入库失败：' + (error.message || '未知错误'))
  } finally {
    uploading.value = false
  }
}
</script>

<style scoped>
.inventory-upload {
  min-height: 100vh;
  background: #f5f5f5;
}

.mt-3 {
  margin-top: 12px;
}

.upload-wrapper {
  padding: 16px;
  text-align: center;
}

.upload-tip {
  color: #999;
  font-size: 12px;
  margin-top: 8px;
}

.field-tip {
  color: #1989fa;
  font-size: 12px;
}

.submit-wrapper {
  padding: 16px;
  background: white;
  margin-top: 12px;
}

:deep(.van-uploader__upload) {
  width: 100%;
}

:deep(.van-button--large) {
  width: 100%;
}
</style>
