<template>
  <div class="product-management">
     <van-nav-bar title="产品管理" left-arrow @click-left="onClickLeft" />

    <!-- 头部统计 -->
    <div class="header-card">
      <div class="metrics">
        <div class="metric-item">
          <div class="label">产品总数 (SKU)</div>
          <div class="value">{{ list.length }}</div>
        </div>
      </div>
    </div>

    <van-search v-model="searchText" placeholder="搜索产品名称" @search="onSearch" class="search-bar" />
    
    <div class="list-container selector-mode">
       <div class="product-selector-wrapper">
          <ProductSelector :products="list" @select="onEdit" />
       </div>
    </div>

    <van-floating-bubble icon="plus" axis="xy" magnetic="x" @click="onAdd" />

    <van-popup v-model:show="showEdit" position="bottom" round :style="{ height: '60%' }">
      <van-nav-bar :title="form.id ? '编辑产品' : '新增产品'" left-text="取消" @click-left="showEdit = false" />
      <van-form @submit="onSubmit" class="edit-form">
        <van-cell-group inset>
          <van-field
            v-model="form.name"
            name="name"
            label="品名"
            placeholder="如：螺纹钢"
            :rules="[{ required: true, message: '请填写品名' }]"
          />
          <van-field
            v-model="form.spec"
            name="spec"
            label="规格"
            placeholder="如：φ20"
            :rules="[{ required: true, message: '请填写规格' }]"
          />
          <van-field
            v-model="form.material"
            name="material"
            label="材质"
            placeholder="如：HRB400"
            :rules="[{ required: true, message: '请填写材质' }]"
          />
          <van-field
            v-model="form.theoreticalWeight"
            name="theoreticalWeight"
            label="理重系数"
            type="number"
            placeholder="kg/m"
            :rules="[{ required: true, message: '请填写理重系数' }]"
          />
        </van-cell-group>
        <div style="margin: 16px;">
          <van-button round block type="primary" native-type="submit">
            保存
          </van-button>
          <van-button v-if="form.id" round block type="danger" style="margin-top: 10px;" @click="onDelete">
            删除
          </van-button>
        </div>
      </van-form>
    </van-popup>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { showToast, showDialog } from 'vant';
import axios from 'axios';
import ProductSelector from '../components/ProductSelector.vue';

const list = ref([]);
const loading = ref(false);
const finished = ref(false);
const refreshing = ref(false);
const searchText = ref('');
const showEdit = ref(false);

const form = reactive({
  id: null,
  name: '',
  spec: '',
  material: '',
  theoreticalWeight: ''
});

const apiBase = '/api/v1/products';

const onClickLeft = () => history.back();

const fetchList = async () => {
  try {
    const url = searchText.value ? `${apiBase}/search?name=${searchText.value}` : apiBase;
    const res = await axios.get(url);
    if (res.data.code === 200) {
      list.value = res.data.data;
    }
    finished.value = true;
  } catch (error) {
    showToast('加载失败');
    finished.value = true;
  } finally {
    loading.value = false;
    refreshing.value = false;
  }
};

const onLoad = () => {
  fetchList();
};

const onRefresh = () => {
  finished.value = false;
  loading.value = true;
  onLoad();
};

const onSearch = () => {
  onRefresh();
};

const onAdd = () => {
  Object.keys(form).forEach(key => form[key] = '');
  form.id = null;
  showEdit.value = true;
};

const onEdit = (item) => {
  Object.assign(form, item);
  showEdit.value = true;
};

const onSubmit = async () => {
  try {
    const res = await axios.post(apiBase, form);
    if (res.data.code === 200) {
      showToast('保存成功');
      showEdit.value = false;
      onRefresh();
    } else {
      showToast(res.data.message || '保存失败');
    }
  } catch (error) {
    showToast('保存失败');
  }
};

const onDelete = () => {
  showDialog({
    title: '提示',
    message: '确认删除该产品吗？',
    showCancelButton: true,
  }).then(async (action) => {
    if (action === 'confirm') {
      try {
        const res = await axios.delete(`${apiBase}/${form.id}`);
        if (res.data.code === 200) {
          showToast('删除成功');
          showEdit.value = false;
          onRefresh();
        }
      } catch (error) {
        showToast('删除失败');
      }
    }
  });
};

onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.product-management {
  padding-bottom: 50px;
  background-color: #f7f8fa;
  min-height: 100vh;
}

.header-card {
  background: linear-gradient(135deg, #1989fa, #0056b3);
  color: #fff;
  padding: 20px;
  margin-bottom: 0;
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

.search-bar {
  position: sticky;
  top: 0;
  z-index: 10;
}

.list-container {
  padding: 10px;
}

.list-container.selector-mode {
  padding: 0;
  height: calc(100vh - 46px - 54px - 80px); /* Approx height: Header - Search - BottomNav */
  display: flex;
  flex-direction: column;
}

.product-selector-wrapper {
  flex: 1;
  overflow: hidden;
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

.info-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 14px;
  color: #666;
}

.spec-high {
  font-weight: bold;
  color: #1989fa;
}

.edit-form {
  padding-top: 10px;
}
</style>
