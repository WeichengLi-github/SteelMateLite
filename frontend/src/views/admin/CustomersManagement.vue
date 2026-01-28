<template>
  <div class="customers-management">
    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm" class="filter-form">
        <el-form-item label="搜索">
          <el-input v-model="filterForm.keyword" placeholder="公司名称/联系人/电话" clearable @keyup.enter="loadCustomers" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadCustomers">查询</el-button>
          <el-button type="success" @click="showAddDialog">新增客户</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card>
      <template #header>
        <span>客户列表 (共 {{ customers.length }} 个)</span>
      </template>

      <el-table :data="customers" stripe v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="company_name" label="公司名称" min-width="200" />
        <el-table-column prop="contact_name" label="联系人" width="120" />
        <el-table-column prop="phone" label="电话" width="150" />
        <el-table-column prop="address" label="地址" min-width="200" />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="scope">
            {{ formatDate(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="editCustomer(scope.row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑客户' : '新增客户'" width="600px">
      <el-form :model="customerForm" label-width="100px">
        <el-divider content-position="left">基本信息</el-divider>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="公司名称" required>
              <el-input v-model="customerForm.company_name" placeholder="请输入公司名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系人">
              <el-input v-model="customerForm.contact_name" placeholder="请输入联系人" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="电话" required>
              <el-input v-model="customerForm.phone" placeholder="请输入电话号码" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="法人">
              <el-input v-model="customerForm.legal_person" placeholder="请输入法人姓名" />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-divider content-position="left">企业信息（用于合同）</el-divider>
        <el-form-item label="税号">
          <el-input v-model="customerForm.tax_id" placeholder="纳税人识别号" />
        </el-form-item>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="开户行">
              <el-input v-model="customerForm.bank_name" placeholder="开户银行名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="银行账号">
              <el-input v-model="customerForm.bank_account" placeholder="银行账号" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="地址">
          <el-input v-model="customerForm.address" type="textarea" rows="2" placeholder="公司地址" />
        </el-form-item>
        
        <el-divider content-position="left">其他</el-divider>
        <el-form-item label="备注">
          <el-input v-model="customerForm.remark" type="textarea" rows="2" placeholder="备注信息" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveCustomer">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getCustomers, createCustomer } from '@/api'

const loading = ref(false)
const customers = ref([])
const dialogVisible = ref(false)
const isEdit = ref(false)

const filterForm = reactive({
  keyword: ''
})

const customerForm = reactive({
  id: null,
  company_name: '',
  legal_person: '',
  contact_name: '',
  phone: '',
  tax_id: '',
  bank_name: '',
  bank_account: '',
  address: '',
  remark: ''
})

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const loadCustomers = async () => {
  loading.value = true
  try {
    customers.value = await getCustomers(filterForm.keyword)
  } catch (error) {
    ElMessage.error('加载客户失败')
  } finally {
    loading.value = false
  }
}

const showAddDialog = () => {
  isEdit.value = false
  Object.assign(customerForm, {
    id: null,
    company_name: '',
    legal_person: '',
    contact_name: '',
    phone: '',
    tax_id: '',
    bank_name: '',
    bank_account: '',
    address: '',
    remark: ''
  })
  dialogVisible.value = true
}

const editCustomer = (customer) => {
  isEdit.value = true
  Object.assign(customerForm, customer)
  dialogVisible.value = true
}

const saveCustomer = async () => {
  if (!customerForm.company_name || !customerForm.phone) {
    ElMessage.warning('请填写必要信息')
    return
  }
  
  try {
    await createCustomer(customerForm)
    ElMessage.success(isEdit.value ? '更新成功' : '创建成功')
    dialogVisible.value = false
    loadCustomers()
  } catch (error) {
    ElMessage.error('保存失败')
  }
}

onMounted(() => {
  loadCustomers()
})
</script>

<style scoped>
.filter-card {
  margin-bottom: 20px;
}
</style>
