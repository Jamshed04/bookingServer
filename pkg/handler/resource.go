package handler

import (
	"Prog"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func (h *Handler) createResource(c *gin.Context) {
	var input Prog.Resource
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.serv.Resource.CreateResource(input)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"resource_id": id,
	})
}

func (h *Handler) getAllResources(c *gin.Context) {
	resources, err := h.serv.Resource.GetAllResources()
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, resources)
}

func (h *Handler) getResourceById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid resource id")
		return
	}

	resource, err := h.serv.Resource.GetResourceById(id)
	if err != nil {
		newErrorResponse(c, http.StatusNotFound, "resource not found")
		return
	}

	c.JSON(http.StatusOK, resource)
}

func (h *Handler) deleteResourceById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid resource id")
		return
	}

	err = h.serv.Resource.DeleteResourceById(id)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "resource deleted"})
}

func (h *Handler) updateResource(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid resource id")
		return
	}

	var input Prog.UpdateResourceInput
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.serv.UpdateResource(id, input); err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
