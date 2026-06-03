package service

import (
	"gin-web-01/internal/model"
	"gin-web-01/internal/repository"
	"gin-web-01/pkg/response"
	"gin-web-01/pkg/util"
)

// 业务错误（自带错误码，handler 通过 response.HandleError 自动转换）
var (
	ErrUserNotFound      = response.NewBizError(response.CodeUserNotFound, "user not found")
	ErrUserAlreadyExists = response.NewBizError(response.CodeUserAlreadyExists, "username already exists")
	ErrInvalidPassword   = response.NewBizError(response.CodeInvalidPassword, "invalid username or password")
	ErrUserDisabled      = response.NewBizError(response.CodeInvalidPassword, "user is disabled")
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// Register 用户注册
func (s *UserService) Register(req *model.RegisterRequest) (*model.User, error) {
	exist, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if exist != nil {
		return nil, ErrUserAlreadyExists
	}

	hashed, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	u := &model.User{
		Username: req.Username,
		Password: hashed,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Status:   1,
	}
	if err := s.repo.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}

// Login 登录,返回 token + user
func (s *UserService) Login(req *model.LoginRequest) (string, *model.User, error) {
	u, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return "", nil, err
	}
	if u == nil {
		return "", nil, ErrInvalidPassword
	}
	if u.Status != 1 {
		return "", nil, ErrUserDisabled
	}
	if !util.CheckPassword(u.Password, req.Password) {
		return "", nil, ErrInvalidPassword
	}

	token, err := util.GenerateToken(u.ID, u.Username)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}

func (s *UserService) GetByID(id uint64) (*model.User, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (s *UserService) Update(id uint64, req *model.UpdateUserRequest) (*model.User, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	if len(updates) == 0 {
		return u, nil
	}
	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *UserService) Delete(id uint64) error {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if u == nil {
		return ErrUserNotFound
	}
	return s.repo.Delete(id)
}

func (s *UserService) List(req *model.UserListRequest) ([]model.User, int64, error) {
	return s.repo.List(req)
}
