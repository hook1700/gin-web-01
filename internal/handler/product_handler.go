package handler

import (
	"strconv"

	"gin-web-01/internal/model"
	"gin-web-01/internal/service"
	"gin-web-01/pkg/response"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// Create 创建商品
// @Summary      创建商品
// @Tags         product
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        data  body      model.CreateProductRequest  true  "商品参数"
// @Success      200   {object}  response.Response{data=model.Product}
// @Failure      400   {object}  response.Response
// @Router       /api/v1/products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req model.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	p, err := h.svc.Create(&req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, p)
}

// Get 商品详情
// @Summary      商品详情
// @Tags         product
// @Produce      json
// @Param        id   path      int  true  "商品ID"
// @Success      200  {object}  response.Response{data=model.Product}
// @Failure      400  {object}  response.Response
// @Router       /api/v1/products/{id} [get]
func (h *ProductHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	p, err := h.svc.GetByID(id)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, p)
}

// Update 更新商品
// @Summary      更新商品
// @Tags         product
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                          true  "商品ID"
// @Param        data  body      model.UpdateProductRequest   true  "更新参数"
// @Success      200   {object}  response.Response{data=model.Product}
// @Failure      400   {object}  response.Response
// @Router       /api/v1/products/{id} [put]
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req model.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	p, err := h.svc.Update(id, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, p)
}

// Delete 删除商品
// @Summary      删除商品
// @Tags         product
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "商品ID"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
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

// List 商品列表
// @Summary      商品列表
// @Tags         product
// @Produce      json
// @Param        page       query     int      false  "页码"      default(1)
// @Param        page_size  query     int      false  "每页数量"  default(10)
// @Param        keyword    query     string   false  "关键字"
// @Param        category   query     string   false  "分类"
// @Param        status     query     int      false  "状态 1-上架 0-下架"
// @Param        min_price  query     number   false  "最低价"
// @Param        max_price  query     number   false  "最高价"
// @Success      200        {object}  response.Response{data=response.PageData{list=[]model.Product}}
// @Router       /api/v1/products [get]
func (h *ProductHandler) List(c *gin.Context) {
	var req model.ProductListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	list, total, err := h.svc.List(&req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.SuccessWithPage(c, total, req.Page, req.PageSize, list)
}
