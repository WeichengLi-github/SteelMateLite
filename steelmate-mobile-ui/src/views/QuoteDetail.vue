<template>
  <div class="quote-detail">
    <van-nav-bar title="报价详情" left-arrow @click-left="onClickLeft" />
    
    <div class="content" v-if="quote">
      <!-- 基础信息 -->
      <div class="info-card">
        <div class="header">
          <span class="no">{{ quote.quoteNo }}</span>
          <van-tag :type="getStatusType(quote.status)">{{ getStatusText(quote.status) }}</van-tag>
        </div>
        <div class="row">
          <span class="label">客户名称:</span>
          <span class="val">{{ quote.customerName }}</span>
        </div>
        <div class="row">
          <span class="label">创建时间:</span>
          <span class="val">{{ formatTime(quote.createdAt) }}</span>
        </div>
      </div>

      <!-- 物品清单 -->
      <div class="section-title">产品清单</div>
      <div class="item-card" v-for="(item, index) in quote.items" :key="index">
        <div class="item-header">
          <span>{{ item.productName }}</span>
          <span class="subtotal">¥{{ item.subtotal }}</span>
        </div>
        <div class="row">
          <span class="label">规格:</span>
          <span>{{ item.spec }}</span>
        </div>
        <div class="row">
          <span class="label">数量 / 重量:</span>
          <span>{{ item.targetQuantity }} pcs / {{ item.targetWeight }} tons</span>
        </div>
        <div class="row">
          <span class="label">单价:</span>
          <span>¥{{ item.unitPrice }}</span>
        </div>
      </div>

      <!-- 金额汇总 -->
      <div class="summary-card">
        <div class="row">
          <span class="label">总重:</span>
          <span class="total-val">{{ quote.totalWeight }} tons</span>
        </div>
        <div class="row">
          <span class="label">总金额:</span>
          <span class="total-price">¥{{ quote.totalAmount }}</span>
        </div>
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div class="footer-bar" v-if="quote">
      <van-button 
        v-if="quote.status === 'QUOTED'"
        type="primary" 
        block 
        round 
        :loading="converting"
        @click="handleConvert"
      >
        转为订单
      </van-button>
      <van-button 
        v-else
        type="default" 
        block 
        round 
        icon="description"
        @click="handlePdf"
      >
        生成电子报价单 (PDF)
      </van-button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { showToast, showLoadingToast, showSuccessToast } from 'vant';
import { getQuoteById, getQuotePdf } from '../api/quote';
import { convertQuoteToOrder } from '../api/order';

const route = useRoute();
const router = useRouter();
const quote = ref(null);
const converting = ref(false);

const onClickLeft = () => history.back();

const fetchQuote = async () => {
  const loading = showLoadingToast({
    message: '加载中...',
    forbidClick: true,
  });
  try {
    const data = await getQuoteById(route.params.id);
    if (data) {
      quote.value = data;
    }
  } catch (error) {
    // request.js ensures accurate error reporting via toast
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
    'DRAFT': 'default',
    'QUOTED': 'primary',
    'ORDERED': 'success',
    'EXPIRED': 'warning'
  };
  return map[status] || 'default';
};

const getStatusText = (status) => {
  const map = {
    'DRAFT': '草稿',
    'QUOTED': '已报价',
    'ORDERED': '已下单',
    'EXPIRED': '已过期'
  };
  return map[status] || status;
};

const handleConvert = async () => {
  converting.value = true;
  try {
    const data = await convertQuoteToOrder(quote.value.id);
    if (data && data.id) {
      showSuccessToast('转单成功');
      router.push(`/orders/${data.id}`);
    }
  } catch (error) {
    console.error(error);
  } finally {
    converting.value = false;
  }
};

const handlePdf = async () => {
  const loading = showLoadingToast({
    message: '生成中...',
    forbidClick: true,
  });
  try {
    await getQuotePdf(quote.value.id);
    showSuccessToast('请求已发送');
  } catch (error) {
    showToast('生成失败');
  } finally {
    loading.close();
  }
};

onMounted(() => {
  fetchQuote();
});
</script>

<style scoped>
.quote-detail {
  min-height: 100vh;
  background-color: #f7f8fa;
  padding-bottom: 80px;
}
.content {
  padding: 10px;
}
.info-card, .item-card, .summary-card {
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
.total-val {
  font-weight: bold;
}
.total-price {
  color: #ee0a24;
  font-weight: bold;
  font-size: 18px;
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
