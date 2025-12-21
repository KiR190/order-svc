package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"orders-svc/internal/mocks"
	"orders-svc/internal/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/mock/gomock"
)

func TestHandler_GetOrder_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockServiceInterface(ctrl)
	mockProducer := mocks.NewMockProducerInterface(ctrl)

	order := &models.Order{
		OrderUID:    "test-123",
		DateCreated: time.Now(),
	}

	mockService.EXPECT().GetOrder("test-123").Return(order, "cache", time.Millisecond*10, nil)

	h := NewHandler(mockService, mockProducer)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/order/:id", h.GetOrder)

	req, _ := http.NewRequest("GET", "/order/test-123", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHandler_GetOrder_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockServiceInterface(ctrl)
	mockProducer := mocks.NewMockProducerInterface(ctrl)

	mockService.EXPECT().GetOrder("not-found").Return(nil, "", time.Duration(0), errors.New("not found"))

	h := NewHandler(mockService, mockProducer)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/order/:id", h.GetOrder)

	req, _ := http.NewRequest("GET", "/order/not-found", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestHandler_GetAllOrders_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockServiceInterface(ctrl)
	mockProducer := mocks.NewMockProducerInterface(ctrl)

	orders := []*models.Order{
		{OrderUID: "order-1"},
		{OrderUID: "order-2"},
	}

	mockService.EXPECT().GetAllOrders().Return(orders, nil)

	h := NewHandler(mockService, mockProducer)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/orders", h.GetAllOrders)

	req, _ := http.NewRequest("GET", "/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHandler_CreateOrder_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockServiceInterface(ctrl)
	mockProducer := mocks.NewMockProducerInterface(ctrl)

	order := models.Order{
		OrderUID:    "test-new",
		DateCreated: time.Now(),
	}

	orderJSON, _ := json.Marshal(order)

	mockProducer.EXPECT().Publish(gomock.Any(), []byte("test-new"), gomock.Any()).Return(nil)

	h := NewHandler(mockService, mockProducer)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/order", h.CreateOrder)

	req, _ := http.NewRequest("POST", "/order", bytes.NewBuffer(orderJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("Expected status 202, got %d", w.Code)
	}
}

func TestHandler_CreateOrder_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockServiceInterface(ctrl)
	mockProducer := mocks.NewMockProducerInterface(ctrl)

	h := NewHandler(mockService, mockProducer)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/order", h.CreateOrder)

	req, _ := http.NewRequest("POST", "/order", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}
