<template>
  <div class="check-tasks">
    <van-nav-bar title="理货中心" left-arrow @click-left="onClickLeft" />

    <!-- 头部统计 -->
    <div class="header-card">
      <div class="metrics">
        <div class="metric-item">
          <div class="label">待理货任务</div>
          <div class="value">{{ tasks.length }}</div>
        </div>
        <div class="divider"></div>
        <div class="metric-item">
          <div class="label">今日已完成</div>
          <div class="value">0</div>
        </div>
      </div>
    </div>
    
    <div class="notice-bar-container">
       <van-notice-bar left-icon="info-o" text="请为发货后的批次更新实物照片，确保库存看板准确。" />
    </div>

    <div class="list-container">
      <van-list v-model:loading="loading" :finished="finished" finished-text="没有更多了" @load="onLoad">
        <div v-for="task in tasks" :key="task.id" class="card-item">
          <div class="card-header">
            <span class="card-title">批次: {{ task.batchNo || '未知批次' }}</span>
            <span class="card-status status-todo">待理货</span>
          </div>
          <div class="card-body">
            <div class="info-row">
              <span class="label">关联订单:</span>
              <span class="val">{{ task.orderNo || '-' }}</span>
            </div>
             <div class="info-row">
              <span class="label">任务说明:</span>
              <span class="val">{{ task.description || '发货理货确认' }}</span>
            </div>
            
            <div class="upload-section">
              <div class="upload-label">上传最新实物照:</div>
              <van-uploader v-model="fileList[task.id]" :name="task.id" :max-count="1" capture="camera" :after-read="afterRead" />
            </div>
          </div>
          <div class="card-footer">
            <van-button size="small" type="primary" block :disabled="!isUploaded(task.id)" @click="handleComplete(task.id)">
              {{ isUploaded(task.id) ? '确认完成理货' : '请先上传照片' }}
            </van-button>
          </div>
        </div>
      </van-list>
    </div>
    
    <van-empty v-if="tasks.length === 0 && !loading" description="暂无待办任务" />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { showSuccessToast, showFailToast } from 'vant'
import { getTaskList, completeTask } from '../api/task'
import { uploadFile } from '../api/common'

const onClickLeft = () => history.back()

const loading = ref(false)
const finished = ref(true)
const tasks = ref([])
const fileList = reactive({})
const uploadPaths = reactive({})

const onLoad = async () => {
  loading.value = true
  try {
    const list = await getTaskList()
    tasks.value = list
    // 初始化 fileList
    list.forEach(t => {
      if (!fileList[t.id]) fileList[t.id] = []
    })
  } catch (e) {
    console.error(e)
    showFailToast('加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  onLoad()
})

const afterRead = async (file, detail) => {
  const taskId = detail.name
  try {
    const res = await uploadFile(file.file)
    if (res.code === 200) {
      uploadPaths[taskId] = res.data.path
      showSuccessToast('上传成功')
    }
  } catch (e) {
    showFailToast('上传失败')
  }
}

const isUploaded = (taskId) => {
  return !!uploadPaths[taskId]
}

const handleComplete = async (taskId) => {
  const imagePath = uploadPaths[taskId]
  if (!imagePath) return

  try {
    await completeTask(taskId, { imagePath })
    showSuccessToast('理货完成')
    delete uploadPaths[taskId]
    delete fileList[taskId]
    onLoad()
  } catch (e) {
    console.error(e)
  }
}
</script>

<style scoped>
.check-tasks {
  padding-bottom: 20px;
  background-color: #f7f8fa;
  min-height: 100vh;
}

.header-card {
  background: linear-gradient(135deg, #1989fa, #0056b3);
  color: #fff;
  padding: 20px;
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

.notice-bar-container {
  margin-bottom: 10px;
}

.list-container {
  padding: 10px;
}

.card-item {
  background: #fff;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}

.card-title {
  font-weight: bold;
  font-size: 16px;
  color: #333;
}

.card-status {
  font-size: 12px;
  padding: 2px 6px;
  border-radius: 4px;
}

.status-todo { background: #fff8e1; color: #ff9800; }

.info-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 14px;
  color: #666;
}

.upload-section {
  margin-top: 15px;
  padding-top: 10px;
  border-top: 1px dashed #eee;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.upload-label {
  font-size: 14px;
  color: #333;
  font-weight: bold;
}

.card-footer {
  margin-top: 15px;
}
</style>
