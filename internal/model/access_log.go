package model

import "time"

// AccessLog HTTP 访问日志（可选写入 MySQL）
type AccessLog struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TraceID      string    `gorm:"column:trace_id;type:varchar(64);index" json:"trace_id"`
	Method       string    `gorm:"column:method;type:varchar(10)" json:"method"`
	Path         string    `gorm:"column:path;type:varchar(255);index" json:"path"`
	Query        string    `gorm:"column:query;type:varchar(1024)" json:"query"`
	Status       int       `gorm:"column:status;index" json:"status"`
	IP           string    `gorm:"column:ip;type:varchar(64)" json:"ip"`
	UserAgent    string    `gorm:"column:user_agent;type:varchar(512)" json:"user_agent"`
	CostMs       int64     `gorm:"column:cost_ms" json:"cost_ms"`
	RequestBody  string    `gorm:"column:request_body;type:text" json:"request_body"`
	ResponseBody string    `gorm:"column:response_body;type:text" json:"response_body"`
	ErrMsg       string    `gorm:"column:err_msg;type:varchar(1024)" json:"err_msg"`
	CreatedAt    time.Time `gorm:"column:created_at;not null;index" json:"created_at"`
}

// TableName 默认表名（可被配置覆盖）
func (AccessLog) TableName() string {
	return "access_log"
}
