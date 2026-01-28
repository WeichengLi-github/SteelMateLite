package model

import "time"

// Customer 客户档案模型
// 对应数据库表：customers
// 参考文档：docs/database_design.md § 5
type Customer struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	CompanyName string    `json:"company_name" gorm:"not null"`
	LegalPerson string    `json:"legal_person"`
	ContactName string    `json:"contact_name"`
	Phone       string    `json:"phone" gorm:"uniqueIndex"`
	TaxID       string    `json:"tax_id"`       // 纳税人识别号（用于合同）
	BankName    string    `json:"bank_name"`    // 开户银行名称
	BankAccount string    `json:"bank_account"` // 银行账号
	Address     string    `json:"address"`
	Remark      string    `json:"remark"` // 备注
	CreatedAt   time.Time `json:"created_at"`
}

// Peer 同行信息模型
// 对应数据库表：peers
// 参考文档：docs/database_design.md § 10
type Peer struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	CompanyName string    `json:"company_name" gorm:"not null"`
	ContactName string    `json:"contact_name"`
	Phone       string    `json:"phone"`
	Wechat      string    `json:"wechat"`
	CreatedAt   time.Time `json:"created_at"`
}

// ReconciliationLink 对账链接模型
// 对应数据库表：reconciliation_links
// 参考文档：docs/database_design.md § 11
type ReconciliationLink struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	PeerID      int       `json:"peer_id" gorm:"not null"`
	Token       string    `json:"token" gorm:"uniqueIndex;not null"`
	StartDate   time.Time `json:"start_date" gorm:"not null"`
	EndDate     time.Time `json:"end_date" gorm:"not null"`
	TotalAmount float64   `json:"total_amount"`
	ExpiresAt   time.Time `json:"expires_at" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`

	Peer Peer `gorm:"foreignKey:PeerID"`
}

func (Customer) TableName() string {
	return "customers"
}

func (Peer) TableName() string {
	return "peers"
}

func (ReconciliationLink) TableName() string {
	return "reconciliation_links"
}
