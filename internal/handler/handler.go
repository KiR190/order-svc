package handler

import (
	"encoding/json"
	"net/http"

	"orders-svc/internal/models"
	"orders-svc/internal/service"
	"orders-svc/internal/queue"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

/*type Handler struct {
	service  *service.Service
	producer *kafka.Producer
}*/

type Handler struct {
	service  service.ServiceInterface
	producer queue.ProducerInterface
}

func NewHandler(service service.ServiceInterface, producer queue.ProducerInterface) *Handler {
	return &Handler{
		service:  service,
		producer: producer,
	}
}

func (h *Handler) GetOrder(c *gin.Context) {
	orderUID := c.Param("id")
	if orderUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order ID is required"})
		return
	}

	order, source, duration, err := h.service.GetOrder(orderUID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"source":   source,
		"order":    order,
		"duration": duration.String(),
	})
}

func (h *Handler) GetAllOrders(c *gin.Context) {
	orders, err := h.service.GetAllOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var order models.Order

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	// сериализация
	data, err := json.Marshal(order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to serialize order"})
		return
	}

	// отправка в Kafka
	if err := h.producer.Publish(c, []byte(order.OrderUID), data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to publish order"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Order accepted for processing",
		"orderId": order.OrderUID,
	})
}

func (h *Handler) GetRouter() *gin.Engine {
	router := gin.Default()
	h.SetupRoutes(router)
	return router
}

func (h *Handler) SetupRoutes(router *gin.Engine) {
	// Настройка CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}

	router.Use(cors.New(config))

	// API routes
	api := router.Group("/api")
	{
		api.GET("/orders", h.GetAllOrders)
		api.GET("/order/:id", h.GetOrder)
		api.POST("/order", h.CreateOrder)
	}

	// Static files
	router.Static("/static", "./internal/handler/static")
	router.GET("/", h.ServeStatic)
}

func (h *Handler) ServeStatic(c *gin.Context) {
	c.File("./internal/handler/static/index.html")
}

func (h *Handler) Run(port string) error {
	router := gin.Default()
	h.SetupRoutes(router)
	return router.Run(port)
}
