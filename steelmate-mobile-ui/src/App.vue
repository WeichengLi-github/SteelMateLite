<template>
  <van-config-provider theme="light">
    <!-- Global Nav Bar removed to prevent duplicates -->
    <router-view />
    
    <!-- 底部导航 -->
    <van-tabbar v-model="active" @change="onChange">
      <van-tabbar-item icon="home-o" name="home">首页</van-tabbar-item>
      <van-tabbar-item icon="plus" name="stockIn">入库</van-tabbar-item>
      <van-tabbar-item icon="bill-o" name="quote">报价</van-tabbar-item>
      <van-tabbar-item icon="user-o" name="my">我的</van-tabbar-item>
    </van-tabbar>
  </van-config-provider>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()
const active = ref('home')

// 监听路由变化更新 active
watch(() => route.path, (path) => {
  if (path === '/') active.value = 'home'
  else if (path === '/stock-in') active.value = 'stockIn'
  else if (path === '/quote-list' || path === '/quotes') active.value = 'quote'
  else if (path === '/my') active.value = 'my'
}, { immediate: true })

const onChange = (name) => {
  if (name === 'home') router.push('/')
  else if (name === 'stockIn') router.push('/stock-in')
  else if (name === 'quote') router.push('/quote-list')
  else if (name === 'my') router.push('/my')
}

const onClickLeft = () => history.back()
</script>

<style>
body {
  background-color: #f7f8fa;
}
</style>
