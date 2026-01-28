# SteelMate Lite 开发编码标准

## 项目结构

### 后端 (Go)
```
steelmate-lite/
├── cmd/
│   └── server/
│       └── main.go              # 程序入口
├── internal/
│   ├── api/                     # HTTP处理器
│   │   ├── auth.go
│   │   ├── inventory.go
│   │   ├── quote.go
│   │   └── middleware.go
│   ├── model/                   # 数据模型
│   │   ├── product.go
│   │   ├── order.go
│   │   └── customer.go
│   ├── service/                 # 业务逻辑
│   │   ├── inventory_service.go
│   │   ├── quote_service.go
│   │   └── pdf_service.go
│   ├── repository/              # 数据访问
│   │   └── sqlite_repo.go
│   └── util/                    # 工具函数
│       ├── image.go             # 图片压缩
│       └── validator.go
├── pkg/                         # 可复用包
│   └── logger/
├── static/                      # 嵌入前端资源
│   └── dist/
├── uploads/                     # 用户上传文件
│   ├── images/
│   └── contracts/
├── go.mod
└── go.sum
```

### 前端 (Vue 3)
```
frontend/
├── src/
│   ├── views/                   # 页面组件
│   │   ├── Dashboard.vue
│   │   ├── Inventory.vue
│   │   └── Quote.vue
│   ├── components/              # 通用组件
│   │   ├── PriceCard.vue
│   │   ├── ImageUploader.vue
│   │   └── OrderStatus.vue
│   ├── composables/             # 组合式函数
│   │   ├── useAuth.js
│   │   ├── useInventory.js
│   │   └── useQuote.js
│   ├── api/                     # API封装
│   │   ├── request.js
│   │   └── endpoints.js
│   ├── router/
│   │   └── index.js
│   ├── store/                   # Pinia状态管理
│   │   ├── auth.js
│   │   └── inventory.js
│   ├── utils/
│   │   ├── format.js            # 格式化工具
│   │   └── validator.js
│   └── App.vue
├── package.json
└── vite.config.js
```

---

## 后端编码规范 (Go)

### 1. 命名约定

```go
// ✅ 正确
type Product struct {
    ID           int       `json:"id" gorm:"primaryKey"`
    Name         string    `json:"name"`
    Spec         string    `json:"spec"`
    WeightPerUnit float64  `json:"weight_per_unit"`
}

func (s *InventoryService) CalculateWeightedAverageCost(productID int) (float64, error) {
    // ...
}

// ❌ 错误
type product struct { ... }  // 导出类型首字母必须大写
func calculate_cost() { ... }  // 使用驼峰命名
```

### 2. 错误处理

```go
// ✅ 正确 - 始终检查错误
func GetProductByID(id int) (*Product, error) {
    var product Product
    if err := db.First(&product, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, fmt.Errorf("product %d not found", id)
        }
        return nil, fmt.Errorf("database error: %w", err)
    }
    return &product, nil
}

// ❌ 错误 - 忽略错误
func GetProductByID(id int) *Product {
    var product Product
    db.First(&product, id)  // 未检查错误
    return &product
}
```

### 3. HTTP响应标准

```go
// 统一响应结构
type Response struct {
    Code    int         `json:"code"`
    Data    interface{} `json:"data,omitempty"`
    Message string      `json:"message,omitempty"`
}

func SuccessResponse(c *gin.Context, data interface{}) {
    c.JSON(http.StatusOK, Response{
        Code: 200,
        Data: data,
    })
}

func ErrorResponse(c *gin.Context, code int, message string) {
    c.JSON(code, Response{
        Code:    code,
        Message: message,
    })
}
```

### 4. 日志规范

```go
import "go.uber.org/zap"

logger, _ := zap.NewProduction()
defer logger.Sync()

// ✅ 结构化日志
logger.Info("order created",
    zap.Int("order_id", order.ID),
    zap.String("customer", customer.Name),
    zap.Float64("amount", order.TotalAmount),
)

// ❌ 避免使用 fmt.Println
fmt.Println("Order created:", order.ID)
```

### 5. 数据库事务

```go
// ✅ 确保事务回滚
func (s *OrderService) CreateOrderWithLock(order *Order) error {
    return s.db.Transaction(func(tx *gorm.DB) error {
        // 创建订单
        if err := tx.Create(order).Error; err != nil {
            return err
        }
        
        // 锁定库存
        if err := s.lockInventory(tx, order.Items); err != nil {
            return err  // 自动回滚
        }
        
        return nil  // 提交
    })
}
```

---

## 前端编码规范 (Vue 3)

### 1. 组件命名

```vue
<!-- ✅ 多单词组件名 -->
<template>
  <PriceCard :price="price" />
  <ImageUploader @upload="handleUpload" />
</template>

<!-- ❌ 单单词组件名 -->
<Card />
<Upload />
```

### 2. 组合式API标准

```vue
<script setup>
import { ref, computed, onMounted } from 'vue'
import { useInventoryStore } from '@/store/inventory'

// ✅ 清晰的响应式声明
const inventory = ref([])
const loading = ref(false)
const store = useInventoryStore()

// ✅ 计算属性
const availableStock = computed(() => {
  return inventory.value.reduce((sum, item) => 
    sum + item.available_weight, 0
  )
})

// ✅ 方法命名清晰
const fetchInventory = async () => {
  loading.value = true
  try {
    inventory.value = await store.getInventoryList()
  } catch (error) {
    showToast('加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchInventory()
})
</script>
```

