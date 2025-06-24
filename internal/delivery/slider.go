package handler

import (
	"maryland/internal/model"
	"maryland/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) createSlider(c *gin.Context) {
	var data model.SliderInput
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
	err = h.service.Slider.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if err := utils.RemoveFile(imageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getAllSliders(c *gin.Context) {
	sliders, err := h.service.Slider.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sliders)
}

func (h *Handler) updateSlider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	oldData, err := h.service.Slider.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldImageURL := oldData.ImageURL
	var data model.UpdateSliderInput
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

	err = h.service.Slider.Update(data, id)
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

func (h *Handler) deleteSlider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	data, err := h.service.Slider.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	imageURL := data.ImageURL
	err = h.service.Slider.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := utils.RemoveFile(imageURL); err != nil {
		logrus.Printf("error: %s", err.Error())
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
