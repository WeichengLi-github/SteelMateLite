package service

import (
	"fmt"
	"time"
	
	"github.com/google/uuid"
	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// ReconciliationServiceImpl 对账服务实现
type ReconciliationServiceImpl struct {
	db *gorm.DB
}

// NewReconciliationService 创建对账服务实例
func NewReconciliationService(db *gorm.DB) ReconciliationService {
	return &ReconciliationServiceImpl{db: db}
}

// GenerateReconciliationLink 生成对账链接
// 参考文档：docs/PRD.md § 7
// 返回：带UUID Token的只读链接，7天有效
func (s *ReconciliationServiceImpl) GenerateReconciliationLink(peerID int, startDate, endDate string) (*model.ReconciliationLink, error) {
	// 解析日期
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date: %w", err)
	}
	
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date: %w", err)
	}

	// 计算对账期间的订单总金额
	var totalAmount float64
	err = s.db.Model(&model.Order{}).
		Where("peer_id = ? AND created_at BETWEEN ? AND ?", peerID, start, end).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&totalAmount).Error
	if err != nil {
		return nil, err
	}

	// 生成UUID Token
	token := uuid.New().String()

	// 创建对账链接（7天有效）
	link := &model.ReconciliationLink{
		PeerID:      peerID,
		Token:       token,
		StartDate:   start,
		EndDate:     end,
		TotalAmount: totalAmount,
		ExpiresAt:   time.Now().AddDate(0, 0, 7), // 7天后过期
	}

	if err := s.db.Create(link).Error; err != nil {
		return nil, err
	}

	return link, nil
}

// GetReconciliationDetails 查询对账明细
// 通过Token验证并返回对账期间的所有订单
func (s *ReconciliationServiceImpl) GetReconciliationDetails(token string) ([]model.Order, error) {
	// 查询链接
	var link model.ReconciliationLink
	err := s.db.Where("token = ?", token).Preload("Peer").First(&link).Error
	if err != nil {
		return nil, fmt.Errorf("invalid token")
	}

	// 检查是否过期
	if time.Now().After(link.ExpiresAt) {
		return nil, fmt.Errorf("link expired")
	}

	// 查询对账期间的订单
	var orders []model.Order
	err = s.db.Where("peer_id = ? AND created_at BETWEEN ? AND ?", 
		link.PeerID, link.StartDate, link.EndDate).
		Preload("Items.Product").
		Preload("Customer").
		Find(&orders).Error
	if err != nil {
		return nil, err
	}

	return orders, nil
}
