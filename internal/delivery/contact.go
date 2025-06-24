package handler

import (
	"maryland/internal/model"
	"maryland/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) createContact(c *gin.Context) {
	var data model.Contact
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.Contact.Create(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getContact(c *gin.Context) {
	data, err := h.service.Contact.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) getContactForWeb(c *gin.Context) {
	data, err := h.service.Contact.GetForWeb()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateContact(c *gin.Context) {
	var data model.UpdateContactInput
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.Contact.Update(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (h *Handler) deleteContact(c *gin.Context) {
	err := h.service.Contact.Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// logo
func (h *Handler) createLogo(c *gin.Context) {
	var data model.Logo
	if err := c.ShouldBind(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	file, err := c.FormFile("image1")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ImageURL1, err := utils.CreateFile(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	file2, err := c.FormFile("image2")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ImageURL2, err := utils.CreateFile(file2)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	data.ImageURL1 = ImageURL1
	data.ImageURL2 = ImageURL2
	err = h.service.Contact.CreateLogo(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if err := utils.RemoveFile(ImageURL1); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		if err := utils.RemoveFile(ImageURL2); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getLogo(c *gin.Context) {
	data, err := h.service.Contact.GetLogo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) updateLogo(c *gin.Context) {
	oldData, err := h.service.Contact.GetLogo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	oldImageURL := oldData.ImageURL1
	oldImageURL2 := oldData.ImageURL2
	var data model.UpdateLogoInput
	if err := c.ShouldBind(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	w := 0
	file, err := c.FormFile("image1")
	if err == nil {
		imageURL, err := utils.CreateFile(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		data.ImageURL1 = imageURL
		w = 1
		if err := utils.RemoveFile(oldImageURL); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
	}

	w2 := 0
	file2, err := c.FormFile("image2")
	if err == nil {
		imageURL, err := utils.CreateFile(file2)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		data.ImageURL2 = imageURL
		w2 = 1
		if err := utils.RemoveFile(oldImageURL2); err != nil {
			logrus.Printf("error: %s", err.Error())
		}
	}

	err = h.service.Contact.UpdateLogo(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		if w == 1 {
			if err := utils.RemoveFile(data.ImageURL1); err != nil {
				logrus.Printf("error: %s", err.Error())
			}
		}
		if w2 == 1 {
			if err := utils.RemoveFile(data.ImageURL2); err != nil {
				logrus.Printf("error: %s", err.Error())
			}
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (h *Handler) deleteLogo(c *gin.Context) {
	err := h.service.Contact.DeleteLogo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// contact_commentary
func (h *Handler) createCommentary(c *gin.Context) {
	var data model.ContactInput
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.Contact.CreateCommentary(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ok"})
}

func (h *Handler) getCommentary(c *gin.Context) {
	data, err := h.service.Contact.GetCommentary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (h *Handler) deleteCommentary(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid param"})
		return
	}
	err = h.service.Contact.DeleteCommentary(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