### 3. API调用封装

```javascript
// api/request.js
import axios from 'axios'
import { showToast } from 'vant'

const request = axios.create({
  baseURL: '/api',
  timeout: 10000,
  withCredentials: true  // 携带Session Cookie
})

// 响应拦截器
request.interceptors.response.use(
  response => {
    const { code, data, message } = response.data
    if (code === 200) {
      return data
    } else {
      showToast(message || '请求失败')
      return Promise.reject(new Error(message))
    }
  },
  error => {
    if (error.response?.status === 401) {
      router.push('/login')
    }
    return Promise.reject(error)
  }
)

export default request
```

### 4. 状态管理 (Pinia)

```javascript
// store/inventory.js
import { defineStore } from 'pinia'
import { getInventoryList } from '@/api/inventory'

export const useInventoryStore = defineStore('inventory', {
  state: () => ({
    items: [],
    loading: false
  }),
  
  getters: {
    totalStock: (state) => state.items.reduce(
      (sum, item) => sum + item.available_weight, 0
    )
  },
  
  actions: {
    async fetchInventory() {
      this.loading = true
      try {
        this.items = await getInventoryList()
      } finally {
        this.loading = false
      }
    }
  }
})
```

---

## 安全最佳实践

### 1. SQL注入防护
```go
// ✅ 使用参数化查询
db.Where("product_id = ? AND status = ?", productID, "active")

// ❌ 拼接SQL
db.Where(fmt.Sprintf("product_id = %d", productID))
```

### 2. XSS防护
```vue
<!-- ✅ 自动转义 -->
<div>{{ userInput }}</div>

<!-- ❌ 危险的v-html -->
<div v-html="userInput"></div>  <!-- 仅用于可信内容 -->
```

### 3. 文件上传校验
```go
func ValidateImage(file *multipart.FileHeader) error {
    // 检查文件大小（10MB）
    if file.Size > 10*1024*1024 {
        return errors.New("file too large")
    }
    
    // 检查MIME类型
    allowedTypes := map[string]bool{
        "image/jpeg": true,
        "image/png":  true,
        "image/webp": true,
    }
    
    if !allowedTypes[file.Header.Get("Content-Type")] {
        return errors.New("invalid file type")
    }
    
    return nil
}
```

---

## 测试标准

### 1. 单元测试 (Go)
```go
// inventory_service_test.go
func TestCalculateWeightedAverageCost(t *testing.T) {
    service := &InventoryService{db: setupTestDB()}
    
    // 准备测试数据
    batches := []InventoryBatch{
        {Cost: 3800, Weight: 5.0},
        {Cost: 3900, Weight: 5.5},
    }
    
    avgCost := service.CalculateWeightedAverageCost(batches)
    expected := 3855.24
    
    if math.Abs(avgCost-expected) > 0.01 {
        t.Errorf("Expected %f, got %f", expected, avgCost)
    }
}
```

### 2. E2E测试 (Playwright)
```javascript
// tests/e2e/quote.spec.js
import { test, expect } from '@playwright/test'

test('生成报价流程', async ({ page }) => {
  await page.goto('http://localhost:8080')
  
  // 登录
  await page.fill('[name="username"]', 'admin')
  await page.fill('[name="password"]', 'password')
  await page.click('button[type="submit"]')
  
  // 进入报价页
  await page.click('text=开一单')
  
  // 填写表单
  await page.selectOption('[name="product"]', '5')
  await page.fill('[name="quantity"]', '3.0')
  await page.check('[name="tax_included"]')
  
  // 生成报价
  await page.click('text=生成报价单')
  
  // 验证结果
  await expect(page.locator('text=¥12,800')).toBeVisible()
})
```

---

## Git工作流

### 1. 分支策略
```bash
main         # 主分支，部署到生产
├── develop  # 开发分支
    ├── feature/inventory-photo  # 功能分支
    └── fix/order-calculation    # 修复分支
```

### 2. 提交信息规范
```
<type>(<scope>): <subject>

feat(inventory): 添加图片压缩功能
fix(quote): 修正加权平均成本计算错误
docs(api): 更新API文档
refactor(order): 重构订单状态机
test(inventory): 增加库存单元测试
```

**Type类型**：
- `feat`: 新功能
- `fix`: 修复
- `docs`: 文档
- `refactor`: 重构
- `test`: 测试
- `chore`: 构建/工具

---

## 性能优化清单

### 后端
- [ ] 数据库查询添加索引
- [ ] 图片压缩为WebP格式
- [ ] 使用缓存（Redis可选）
- [ ] 分页查询（避免一次查全部）

### 前端
- [ ] 路由懒加载
- [ ] 图片懒加载
- [ ] 虚拟滚动（长列表）
- [ ] 防抖节流（搜索/上传）

---

## 部署检查清单

- [ ] 环境变量配置（数据库路径、上传目录）
- [ ] 静态资源嵌入到Go二进制
- [ ] 生产环境关闭Debug日志
- [ ] 配置HTTPS（如果暴露公网）
- [ ] 设置IP白名单（局域网访问控制）
- [ ] 数据库定期备份脚本
- [ ] 监控日志文件大小
