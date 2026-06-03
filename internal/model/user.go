package model

// User 用户实体
type User struct {
	BaseModel
	Username string `gorm:"column:username;type:varchar(50);uniqueIndex;not null" json:"username"`
	Password string `gorm:"column:password;type:varchar(255);not null" json:"-"`
	Nickname string `gorm:"column:nickname;type:varchar(50)" json:"nickname"`
	Email    string `gorm:"column:email;type:varchar(100);index" json:"email"`
	Phone    string `gorm:"column:phone;type:varchar(20);index" json:"phone"`
	Avatar   string `gorm:"column:avatar;type:varchar(255)" json:"avatar"`
	Status   int8   `gorm:"column:status;type:tinyint;default:1;comment:1-正常 0-禁用" json:"status"`
}

// TableName 指定表名
func (User) TableName() string { return "t_user" }

// -------- 请求 DTO --------

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=30"`
	Nickname string `json:"nickname" binding:"max=50"`
	Email    string `json:"email" binding:"omitempty,email"`
	Phone    string `json:"phone" binding:"omitempty,max=20"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UpdateUserRequest 更新用户
type UpdateUserRequest struct {
	Nickname string `json:"nickname" binding:"max=50"`
	Email    string `json:"email" binding:"omitempty,email"`
	Phone    string `json:"phone" binding:"omitempty,max=20"`
	Avatar   string `json:"avatar" binding:"max=255"`
	Status   *int8  `json:"status" binding:"omitempty,oneof=0 1"`
}

// UserListRequest 列表查询
type UserListRequest struct {
	Page     int    `form:"page,default=1" binding:"min=1"`
	PageSize int    `form:"page_size,default=10" binding:"min=1,max=100"`
	Keyword  string `form:"keyword"`
	Status   *int8  `form:"status"`
}

// -------- 响应 VO --------

// LoginResponse 登录响应
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// UserResponse 用户响应(脱敏)
type UserResponse struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Avatar   string `json:"avatar"`
	Status   int8   `json:"status"`
}

// ToUserResponse 转换
func ToUserResponse(u *User) UserResponse {
	return UserResponse{
		ID:       u.ID,
		Username: u.Username,
		Nickname: u.Nickname,
		Email:    u.Email,
		Phone:    u.Phone,
		Avatar:   u.Avatar,
		Status:   u.Status,
	}
}
