package model

import "time"

// Vendor 供应商模型
// 用于管理钢材供应商信息，跟踪不同供应商的价格
type Vendor struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null;uniqueIndex"` // 供应商名称（如：唐山京华制管）
	ShortName string    `json:"short_name"`                       // 简称
	Contact   string    `json:"contact"`                          // 联系人
	Phone     string    `json:"phone"`                            // 联系电话
	Address   string    `json:"address"`                          // 地址
	Remark    string    `json:"remark"`                           // 备注
	IsActive  bool      `json:"is_active" gorm:"default:true"`    // 是否启用
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Vendor) TableName() string {
	return "vendors"
}
