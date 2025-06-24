package handler

import (
	"maryland/internal/model"
	"maryland/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) createOrgProduct(c *gin.Context) {
	var data model.OrgProduct
	if err := c.ShouldBind(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	imageURL, err := utils.CreateFile(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	data.ImageURL = imageURL
	err = h.service.OrgProduct.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if err := utils.RemoveFile(imageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getAllOrgProduct(c *gin.Context) {
	data, err := h.service.OrgProduct.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateOrgProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	oldData, err := h.service.OrgProduct.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldImageURL := oldData.ImageURL
	var data model.UpdateOrgProductInput
	if err := c.ShouldBind(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	w := 0
	file, err := c.FormFile("image")
	if err == nil {
		imageURL, err := utils.CreateFile(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		data.ImageURL = imageURL
		w = 1
		if err := utils.RemoveFile(oldImageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
	} else {
		data.ImageURL = oldImageURL
	}

	err = h.service.OrgProduct.Update(data, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if w == 1 {
			if err := utils.RemoveFile(data.ImageURL); err != nil {
				logrus.Printf("error: %s", err.Error())
			}
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (h *Handler) deleteOrgProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	data, err := h.service.OrgProduct.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	imageURL := data.ImageURL
	err = h.service.OrgProduct.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := utils.RemoveFile(imageURL); err != nil {
		logrus.Printf("error: %s", err.Error())
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
