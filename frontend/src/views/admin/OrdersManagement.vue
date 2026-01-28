<template>
  <div class="orders-management">
    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm" class="filter-form">
        <el-form-item label="订单状态">
          <el-select v-model="filterForm.status" placeholder="全部" clearable>
            <el-option label="待处理" value="pending" />
            <el-option label="已锁货" value="locked" />
            <el-option label="发货中" value="shipping" />
            <el-option label="已完成" value="completed" />
            <el-option label="已取消" value="cancelled" />
          </el-select>
        </el-form-item>
        <el-form-item label="客户">
          <el-input v-model="filterForm.keyword" placeholder="客户名称" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadOrders">查询</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>订单列表</span>
          <el-button type="success" @click="exportData">导出Excel</el-button>
        </div>
      </template>

      <el-table :data="orders" stripe style="width: 100%" v-loading="loading">
        <el-table-column prop="order_no" label="订单号" width="180" />
        <el-table-column label="客户" width="180">
          <template #default="scope">
            {{ scope.row.customer?.company_name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="产品" min-width="200">
          <template #default="scope">
            <div v-for="item in scope.row.items" :key="item.id">
              {{ item.product?.name }} {{ item.product?.spec }} × {{ item.quantity_weight }}吨
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="total_amount" label="金额" width="120">
          <template #default="scope">
            ¥{{ scope.row.total_amount?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="paid_amount" label="已付" width="120">
          <template #default="scope">
            ¥{{ scope.row.paid_amount?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="statusType(scope.row.status)">
              {{ statusText(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="scope">
            {{ formatDate(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="viewDetail(scope.row)">详情</el-button>
            <el-button size="small" type="primary" @click="generateContract(scope.row)">合同</el-button>
            <el-button size="small" type="success" @click="generateOutbound(scope.row)">出库单</el-button>
            <el-button size="small" type="warning" @click="generateDispatch(scope.row)">派车单</el-button>
            <el-button 
              v-if="scope.row.total_amount > scope.row.paid_amount"
              size="small" 
              type="info" 
              @click="showPaymentDialog(scope.row)"
            >收款</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        class="pagination"
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.size"
        :page-sizes="[10, 20, 50, 100]"
        :total="pagination.total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="loadOrders"
        @current-change="loadOrders"
      />
    </el-card>

    <!-- 订单详情对话框 -->
    <el-dialog v-model="detailVisible" title="订单详情" width="700px">
      <div v-if="currentOrder">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="订单号">{{ currentOrder.order_no }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="statusType(currentOrder.status)">{{ statusText(currentOrder.status) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="客户">{{ currentOrder.customer?.company_name }}</el-descriptions-item>
          <el-descriptions-item label="联系人">{{ currentOrder.customer?.contact_name }}</el-descriptions-item>
          <el-descriptions-item label="总金额">¥{{ currentOrder.total_amount?.toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="已付金额">¥{{ currentOrder.paid_amount?.toFixed(2) }}</el-descriptions-item>
        </el-descriptions>
        
        <h4 style="margin-top: 20px;">产品明细</h4>
        <el-table :data="currentOrder.items" size="small">
          <el-table-column label="产品" prop="product.name" />
          <el-table-column label="规格" prop="product.spec" />
          <el-table-column label="数量(吨)" prop="quantity_weight" />
          <el-table-column label="单价" prop="unit_price" />
          <el-table-column label="小计" prop="subtotal" />
        </el-table>
      </div>
    </el-dialog>

    <!-- 收款对话框 -->
    <el-dialog v-model="paymentDialogVisible" title="记录收款" width="400px">
      <el-form :model="paymentForm" label-width="100px">
        <el-form-item label="订单号">
          {{ currentPaymentOrder?.order_no }}
        </el-form-item>
        <el-form-item label="欠款金额">
          <span style="color: #f56c6c; font-weight: bold;">
            ¥{{ ((currentPaymentOrder?.total_amount || 0) - (currentPaymentOrder?.paid_amount || 0)).toFixed(2) }}
          </span>
        </el-form-item>
        <el-form-item label="收款金额" required>
          <el-input-number v-model="paymentForm.amount" :min="0" :precision="2" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="付款方式">
          <el-select v-model="paymentForm.payment_method" style="width: 100%;">
            <el-option label="银行转账" value="bank" />
            <el-option label="现金" value="cash" />
            <el-option label="微信" value="wechat" />
            <el-option label="支付宝" value="alipay" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="paymentForm.remark" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="paymentDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitPayment">确认收款</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getOrders, generateContract as generateContractAPI, generateOutboundOrder, generateDispatchNote, createPayment } from '@/api'

const loading = ref(false)
const orders = ref([])
const detailVisible = ref(false)
const currentOrder = ref(null)
const paymentDialogVisible = ref(false)
const currentPaymentOrder = ref(null)

const paymentForm = reactive({
  amount: 0,
  payment_method: 'bank',
  remark: ''
})

const filterForm = reactive({
  status: '',
  keyword: ''
})

const pagination = reactive({
  page: 1,
  size: 20,
  total: 0
})

const statusMap = {
  pending: { text: '待处理', type: 'info' },
  locked: { text: '已锁货', type: 'warning' },
  shipping: { text: '发货中', type: 'primary' },
  completed: { text: '已完成', type: 'success' },
  cancelled: { text: '已取消', type: 'danger' }
}

const statusText = (status) => statusMap[status]?.text || status
const statusType = (status) => statusMap[status]?.type || 'info'

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const loadOrders = async () => {
  loading.value = true
  try {
    const result = await getOrders({
      status: filterForm.status,
      page: pagination.page,
      size: pagination.size
    })
    orders.value = result.data || []
    pagination.total = result.total || 0
  } catch (error) {
    ElMessage.error('加载订单失败')
  } finally {
    loading.value = false
  }
}

const resetFilter = () => {
  filterForm.status = ''
  filterForm.keyword = ''
  pagination.page = 1
  loadOrders()
}

const viewDetail = (order) => {
  currentOrder.value = order
  detailVisible.value = true
}

const generateContract = async (order) => {
  try {
    const result = await generateContractAPI({
      order_id: order.id,
      delivery_date: new Date().toISOString().split('T')[0],
      terms: '1. 质量符合国家标准\n2. 货到付款\n3. 运费由买方承担'
    })
    window.open(`/api${result.html_path}`)
    ElMessage.success('合同生成成功')
  } catch (error) {
    ElMessage.error('合同生成失败')
  }
}

const generateOutbound = async (order) => {
  try {
    const result = await generateOutboundOrder({
      order_id: order.id,
      delivery_date: new Date().toLocaleDateString('zh-CN'),
      remark: ''
    })
    window.open(`/api${result.html_path}`)
    ElMessage.success('出库单生成成功')
  } catch (error) {
    ElMessage.error('出库单生成失败')
  }
}

const generateDispatch = async (order) => {
  try {
    const result = await generateDispatchNote({
      order_id: order.id,
      delivery_date: new Date().toLocaleDateString('zh-CN'),
      remark: ''
    })
    window.open(`/api${result.html_path}`)
    ElMessage.success('派车单生成成功')
  } catch (error) {
    ElMessage.error('派车单生成失败')
  }
}

const showPaymentDialog = (order) => {
  currentPaymentOrder.value = order
  paymentForm.amount = order.total_amount - order.paid_amount
  paymentForm.payment_method = 'bank'
  paymentForm.remark = ''
  paymentDialogVisible.value = true
}

const submitPayment = async () => {
  if (paymentForm.amount <= 0) {
    ElMessage.warning('请输入收款金额')
    return
  }
  
  try {
    await createPayment(currentPaymentOrder.value.id, {
      amount: paymentForm.amount,
      payment_method: paymentForm.payment_method,
      payment_date: new Date().toISOString(),
      remark: paymentForm.remark
    })
    ElMessage.success('收款记录成功')
    paymentDialogVisible.value = false
    loadOrders()
  } catch (error) {
    ElMessage.error('收款记录失败')
  }
}

const exportData = () => {
  // 简单的CSV导出
  const headers = ['订单号', '客户', '金额', '已付', '状态', '创建时间']
  const rows = orders.value.map(o => [
    o.order_no,
    o.customer?.company_name || '',
    o.total_amount,
    o.paid_amount,
    statusText(o.status),
    formatDate(o.created_at)
  ])
  
  const csv = [headers.join(','), ...rows.map(r => r.join(','))].join('\n')
  const blob = new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `订单列表_${new Date().toLocaleDateString()}.csv`
  a.click()
  URL.revokeObjectURL(url)
  ElMessage.success('导出成功')
}

onMounted(() => {
  loadOrders()
})
</script>

<style scoped>
.filter-card {
  margin-bottom: 20px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination {
  margin-top: 20px;
  justify-content: flex-end;
}
</style>
