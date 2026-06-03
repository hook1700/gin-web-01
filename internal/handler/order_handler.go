package handler

import (
	"strconv"

	"gin-web-01/internal/middleware"
	"gin-web-01/internal/model"
	"gin-web-01/internal/service"
	"gin-web-01/pkg/response"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// Create 创建订单
// @Summary      创建订单
// @Tags         order
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        data  body      model.CreateOrderRequest  true  "订单参数"
// @Success      200   {object}  response.Response{data=model.Order}
// @Failure      400   {object}  response.Response
// @Router       /api/v1/orders [post]
func (h *OrderHandler) Create(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	o, err := h.svc.Create(uid, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, o)
}

// Get 订单详情
// @Summary      订单详情
// @Tags         order
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "订单ID"
// @Success      200  {object}  response.Response{data=model.Order}
// @Failure      400  {object}  response.Response
// @Router       /api/v1/orders/{id} [get]
func (h *OrderHandler) Get(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	o, err := h.svc.GetByID(id, uid)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, o)
}

// List 当前用户订单列表
// @Summary      我的订单列表
// @Tags         order
// @Produce      json
// @Security     BearerAuth
// @Param        page       query     int     false  "页码"      default(1)
// @Param        page_size  query     int     false  "每页数量"  default(10)
// @Param        status     query     int     false  "订单状态 1-待支付 2-已支付 3-已发货 4-已完成 5-已取消"
// @Param        order_no   query     string  false  "订单号"
// @Success      200        {object}  response.Response{data=response.PageData{list=[]model.Order}}
// @Router       /api/v1/orders [get]
func (h *OrderHandler) List(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	var req model.OrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	list, total, err := h.svc.ListByUser(uid, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithPage(c, total, req.Page, req.PageSize, list)
}

// Pay 支付订单
// @Summary      支付订单
// @Tags         order
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "订单ID"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/orders/{id}/pay [post]
func (h *OrderHandler) Pay(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	if err := h.svc.Pay(id, uid); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, nil)
}

// Cancel 取消订单
// @Summary      取消订单
// @Tags         order
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "订单ID"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/orders/{id}/cancel [post]
func (h *OrderHandler) Cancel(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	if err := h.svc.Cancel(id, uid); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, nil)
}

// UpdateStatus 修改订单状态（管理端）
// @Summary      修改订单状态
// @Description  管理端修改订单状态
// @Tags         order
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                              true  "订单ID"
// @Param        data  body      model.UpdateOrderStatusRequest   true  "状态参数"
// @Success      200   {object}  response.Response
// @Failure      400   {object}  response.Response
// @Router       /api/v1/orders/{id}/status [put]
func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.UpdateStatus(id, req.Status); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, nil)
}

// Delete 删除订单
// @Summary      删除订单
// @Tags         order
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "订单ID"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/orders/{id} [delete]
func (h *OrderHandler) Delete(c *gin.Context) {
	uid, _ := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	if err := h.svc.Delete(id, uid); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, nil)
}
