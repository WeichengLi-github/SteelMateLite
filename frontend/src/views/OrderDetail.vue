<template>
  <div class="order-detail">
    <van-nav-bar title="订单详情" left-arrow @click-left="$router.back()" />

    <van-cell-group title="订单信息" v-if="order">
      <van-cell title="订单号" :value="order.order_no" />
      <van-cell title="状态">
        <template #value>
          <van-tag :type="getStatusType(order.status)">
            {{ getStatusText(order.status) }}
          </van-tag>
        </template>
      </van-cell>
      <van-cell title="客户" :value="order.customer?.company_name" />
      <van-cell title="联系电话" :value="order.customer?.phone || '-'" />
      <van-cell title="订单金额" :value="'¥' + order.total_amount?.toFixed(2)" />
      <van-cell title="已付金额" :value="'¥' + order.paid_amount?.toFixed(2)" />
      <van-cell title="待收金额" :value="'¥' + ((order.total_amount || 0) - (order.paid_amount || 0)).toFixed(2)" value-class="unpaid-amount" />
      <van-cell title="创建时间" :value="formatDate(order.created_at)" />
    </van-cell-group>

    <van-cell-group title="订单明细" v-if="order?.items">
      <van-cell 
        v-for="item in order.items" 
        :key="item.id"
        :title="item.product?.name + ' ' + item.product?.spec"
        :label="`数量：${item.quantity_weight}吨 | 单价：¥${item.unit_price}`"
        :value="'¥' + item.subtotal?.toFixed(2)"
      />
    </van-cell-group>

    <!-- 物流操作 -->
    <van-cell-group title="物流操作" v-if="order && order.status !== 'cancelled'">
      <van-cell title="生成出库单" is-link @click="handleGenerateOutbound" />
      <van-cell title="生成派车单" is-link @click="handleGenerateDispatch" />
    </van-cell-group>

    <!-- 收款管理 -->
    <van-cell-group title="收款管理" v-if="order && order.status !== 'cancelled'">
      <van-cell title="记录收款" is-link @click="showPaymentDialog = true" />
    </van-cell-group>

    <div style="margin: 16px;" v-if="order">
      <van-space direction="vertical" fill>
        <van-button 
          v-if="order.status !== 'cancelled' && order.status !== 'pending'"
          round block type="primary" 
          @click="handleGenerateContract"
          :loading="generatingContract"
        >
          生成购销合同
        </van-button>

        <!-- 锁货状态：可以确认发货 -->
        <van-button
          v-if="order.status === 'locked'"
          round block type="success"
          @click="handleUpdateStatus('shipping')"
        >
          确认发货
        </van-button>

        <!-- 发货中状态：可以确认已送达 -->
        <van-button
          v-if="order.status === 'shipping'"
          round block type="success"
          @click="handleUpdateStatus('shipped')"
        >
          确认已发（货物已送达）
        </van-button>

        <!-- 已发货状态：可以确认完成 -->
        <van-button
          v-if="order.status === 'shipped'"
          round block type="success"
          @click="handleUpdateStatus('completed')"
        >
          确认完成
        </van-button>

        <!-- 完成提示 -->
        <van-notice-bar 
          v-if="order.status === 'completed'" 
          color="#1989fa" 
          background="#ecf9ff"
          left-icon="passed"
        >
          订单已完成，感谢您的使用！
        </van-notice-bar>

        <van-button 
          v-if="order.status === 'locked' || order.status === 'pending'"
          round block type="danger" 
          @click="handleCancel"
        >
          取消订单
        </van-button>
      </van-space>
    </div>

    <!-- 收款对话框 -->
    <van-dialog
      v-model:show="showPaymentDialog"
      title="记录收款"
      show-cancel-button
      @confirm="handlePayment"
    >
      <van-field
        v-model="paymentAmount"
        type="number"
        label="收款金额"
        placeholder="请输入收款金额"
        :rules="[{ required: true, message: '请输入收款金额' }]"
      />
      <van-field
        v-model="paymentMethod"
        label="收款方式"
        placeholder="如：微信、银行转账"
      />
      <van-field
        v-model="paymentRemark"
        label="备注"
        placeholder="可选"
      />
    </van-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getOrderDetail, cancelOrder, generateContract, generateOutboundOrder, generateDispatchNote, createPayment } from '@/api'
