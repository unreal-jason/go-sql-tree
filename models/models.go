package models

import (
	"time"

	"gorm.io/gorm"
)

var DB *gorm.DB

// User 用户模型
type User struct {
	ID       uint      `gorm:"primaryKey"`
	Name     string    `gorm:"type:varchar(100)"`
	Email    string    `gorm:"type:varchar(100);unique"`
	Orders   []Order   `gorm:"foreignKey:UserID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Order 订单模型
type Order struct {
	ID          uint      `gorm:"primaryKey"`
	UserID      uint
	OrderNumber string    `gorm:"type:varchar(50);unique"`
	Amount      float64
	Status      string    `gorm:"type:varchar(20)"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// SqlNode SQL调用节点
type SqlNode struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	NodeID     string    `gorm:"type:varchar(36);unique" json:"node_id"`
	SQL        string    `gorm:"type:text" json:"sql"`
	SQLType    string    `gorm:"type:varchar(20)" json:"sql_type"`
	ServiceName string   `gorm:"type:varchar(100)" json:"service_name"`
	MethodName  string   `gorm:"type:varchar(100)" json:"method_name"`
	ThreadName  string   `gorm:"type:varchar(100)" json:"thread_name"`
	Depth       int      `json:"depth"`
	ParentID    *string  `gorm:"type:varchar(36)" json:"parent_id"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Duration    int64     `json:"duration"` // 毫秒
	Parameters  string    `gorm:"type:text" json:"parameters"`
	IsSlow      bool      `gorm:"default:false" json:"is_slow"`
	CreatedAt   time.Time `json:"created_at"`
}