<template>
  <div class="customer-create">
    <van-nav-bar 
      title="新建客户" 
      left-arrow 
      @click-left="$router.back()"
    />

    <van-form @submit="onSubmit" ref="formRef">
      <!-- 基本信息 -->
      <van-cell-group title="基本信息（必填）">
        <van-field
          v-model="form.company_name"
          label="公司名称"
          placeholder="请输入公司名称"
          required
          :rules="[{ required: true, message: '请输入公司名称' }]"
          clearable
          maxlength="50"
        />
        <van-field
          v-model="form.contact_name"
          label="联系人"
          placeholder="请输入联系人姓名"
          clearable
          maxlength="20"
        />
        <van-field
          v-model="form.phone"
          label="手机号"
          type="tel"
          placeholder="请输入手机号"
          required
          :rules="[
            { required: true, message: '请输入手机号' },
            { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号' }
          ]"
          clearable
          maxlength="11"
        />
      </van-cell-group>

      <!-- 企业信息 -->
      <van-cell-group title="企业信息（选填）" class="mt-3">
        <van-field
          v-model="form.legal_person"
          label="法人"
          placeholder="请输入法人姓名"
          clearable
          maxlength="20"
        />
        <van-field
          v-model="form.tax_id"
          label="税号"
          placeholder="请输入纳税人识别号"
          clearable
          maxlength="20"
        />
        <van-field
          v-model="form.address"
          label="地址"
          type="textarea"
          placeholder="请输入公司地址"
          rows="2"
          maxlength="100"
          show-word-limit
        />
      </van-cell-group>

      <!-- 银行信息 -->
      <van-cell-group title="银行信息（选填）" class="mt-3">
        <van-field
          v-model="form.bank_name"
          label="开户行"
          placeholder="请输入开户银行名称"
          clearable
          maxlength="50"
        />
        <van-field
          v-model="form.bank_account"
          label="银行账号"
          placeholder="请输入银行账号"
          clearable
          maxlength="30"
        />
      </van-cell-group>

      <!-- 备注 -->
      <van-cell-group title="其他" class="mt-3">
        <van-field
          v-model="form.remark"
          label="备注"
          type="textarea"
          placeholder="其他备注信息"
          rows="2"
          maxlength="200"
          show-word-limit
        />
      </van-cell-group>

      <!-- 提交按钮 -->
      <div class="submit-wrapper">
        <van-button 
          round 
          block 
          type="primary" 
          native-type="submit" 
          :loading="submitting"
        >
          {{ submitting ? '正在创建...' : '创建客户' }}
        </van-button>
      </div>
    </van-form>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { createCustomer } from '@/api'
import { showToast, showSuccessToast } from 'vant'

const router = useRouter()
const formRef = ref(null)
const submitting = ref(false)

const form = reactive({
  company_name: '',
  contact_name: '',
  phone: '',
  legal_person: '',
  tax_id: '',
  address: '',
  bank_name: '',
  bank_account: '',
  remark: ''
})

const onSubmit = async () => {
  // 表单验证
  if (!form.company_name.trim()) {
    showToast('请输入公司名称')
    return
  }
  
  if (!form.phone) {
    showToast('请输入手机号')
    return
  }
  
  const phoneReg = /^1[3-9]\d{9}$/
  if (!phoneReg.test(form.phone)) {
    showToast('请输入正确的手机号')
    return
  }

  submitting.value = true

  try {
    await createCustomer({
      company_name: form.company_name.trim(),
      contact_name: form.contact_name.trim(),
      phone: form.phone,
      legal_person: form.legal_person.trim(),
      tax_id: form.tax_id.trim(),
      address: form.address.trim(),
      bank_name: form.bank_name.trim(),
      bank_account: form.bank_account.trim(),
      remark: form.remark.trim()
    })
    
    showSuccessToast('客户创建成功')
    
    setTimeout(() => {
      router.back()
    }, 1000)
  } catch (error) {
    showToast('创建失败：' + (error.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.customer-create {
  min-height: 100vh;
  background: #f5f5f5;
}

.mt-3 {
  margin-top: 12px;
}

.submit-wrapper {
  padding: 16px;
  background: white;
  margin-top: 12px;
}
</style>