import { showToast, showDialog, showSuccessToast } from 'vant'
import request from '@/api/request'

const route = useRoute()
const router = useRouter()
const order = ref(null)
const generatingContract = ref(false)
const showPaymentDialog = ref(false)
const paymentAmount = ref('')
const paymentMethod = ref('')
const paymentRemark = ref('')

const statusMap = {
  pending: { text: '待确认', type: 'default' },
  locked: { text: '已锁货', type: 'primary' },
  shipping: { text: '待发货', type: 'warning' },
  shipped: { text: '已发货', type: 'success' },
  partial_paid: { text: '部分收款', type: 'warning' },
  completed: { text: '已完成', type: 'success' },
  cancelled: { text: '已取消', type: 'danger' }
}

const getStatusText = (status) => statusMap[status]?.text || status
const getStatusType = (status) => statusMap[status]?.type || 'default'

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN')
}

const loadOrderDetail = async () => {
  try {
    order.value = await getOrderDetail(route.params.id)
  } catch (error) {
    showToast('加载订单失败')
  }
}

const handleGenerateContract = async () => {
  generatingContract.value = true
  try {
    const res = await generateContract({
      order_id: parseInt(route.params.id),
      delivery_date: new Date().toISOString().split('T')[0],
      terms: "1. 质量符合国家标准\n2. 货到付款\n3. 运费由买方承担"
    })
    showToast('合同生成成功')
    window.open(`/api${res.html_path}`, '_blank')
  } catch (error) {
    showToast('生成失败：' + (error.message || '未知错误'))
  } finally {
    generatingContract.value = false
  }
}

const handleGenerateOutbound = async () => {
  try {
    const res = await generateOutboundOrder({
      order_id: order.value.id,
      delivery_date: new Date().toLocaleDateString('zh-CN'),
      remark: ''
    })
    showSuccessToast('出库单生成成功')
    window.open(`/api${res.html_path}`, '_blank')
  } catch (error) {
    showToast('生成失败：' + (error.message || '未知错误'))
  }
}

const handleGenerateDispatch = async () => {
  try {
    const res = await generateDispatchNote({
      order_id: order.value.id,
      delivery_date: new Date().toLocaleDateString('zh-CN'),
      remark: ''
    })
    showSuccessToast('派车单生成成功')
    window.open(`/api${res.html_path}`, '_blank')
  } catch (error) {
    showToast('生成失败：' + (error.message || '未知错误'))
  }
}

const handlePayment = async () => {
  if (!paymentAmount.value || parseFloat(paymentAmount.value) <= 0) {
    showToast('请输入有效的收款金额')
    return
  }
  
  try {
    await createPayment(order.value.id, {
      amount: parseFloat(paymentAmount.value),
      payment_method: paymentMethod.value || '其他',
      remark: paymentRemark.value
    })
    showSuccessToast('收款记录成功')
    paymentAmount.value = ''
    paymentMethod.value = ''
    paymentRemark.value = ''
    loadOrderDetail() // 刷新订单信息
  } catch (error) {
    showToast('记录失败：' + (error.message || '未知错误'))
  }
}

const handleUpdateStatus = async (newStatus) => {
  showDialog({
    title: '确认操作',
    message: newStatus === 'shipping' ? '确认发货？订单状态将更新为发货中' : '确认更新订单状态？'
  }).then(async () => {
    try {
      await request.patch(`/orders/${order.value.id}/status`, { status: newStatus })
      showSuccessToast('状态更新成功')
      loadOrderDetail()
    } catch (error) {
      showToast('更新失败')
    }
  }).catch(() => {})
}

const handleCancel = async () => {
  showDialog({
    title: '取消订单',
    message: '确认取消订单？库存将被释放。',
  }).then(async () => {
    try {
      await cancelOrder(order.value.id)
      showToast('订单已取消')
      router.back()
    } catch (error) {
      showToast('取消失败')
    }
  }).catch(() => {})
}

onMounted(() => {
  loadOrderDetail()
})
</script>

<style scoped>
.order-detail {
  min-height: 100vh;
}

.unpaid-amount {
  color: #ee0a24;
  font-weight: bold;
}
</style>

