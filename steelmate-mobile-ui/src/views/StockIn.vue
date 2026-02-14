<template>
  <div class="stock-in-container">
    <van-nav-bar title="视觉入库" left-text="返回" left-arrow @click-left="onClickLeft" />
    
    <!-- 头部引导 -->
    <div class="header-card">
      <div class="metrics">
        <div class="metric-item">
          <div class="label">今日入库 (笔)</div>
          <div class="value">0</div>
        </div>
        <div class="divider"></div>
        <div class="metric-item">
          <div class="label">今日吨数 (吨)</div>
          <div class="value">0.000</div>
        </div>
      </div>
    </div>

    <van-form @submit="onSubmit" class="form-container">
      <div class="form-card">
        <div class="card-title">1. 获取影像</div>
        <div class="upload-wrapper">
           <van-uploader 
              v-model="fileList" 
              :max-count="1" 
              capture="camera" 
              :after-read="afterRead"
              preview-size="80px"
              upload-text="拍照录入"
            />
            <div class="upload-tip">请拍摄包含清晰标签的货物照片</div>
        </div>
      </div>

      <div class="form-card">
        <div class="card-title">2. 货物详情</div>
        <van-cell-group inset>
          <van-field
            v-model="form.productName"
            is-link
            readonly
            label="标准品类"
            placeholder="点击选择品类"
            @click="showPicker = true"
            :rules="[{ required: true, message: '请选择品类' }]"
          />
          <van-field
            v-model="form.quantityPcs"
            type="digit"
            label="支数"
            placeholder="如：50"
            :rules="[{ required: true, message: '请输入支数' }]"
          />
          <van-field
            v-model="form.actualWeight"
            type="number"
            label="实重(吨)"
            placeholder="不填则自动计算理重"
          />
        </van-cell-group>
      </div>

      <div class="form-card">
        <div class="card-title">3. 价格与位置</div>
        <van-cell-group inset>
         <van-field
            v-model="form.barePrice"
            type="number"
            label="裸价"
            placeholder="请输入不含税单价"
            :rules="[{ required: true, message: '请输入裸价' }]"
          />
          <van-cell title="含税价(参考)" :value="taxedPrice" />
          <van-field
            v-model="form.locationNote"
            rows="2"
            autosize
            label="存放位置"
            type="textarea"
            placeholder="如：仓库A区左侧"
          />
        </van-cell-group>
      </div>

      <div class="submit-area">
        <van-button round block type="primary" native-type="submit" :loading="loading" class="submit-btn">
          确认入库
        </van-button>
      </div>
    </van-form>

    <van-popup v-model:show="showPicker" position="bottom">
      <van-picker
        :columns="columns"
        @confirm="onConfirmProduct"
        @cancel="showPicker = false"
      />
    </van-popup>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { showSuccessToast, showFailToast } from 'vant'
import { useRouter } from 'vue-router'
import axios from 'axios'
import { getProductList } from '../api/product'
import { stockIn } from '../api/stock'

const router = useRouter()
const loading = ref(false)
const showPicker = ref(false)
const fileList = ref([])
const columns = ref([])

const form = ref({
  productStandardId: '',
  productName: '',
  quantityPcs: '',
  actualWeight: '',
  barePrice: '',
  taxRate: '0.13',
  locationNote: '',
  imageTempPath: ''
})

const taxedPrice = computed(() => {
  if (!form.value.barePrice) return '0.00'
  const rate = parseFloat(form.value.taxRate) || 0.13
  return (parseFloat(form.value.barePrice) * (1 + rate)).toFixed(2)
})

const onClickLeft = () => {
  router.back()
}

const loadProducts = async () => {
  try {
    const res = await getProductList({ page: 1, size: 100 })
    let list = []
    if (res && res.records) {
      list = res.records
    } else if (Array.isArray(res)) {
      list = res
    }
    
    columns.value = list.map(item => ({
      text: `${item.name} ${item.spec} ${item.material}`,
      value: item.id
    }))
  } catch (error) {
    console.error('Failed to load products:', error)
    showFailToast('加载品类失败')
  }
}

const onConfirmProduct = ({ selectedOptions }) => {
  if (selectedOptions && selectedOptions[0]) {
    form.value.productName = selectedOptions[0].text
    form.value.productStandardId = selectedOptions[0].value
  }
  showPicker.value = false
}

const afterRead = async (file) => {
  const formData = new FormData()
  formData.append('file', file.file)
  
  try {
    const res = await axios.post('/api/v1/common/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
    if (res.data.code === 200) {
      form.value.imageTempPath = res.data.data.path
      showSuccessToast('图片上传成功')
    } else {
      showFailToast(res.data.message || '图片上传失败')
    }
  } catch (error) {
    console.error('Upload failed:', error)
    showFailToast('图片上传失败')
  }
}

const onSubmit = async () => {
  if (!form.value.productStandardId) {
    showFailToast('请选择品类')
    return
  }
  
  loading.value = true
  try {
    const submitData = {
      productStandardId: form.value.productStandardId,
      quantityPcs: parseInt(form.value.quantityPcs),
      actualWeight: form.value.actualWeight ? parseFloat(form.value.actualWeight) : null,
      barePrice: parseFloat(form.value.barePrice),
      taxRate: parseFloat(form.value.taxRate),
      locationNote: form.value.locationNote,
      imageTempPath: form.value.imageTempPath
    }

    await stockIn(submitData)
    showSuccessToast('入库成功')
    
    // Reset form
    form.value.productStandardId = ''
    form.value.productName = ''
    form.value.quantityPcs = ''
    form.value.actualWeight = ''
    form.value.barePrice = ''
    form.value.locationNote = ''
    form.value.imageTempPath = ''
    fileList.value = []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadProducts()
})
</script>

<style scoped>
.stock-in-container {
  padding-bottom: 50px;
  background-color: #f7f8fa;
  min-height: 100vh;
}

.header-card {
  background: linear-gradient(135deg, #1989fa, #0056b3);
  color: #fff;
  padding: 20px;
  margin-bottom: 10px;
}

.metrics {
  display: flex;
  justify-content: space-around;
  align-items: center;
}

.metric-item {
  text-align: center;
}

.metric-item .label {
  font-size: 12px;
  opacity: 0.8;
  margin-bottom: 5px;
}

.metric-item .value {
  font-size: 20px;
  font-weight: bold;
}

.divider {
  width: 1px;
  height: 30px;
  background-color: rgba(255, 255, 255, 0.3);
}

.form-container {
  padding: 10px;
}

.form-card {
  background: #fff;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.card-title {
  font-weight: bold;
  font-size: 16px;
  color: #333;
  margin-bottom: 15px;
  padding-left: 10px;
  border-left: 4px solid #1989fa;
}

.upload-wrapper {
  display: flex;
  align-items: center;
  padding: 10px;
}

.upload-tip {
  margin-left: 15px;
  font-size: 14px;
  color: #999;
}

.submit-area {
  margin: 20px 0;
  padding: 0 10px;
}

.submit-btn {
  box-shadow: 0 4px 12px rgba(25, 137, 250, 0.4);
}
</style>
