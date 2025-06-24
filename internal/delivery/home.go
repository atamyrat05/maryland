package handler

import (
	"maryland/internal/model"
	"maryland/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// trading topic
func (h *Handler) createTradingTopic(c *gin.Context) {
	var data model.TradingTopic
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
	err = h.service.TradingTopic.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if err := utils.RemoveFile(imageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getTradingTopics(c *gin.Context) {
	data, err := h.service.TradingTopic.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateTradingTopic(c *gin.Context) {
	oldData, err := h.service.TradingTopic.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldImageURL := oldData.ImageURL
	var data model.UpdateTradingTopicInput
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

	err = h.service.TradingTopic.Update(data)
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

func (h *Handler) deleteTradingTopic(c *gin.Context) {
	data, err := h.service.TradingTopic.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	imageURL := data.ImageURL
	err = h.service.TradingTopic.Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := utils.RemoveFile(imageURL); err != nil {
		logrus.Printf("error: %s", err.Error())
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// image collection
func (h *Handler) createImageCollection(c *gin.Context) {
	var data model.ImageCollection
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
	err = h.service.ImageCollection.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if err := utils.RemoveFile(imageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getAllImageCollections(c *gin.Context) {
	data, err := h.service.ImageCollection.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateImageCollection(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	oldData, err := h.service.ImageCollection.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldImageURL := oldData.ImageURL
	var data model.UpdateImageCollectionInput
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

	err = h.service.ImageCollection.Update(data, id)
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

func (h *Handler) deleteImageCollection(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	data, err := h.service.ImageCollection.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	imageURL := data.ImageURL
	err = h.service.ImageCollection.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := utils.RemoveFile(imageURL); err != nil {
		logrus.Printf("error: %s", err.Error())
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// global agencies
func (h *Handler) createGlobalAgency(c *gin.Context) {
	var data model.GlobalAgency
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.GlobalAgency.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getGlobalAgencies(c *gin.Context) {
	data, err := h.service.GlobalAgency.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateGlobalAgency(c *gin.Context) {
	var data model.UpdateGlobalAgency
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.GlobalAgency.Update(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (h *Handler) deleteGlobalAgency(c *gin.Context) {
	err := h.service.GlobalAgency.Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// productsInfo
func (h *Handler) createInfoProducts(c *gin.Context) {
	var data model.Product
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
	err = h.service.ProductInfo.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if err := utils.RemoveFile(imageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getAllProductInfo(c *gin.Context) {
	data, err := h.service.ProductInfo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateProductInfo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	oldData, err := h.service.ProductInfo.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldImageURL := oldData.ImageURL
	var data model.UpdateProductInput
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

	err = h.service.ProductInfo.Update(data, id)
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

func (h *Handler) deleteProductInfo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	data, err := h.service.ProductInfo.GetById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	imageURL := data.ImageURL
	err = h.service.ProductInfo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := utils.RemoveFile(imageURL); err != nil {
		logrus.Printf("error: %s", err.Error())
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
