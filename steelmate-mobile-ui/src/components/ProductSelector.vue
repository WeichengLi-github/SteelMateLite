<template>
  <div class="product-selector">
    <van-tree-select
      v-model:main-active-index="mainActiveIndex"
      :items="items"
      :active-id="activeId"
      @click-item="onItemClick"
      height="100%"
    >
      <template #content>
         <div v-if="items.length > 0" class="right-content">
            <div 
              v-for="item in items[mainActiveIndex].children" 
              :key="item.id" 
              class="product-item"
              @click="onItemClick(item)"
            >
              <div class="p-info">
                <div class="p-spec">{{ item.text }}</div>
                <div class="p-material">{{ item.original.material }}</div>
              </div>
              <div class="p-extra">
                <span class="p-weight">{{ item.original.theoreticalWeight }} kg/m</span>
                <van-icon name="arrow" color="#969799" />
              </div>
            </div>
         </div>
         <div v-else class="empty-state">
           暂无产品数据
         </div>
      </template>
    </van-tree-select>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue';

const props = defineProps({
  products: {
    type: Array,
    default: () => []
  }
});

const emit = defineEmits(['select']);

const mainActiveIndex = ref(0);
const activeId = ref(null);

// 将扁平的产品列表转换为 van-tree-select 需要的结构
// 左侧：品名 (name)
// 右侧：规格 (spec) + 材质 (material)
const items = computed(() => {
  if (!props.products || props.products.length === 0) return [];

  // 1. Group by Name
  const groups = {};
  props.products.forEach(p => {
    if (!groups[p.name]) {
      groups[p.name] = [];
    }
    groups[p.name].push(p);
  });

  // 2. Transform to items array
  return Object.keys(groups).map(name => {
    return {
      text: name,
      children: groups[name].map(p => ({
        text: p.spec,
        id: p.id,
        disabled: false, // 可扩展
        original: p // 保存原始数据以便自定义渲染
      }))
    };
  });
});

const onItemClick = (item) => {
  activeId.value = item.id;
  emit('select', item.original);
};

// Reset selection when products change significantly? No need for now.
</script>

<style scoped>
.product-selector {
  height: 100%;
  background-color: #fff;
}

.right-content {
  padding: 10px;
  padding-bottom: 50px;
}

.product-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 10px;
  margin-bottom: 8px;
  background-color: #f7f8fa;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.product-item:active {
  background-color: #ebedf0;
}

.p-info {
  display: flex;
  flex-direction: column;
}

.p-spec {
  font-weight: bold;
  font-size: 15px;
  color: #323233;
}

.p-material {
  font-size: 12px;
  color: #969799;
  margin-top: 2px;
}

.p-extra {
  display: flex;
  align-items: center;
  font-size: 13px;
  color: #666;
}

.p-weight {
  margin-right: 8px;
}
</style>
