<template>
  <div class="order-detail">
    <van-nav-bar title="订单详情" left-arrow @click-left="onClickLeft" />
    
    <div class="content" v-if="order">
      <!-- 基础信息 -->
      <div class="info-card">
        <div class="header">
          <span class="no">{{ order.orderNo }}</span>
          <van-tag :type="getStatusType(order.status)">{{ getStatusText(order.status) }}</van-tag>
        </div>
        <div class="row">
          <span class="label">客户名称:</span>
          <span>{{ order.customerName }}</span>
        </div>
        <div class="row">
          <span class="label">下单时间:</span>
          <span>{{ formatTime(order.createdAt) }}</span>
        </div>
      </div>

      <!-- 产品明细 -->
      <div class="section-title">订单明细</div>
      <div class="item-card" v-for="(item, index) in order.items" :key="index">
        <div class="item-header">
          <span>{{ item.productName }}</span>
        </div>
        <div class="row">
          <span class="label">规格:</span>
          <span>{{ item.spec }}</span>
        </div>
        <div class="row">
          <span class="label">重量:</span>
          <span class="total-val">{{ item.targetWeight }} tons</span>
        </div>
      </div>

      <!-- 合同信息 -->
      <div class="section-title">合同信息</div>
      <div class="info-card">
        <div class="row">
          <span class="label">合同编号:</span>
          <span>{{ order.contractNo || '暂无' }}</span>
        </div>
        <div class="row">
          <span class="label">合同总额:</span>
          <span class="subtotal">¥{{ order.totalAmount }}</span>
        </div>
      </div>

      <!-- 发货记录 -->
      <div v-if="order.shipments && order.shipments.length > 0">
        <div class="section-title">发货记录</div>
        <div class="ship-card" v-for="(ship, idx) in order.shipments" :key="idx">
          <div class="row">
            <span class="label">发货时间:</span>
            <span>{{ formatTime(ship.shipmentTime) }}</span>
          </div>
          <div class="row">
            <span class="label">车牌号:</span>
            <span>{{ ship.plateNumber }}</span>
          </div>
          <div class="row">
            <span class="label">发货重量:</span>
            <span>{{ ship.shipmentWeight }} tons</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div class="footer-bar" v-if="order">
      <van-button 
        v-if="order.status === 'LOCKED' || order.status === 'PENDING_SHIPMENT'"
        type="primary" 
        block 
        round 
        :loading="shipping"
        @click="handleShip"
      >
        确认发货
      </van-button>
      <van-button 
        v-else
        type="default" 
        block 
        round 
        icon="description"
        @click="handleContract"
      >
        导出销售合同 (PDF)
      </van-button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { showToast, showLoadingToast, showSuccessToast } from 'vant';
import { confirmShipment, getOrderContract, getOrderById } from '../api/order';

const route = useRoute();
const router = useRouter();
const order = ref(null);
const shipping = ref(false);

const onClickLeft = () => history.back();

const fetchOrder = async () => {
  const loading = showLoadingToast({
    message: '加载中...',
    forbidClick: true,
  });
  try {
    const data = await getOrderById(route.params.id);
    if (data) {
      order.value = data;
    }
  } catch (error) {
    // request.js handles failure toasts
    console.error(error);
  } finally {
    loading.close();
  }
};

const formatTime = (timeStr) => {
  if (!timeStr) return '';
  return timeStr.replace('T', ' ').substring(0, 16);
};

const getStatusType = (status) => {
  const map = {
    'PENDING_PAYMENT': 'warning',
    'PENDING_SHIPMENT': 'primary',
    'SHIPPED': 'success',
    'COMPLETED': 'success',
    'CANCELLED': 'default'
  };
  return map[status] || 'default';
};

const getStatusText = (status) => {
  const map = {
    'PENDING_PAYMENT': '待付款',
    'PENDING_SHIPMENT': '待发货',
    'SHIPPED': '已发货',
    'COMPLETED': '已完成',
    'CANCELLED': '已取消'
  };
  return map[status] || status;
};

const handleShip = async () => {
  shipping.value = true;
  try {
    await confirmShipment(order.value.id);
    showSuccessToast('发货成功');
    fetchOrder();
  } catch (error) {
    console.error(error);
  } finally {
    shipping.value = false;
  }
};

const handleContract = async () => {
  const loading = showLoadingToast({
    message: '导出中...',
    forbidClick: true,
  });
  try {
    await getOrderContract(order.value.id);
    showSuccessToast('请求已发送');
  } catch (e) {
    showToast('导出失败');
  } finally {
    loading.close();
  }
};

onMounted(() => {
  fetchOrder();
});
</script>

<style scoped>
.order-detail {
  min-height: 100vh;
  background-color: #f7f8fa;
  padding-bottom: 80px;
}
.content {
  padding: 10px;
}
.info-card, .item-card, .ship-card {
  background: #fff;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}
.no {
  font-weight: bold;
  font-size: 16px;
}
.row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 14px;
  color: #666;
}
.section-title {
  font-weight: bold;
  margin: 15px 0 10px 5px;
  font-size: 15px;
  border-left: 4px solid #1989fa;
  padding-left: 10px;
}
.item-header {
  display: flex;
  justify-content: space-between;
  font-weight: bold;
  margin-bottom: 8px;
}
.subtotal {
  color: #ee0a24;
  font-weight: bold;
}
.footer-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 15px;
  background: #fff;
  box-shadow: 0 -2px 10px rgba(0,0,0,0.05);
}
</style>
