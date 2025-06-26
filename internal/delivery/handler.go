package handler

import (
	"maryland/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	allowedOrigins := map[string]bool{
		"http://localhost:3000":     true,
		"http://localhost:3001":     true,
		"http://localhost:3002":     true,
		"http://localhost:3003":     true,
		"http://10.192.6.33:8089":   true,
		"http://10.192.6.33:8087":   true,
		"http://31.128.42.106:8089": true,
		"http://31.128.42.106:8087": true,
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		if allowedOrigins[origin] {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, Accept")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, PATCH, DELETE")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.Default()

	router.Use(CORSMiddleware())

	router.Static("api/uploads", "./uploads")
	//adminka
	login := router.Group("api")
	{
		login.POST("/login/", h.login)
	}

	api := router.Group("api")
	{

		slider := api.Group("slider", h.UserIdentity)
		{
			slider.POST("/", h.createSlider)
			slider.GET("/", h.getAllSliders)
			slider.PUT("/:id", h.updateSlider)
			slider.DELETE("/:id", h.deleteSlider)
		}

		home := api.Group("home", h.UserIdentity)
		{
			tradingTopic := home.Group("trading-topic")
			{
				tradingTopic.POST("/", h.createTradingTopic)
				tradingTopic.GET("/", h.getTradingTopics)
				tradingTopic.PUT("/", h.updateTradingTopic)
				tradingTopic.DELETE("/", h.deleteTradingTopic)
			}

			imageCollection := home.Group("image-collection")
			{
				imageCollection.POST("/", h.createImageCollection)
				imageCollection.GET("/", h.getAllImageCollections)
				imageCollection.PUT("/:id", h.updateImageCollection)
				imageCollection.DELETE("/:id", h.deleteImageCollection)
			}

			globalAgency := home.Group("global-agency")
			{
				globalAgency.POST("/", h.createGlobalAgency)
				globalAgency.GET("/", h.getGlobalAgencies)
				globalAgency.PUT("/", h.updateGlobalAgency)
				globalAgency.DELETE("/", h.deleteGlobalAgency)
			}
			productInfo := home.Group("product-info")
			{
				productInfo.POST("/", h.createInfoProducts)
				productInfo.GET("/", h.getAllProductInfo)
				productInfo.PUT("/:id", h.updateProductInfo)
				productInfo.DELETE("/:id", h.deleteProductInfo)
			}
		}

		aboutUs := api.Group("about-us", h.UserIdentity)
		{
			aboutUs.POST("/", h.createAboutUs)
			aboutUs.GET("/", h.getAboutUs)
			aboutUs.PUT("/", h.updateAboutUs)
			aboutUs.DELETE("/", h.deleteAboutUs)
		}

		product := api.Group("product", h.UserIdentity)
		{
			product.POST("/", h.createOrgProduct)
			product.GET("/", h.getAllOrgProduct)
			product.PUT("/:id", h.updateOrgProduct)
			product.DELETE("/:id", h.deleteOrgProduct)
		}

		galery := api.Group("galery", h.UserIdentity)
		{
			galery.POST("/", h.createGalery)
			galery.GET("/", h.getAllGalery)
			galery.DELETE("/:id", h.deleteGalery)
		}

		contact := api.Group("contact", h.UserIdentity)
		{
			contact.POST("/", h.createContact)
			contact.GET("/", h.getContact)
			contact.PUT("/", h.updateContact)
			contact.DELETE("/", h.deleteContact)
			contact.POST("/logo", h.createLogo)
			contact.GET("/logo", h.getLogo)
			contact.PUT("/logo", h.updateLogo)
			contact.DELETE("/logo", h.deleteLogo)
			contact.GET("/commentary", h.getCommentary)
			contact.DELETE("/commentary/:id", h.deleteCommentary)
		}

		//website
		home2 := api.Group("web-home")
		{
			slider2 := home2.Group("slider")
			{
				slider2.GET("/", h.getAllSliders)
			}

			tradingTopic2 := home2.Group("trading-topic")
			{
				tradingTopic2.GET("/", h.getTradingTopics)
			}

			imageCollection2 := home2.Group("image-collection")
			{
				imageCollection2.GET("/", h.getAllImageCollections)
			}

			globalAgency2 := home2.Group("global-agency")
			{
				globalAgency2.GET("/", h.getGlobalAgencies)
			}

			productInfo2 := home2.Group("product-info")
			{
				productInfo2.GET("/", h.getAllProductInfo)
			}
		}

		aboutUs2 := api.Group("web-about-us")
		{
			aboutUs2.GET("/", h.getAboutUs)
		}

		product2 := api.Group("web-product")
		{
			product2.GET("/", h.getAllOrgProduct)
		}

		galery2 := api.Group("web-galery")
		{
			galery2.GET("/", h.getAllGalery)
		}

		contact2 := api.Group("web-contact")
		{
			contact2.GET("/", h.getContactForWeb)
			contact2.GET("/logo", h.getLogo)
			contact2.POST("/commentary", h.createCommentary)

		}
	}

	return router
}
