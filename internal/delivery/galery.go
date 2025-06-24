package handler

import (
	"maryland/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) createGalery(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	url, err := h.service.Galery.Create(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if url != "" {
			if strings.HasPrefix(url, "/uploads/videos/") {
				if err = utils.RemoveVideo(url); err != nil {
					logrus.Printf("error: %s", err.Error())
				}
			} else {
				if err = utils.RemoveFile(url); err != nil {
					logrus.Printf("error: %s", err.Error())
				}
			}
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getAllGalery(c *gin.Context) {
	data, err := h.service.Galery.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) deleteGalery(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	err = h.service.Galery.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
