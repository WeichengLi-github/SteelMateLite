<template>
  <div class="finance-management">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="未收款订单" name="unpaid">
        <el-card>
          <el-table :data="unpaidOrders" stripe v-loading="loading">
            <el-table-column prop="order.order_no" label="订单号" width="180" />
            <el-table-column label="客户" width="180">
              <template #default="scope">
                {{ scope.row.order?.customer?.company_name || '-' }}
              </template>
            </el-table-column>
            <el-table-column label="订单金额" width="120">
              <template #default="scope">
                ¥{{ scope.row.order?.total_amount?.toFixed(2) }}
              </template>
            </el-table-column>
            <el-table-column label="已付金额" width="120">
              <template #default="scope">
                ¥{{ scope.row.order?.paid_amount?.toFixed(2) }}
              </template>
            </el-table-column>
            <el-table-column prop="unpaid_amount" label="欠款金额" width="120">
              <template #default="scope">
                <span style="color: #f56c6c; font-weight: bold;">
                  ¥{{ scope.row.unpaid_amount?.toFixed(2) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="创建时间" width="180">
              <template #default="scope">
                {{ formatDate(scope.row.order?.created_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120">
              <template #default="scope">
                <el-button size="small" type="primary" @click="recordPayment(scope.row.order)">
                  收款
                </el-button>
              </template>
            </el-table-column>
          </el-table>
          
          <div class="summary-row">
            <strong>欠款总计：</strong>
            <span class="total-unpaid">¥{{ totalUnpaid.toFixed(2) }}</span>
          </div>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="收款记录" name="history">
        <el-card>
          <el-table :data="paymentHistory" stripe v-loading="loadingHistory">
            <el-table-column prop="id" label="ID" width="80" />
            <el-table-column prop="order_id" label="订单ID" width="100" />
            <el-table-column prop="amount" label="金额" width="120">
              <template #default="scope">
                <span style="color: #67c23a; font-weight: bold;">
                  +¥{{ scope.row.amount?.toFixed(2) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column prop="payment_method" label="付款方式" width="120" />
            <el-table-column prop="payment_date" label="付款日期" width="180">
              <template #default="scope">
                {{ formatDate(scope.row.payment_date) }}
              </template>
            </el-table-column>
            <el-table-column prop="remark" label="备注" />
          </el-table>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <!-- 收款对话框 -->
    <el-dialog v-model="paymentDialogVisible" title="记录收款" width="400px">
      <el-form :model="paymentForm" label-width="100px">
        <el-form-item label="订单号">
          {{ currentOrder?.order_no }}
        </el-form-item>
        <el-form-item label="欠款金额">
          ¥{{ (currentOrder?.total_amount - currentOrder?.paid_amount)?.toFixed(2) }}
        </el-form-item>
        <el-form-item label="收款金额" required>
          <el-input-number v-model="paymentForm.amount" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="付款方式">
          <el-select v-model="paymentForm.payment_method">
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
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getUnpaidOrders, getPaymentHistory, createPayment } from '@/api'

const activeTab = ref('unpaid')
const loading = ref(false)
const loadingHistory = ref(false)
const unpaidOrders = ref([])
const paymentHistory = ref([])
const paymentDialogVisible = ref(false)
const currentOrder = ref(null)

const paymentForm = reactive({
  amount: 0,
  payment_method: 'bank',
  remark: ''
})

const totalUnpaid = computed(() => {
  return unpaidOrders.value.reduce((sum, o) => sum + (o.unpaid_amount || 0), 0)
})

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const loadUnpaidOrders = async () => {
  loading.value = true
  try {
    unpaidOrders.value = await getUnpaidOrders()
  } catch (error) {
    ElMessage.error('加载未收款订单失败')
  } finally {
    loading.value = false
  }
}

const loadPaymentHistory = async () => {
  loadingHistory.value = true
  try {
    paymentHistory.value = await getPaymentHistory()
  } catch (error) {
    ElMessage.error('加载收款记录失败')
  } finally {
    loadingHistory.value = false
  }
}

const recordPayment = (order) => {
  currentOrder.value = order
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
    await createPayment(currentOrder.value.id, {
      amount: paymentForm.amount,
      payment_method: paymentForm.payment_method,
      payment_date: new Date().toISOString(),
      remark: paymentForm.remark
    })
    ElMessage.success('收款记录成功')
    paymentDialogVisible.value = false
    loadUnpaidOrders()
    loadPaymentHistory()
  } catch (error) {
    ElMessage.error('收款记录失败')
  }
}

onMounted(() => {
  loadUnpaidOrders()
  loadPaymentHistory()
})
</script>

<style scoped>
.summary-row {
  margin-top: 20px;
  text-align: right;
  font-size: 16px;
}

.total-unpaid {
  color: #f56c6c;
  font-size: 24px;
  font-weight: bold;
  margin-left: 10px;
}
</style>
