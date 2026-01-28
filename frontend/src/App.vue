<template>
  <div id="app">
    <router-view />
    <van-tabbar v-model="active" route>
      <van-tabbar-item icon="apps-o" to="/">工作台</van-tabbar-item>
      <van-tabbar-item icon="photo-o" to="/inventory">库存</van-tabbar-item>
      <van-tabbar-item icon="balance-list-o" to="/quote">报价</van-tabbar-item>
      <van-tabbar-item icon="orders-o" to="/orders">订单</van-tabbar-item>
    </van-tabbar>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const active = ref(0)
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  background: #f7f8fa;
}

#app {
  padding-bottom: 50px;
}
</style>
