package handler

import (
	"maryland/internal/model"
	"maryland/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) createAboutUs(c *gin.Context) {
	var data model.AboutUs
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
	err = h.service.AboutUs.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if err := utils.RemoveFile(imageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getAboutUs(c *gin.Context) {
	data, err := h.service.AboutUs.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateAboutUs(c *gin.Context) {
	oldData, err := h.service.AboutUs.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldImageURL := oldData.ImageURL
	var data model.UpdateAboutUsInput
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

	err = h.service.AboutUs.Update(data)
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

func (h *Handler) deleteAboutUs(c *gin.Context) {
	data, err := h.service.AboutUs.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	imageURL := data.ImageURL
	err = h.service.AboutUs.Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := utils.RemoveFile(imageURL); err != nil {
		logrus.Printf("error: %s", err.Error())
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
