# SteelMate v2 领域模型定义

## 1. 产品标准 (ProductStandard)
- **ID**: 雪花ID
- **Name**: 品名 (如：螺纹钢)
- **Spec**: 规格 (如：φ20)
- **Material**: 材质 (如：HRB400)
- **TheoreticalWeight**: 理重系数 (单位重量/长度)
- **Aliases**: 别名集合 (用于匹配厂家报价单 OCR 识别结果)

## 2. 库存批次 (StockBatch)
- **ID**: 雪花ID
- **ProductID**: 关联产品
- **BatchNo**: 批次号 (系统生成)
- **PurchasePrice**: 进价 (BigDecimal)
- **IsTaxIncluded**: 进价是否含税
- **InitialWeight**: 入库原始重量
- **CurrentWeight**: 当前剩余重量
- **LockedWeight**: 已锁定待发货重量
- **Location**: 存放位置备注
- **LatestImagePath**: 关联的最新的库存照片路径

## 3. 报价单明细 (QuoteItem)
- **QuoteID**: 关联报价单
- **ProductID**: 关联产品
- **TargetWeight**: 报价数量
- **PriceStrategy**: 定价策略 (MANUAL/MARGIN)
- **MarginRate**: 利润比例 (如 0.015)
- **SourcingFlows**: 组合货源流水 (List of SourceAllocation)
    - SourceType: STOCK / PEER / DIRECT
    - SourceID: 关联的批次ID或同行ID
    - AllocatedWeight: 分摊重量
    - CostPrice: 实时成本价

## 4. 客户档案 (Customer)
- **ID**: 雪花ID
- **CompanyName**: 公司全称 (必填)
- **LegalPerson**: 法人
- **TaxNo**: 税号
- **Address**: 地址
- **BankName**: 开户行
- **BankAccount**: 账号/卡号
- **Phone**: 联系电话 (建议必填)
- **CreatedAt**: 创建时间

## 5. 同行资源 (Peer)
- **CompanyName**: 同行名称
- **Contact**: 联系人
- **Phone**: 电话
- **CreditLimit**: 信用额度 (预留)

## 5. 合同 (Contract)
- **OrderNo**: 关联订单
- **ContentSnapshot**: 签约时的快照数据 (防止后期档案修改导致合同失真)
- **PDFPath**: 生成的 PDF 存储路径
