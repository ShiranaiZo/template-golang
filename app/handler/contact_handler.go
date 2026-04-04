package handler

import (
	"net/http"

	"github.com/ShiranaiZo/template-golang/app/database/dto"
	"github.com/ShiranaiZo/template-golang/app/service"
	"github.com/ShiranaiZo/template-golang/helper"
	"github.com/gin-gonic/gin"
)

type ContactHandler struct {
	service service.ContactService
}

func NewContactHandler(service service.ContactService) *ContactHandler {
	return &ContactHandler{service: service}
}

func (h *ContactHandler) Create(c *gin.Context) {
	var req dto.CreateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, helper.NewErrorResponse("Validation error", helper.FormatValidationError(err)))
		return
	}

	contact, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, helper.NewErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusCreated, helper.NewSuccessResponse("Contact created successfully", contact))
}

func (h *ContactHandler) GetAll(c *gin.Context) {
	contacts, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, helper.NewErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, helper.NewSuccessResponse("Contacts retrieved successfully", contacts))
}

func (h *ContactHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	contact, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, helper.NewErrorResponse("Contact not found", nil))
		return
	}

	c.JSON(http.StatusOK, helper.NewSuccessResponse("Contact retrieved successfully", contact))
}

func (h *ContactHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateContactStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, helper.NewErrorResponse("Validation error", helper.FormatValidationError(err)))
		return
	}

	contact, err := h.service.UpdateStatus(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, helper.NewErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, helper.NewSuccessResponse("Contact status updated successfully", contact))
}

func (h *ContactHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, helper.NewErrorResponse(err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, helper.NewSuccessResponse("Contact deleted successfully", nil))
}
