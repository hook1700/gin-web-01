package handler

import (
	"strconv"

	"gin-web-01/internal/middleware"
	"gin-web-01/internal/model"
	"gin-web-01/internal/service"
	"gin-web-01/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// Register 用户注册
// @Summary      用户注册
// @Description  创建新用户
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        data  body      model.RegisterRequest  true  "注册参数"
// @Success      200   {object}  response.Response{data=model.UserResponse}
// @Failure      400   {object}  response.Response
// @Router       /api/v1/users/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	u, err := h.svc.Register(&req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, model.ToUserResponse(u))
}

// Login 用户登录
// @Summary      用户登录
// @Description  使用用户名密码登录并获取 JWT Token
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        data  body      model.LoginRequest  true  "登录参数"
// @Success      200   {object}  response.Response{data=model.LoginResponse}
// @Failure      400   {object}  response.Response
// @Router       /api/v1/users/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	token, u, err := h.svc.Login(&req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, model.LoginResponse{Token: token, User: model.ToUserResponse(u)})
}

// Profile 获取当前登录用户信息
// @Summary      获取个人资料
// @Description  获取当前登录用户的详细信息
// @Tags         user
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=model.UserResponse}
// @Failure      401  {object}  response.Response
// @Router       /api/v1/users/me [get]
func (h *UserHandler) Profile(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	u, err := h.svc.GetByID(uid)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, model.ToUserResponse(u))
}

// Get 按 ID 获取用户
// @Summary      获取用户详情
// @Tags         user
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "用户ID"
// @Success      200  {object}  response.Response{data=model.UserResponse}
// @Failure      400  {object}  response.Response
// @Router       /api/v1/users/{id} [get]
func (h *UserHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	u, err := h.svc.GetByID(id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, model.ToUserResponse(u))
}

// Update 更新用户
// @Summary      更新用户
// @Tags         user
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                       true  "用户ID"
// @Param        data  body      model.UpdateUserRequest   true  "更新参数"
// @Success      200   {object}  response.Response{data=model.UserResponse}
// @Failure      400   {object}  response.Response
// @Router       /api/v1/users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	u, err := h.svc.Update(id, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, model.ToUserResponse(u))
}

// Delete 删除用户
// @Summary      删除用户
// @Tags         user
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "用户ID"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, nil)
}

// List 用户列表
// @Summary      用户列表
// @Tags         user
// @Produce      json
// @Security     BearerAuth
// @Param        page       query     int     false  "页码"      default(1)
// @Param        page_size  query     int     false  "每页数量"   default(10)
// @Param        keyword    query     string  false  "关键字"
// @Param        status     query     int     false  "状态 1-正常 0-禁用"
// @Success      200        {object}  response.Response{data=response.PageData{list=[]model.UserResponse}}
// @Router       /api/v1/users [get]
func (h *UserHandler) List(c *gin.Context) {
	var req model.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	users, total, err := h.svc.List(&req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	vos := make([]model.UserResponse, 0, len(users))
	for i := range users {
		vos = append(vos, model.ToUserResponse(&users[i]))
	}
	response.SuccessWithPage(c, total, req.Page, req.PageSize, vos)
}
