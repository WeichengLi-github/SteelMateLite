<template>
  <div class="my-page">
    <van-nav-bar title="我的" />
    
    <div class="user-header">
      <van-image
        round
        width="80"
        height="80"
        src="https://fastly.jsdelivr.net/npm/@vant/assets/cat.jpeg"
      />
      <div class="username">管理员</div>
    </div>

    <van-cell-group inset style="margin-top: 20px;">
      <van-cell title="个人信息" is-link />
      <van-cell title="系统设置" is-link />
      <van-cell title="关于 SteelMate" is-link value="v2.0" />
    </van-cell-group>

    <div style="margin: 30px 16px;">
      <van-button block type="danger">退出登录</van-button>
    </div>
  </div>
</template>

<script setup>
</script>

<style scoped>
.user-header {
  padding: 40px 0;
  background: #fff;
  display: flex;
  flex-direction: column;
  align-items: center;
}
.username {
  margin-top: 15px;
  font-size: 18px;
  font-weight: bold;
}
</style>
