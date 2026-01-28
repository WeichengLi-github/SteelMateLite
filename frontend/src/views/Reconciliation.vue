<template>
  <div class="reconciliation">
    <van-nav-bar title="同行对账" left-arrow @click-left="$router.back()" />

    <van-form @submit="onSubmit">
      <van-cell-group title="对账条件">
        <van-field
          v-model="peerName"
          readonly
          label="选择同行"
          placeholder="点击选择"
          required
          @click="showPeerPicker = true"
        />
        <van-field
          v-model="dateRangeText"
          readonly
          label="日期范围"
          placeholder="点击选择日期范围"
          required
          @click="showCalendar = true"
        />
      </van-cell-group>

      <div style="margin: 16px;">
        <van-button round block type="primary" native-type="submit" :loading="loading">
          生成对账链接
        </van-button>
      </div>
    </van-form>

    <van-action-sheet v-model:show="showResult" title="对账链接生成成功">
      <div class="result-content">
        <van-cell title="对账金额" :value="'¥' + result?.total_amount?.toFixed(2)" />
        <van-cell title="有效期至" :value="formatDate(result?.expires_at)" />
        <div class="link-box">
          <van-field
            v-model="shareUrl"
            readonly
            rows="2"
            type="textarea"
            label="链接分享"
          />
          <van-button size="small" type="primary" block @click="copyLink">复制链接</van-button>
        </div>
      </div>
    </van-action-sheet>

    <van-popup v-model:show="showPeerPicker" position="bottom">
      <van-picker
        :columns="peerList"
        @confirm="onPeerSelect"
        @cancel="showPeerPicker = false"
      />
    </van-popup>

    <van-calendar
      v-model:show="showCalendar"
      type="range"
      @confirm="onDateConfirm"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { generateReconciliationLink } from '@/api'
import { showToast, showSuccessToast } from 'vant'

const peerName = ref('')
const peerId = ref(null)
const dateRangeText = ref('')
const startDate = ref('')
const endDate = ref('')
const loading = ref(false)
const showPeerPicker = ref(false)
const showCalendar = ref(false)
const showResult = ref(false)
const result = ref(null)
const shareUrl = ref('')

const peerList = ref([
  { text: '测试同行A', value: 1 },
  { text: '测试同行B', value: 2 }
])

const onPeerSelect = ({ selectedValues, selectedOptions }) => {
  peerId.value = selectedValues[0]
  peerName.value = selectedOptions[0].text
  showPeerPicker.value = false
}

const onDateConfirm = (values) => {
  const [start, end] = values
  startDate.value = start.toISOString().split('T')[0]
  endDate.value = end.toISOString().split('T')[0]
  dateRangeText.value = `${startDate.value} 至 ${endDate.value}`
  showCalendar.value = false
}

const onSubmit = async () => {
  if (!peerId.value || !startDate.value) {
    showToast('请填写完整信息')
    return
  }

  loading.value = true
  try {
    const res = await generateReconciliationLink({
      peer_id: peerId.value,
      start_date: startDate.value,
      end_date: endDate.value
    })
    result.value = res
    shareUrl.value = `${window.location.origin}/reconciliation/view?token=${res.token}`
    showResult.value = true
    showSuccessToast('生成成功')
  } catch (error) {
    showToast('生成失败')
  } finally {
    loading.value = false
  }
}

const copyLink = () => {
  navigator.clipboard.writeText(shareUrl.value)
  showToast('内容已复制')
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString()
}
</script>

<style scoped>
.result-content {
  padding: 16px;
}
.link-box {
  margin-top: 16px;
  background: #f7f8fa;
  padding: 12px;
  border-radius: 8px;
}
</style>
