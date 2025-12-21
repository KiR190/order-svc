package service

import (
	"errors"
	"testing"
	"time"

	"orders-svc/internal/mocks"
	"orders-svc/internal/models"

	"go.uber.org/mock/gomock"
)

func TestService_GetOrder_FromCache(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCache := mocks.NewMockCacheInterface(ctrl)
	mockDB := mocks.NewMockDatabaseInterface(ctrl)

	order := &models.Order{
		OrderUID: "test-123",
	}

	// Ожидаем, что Get вернет заказ из кеша
	mockCache.EXPECT().Get("test-123").Return(order, true)

	svc := New(mockCache, mockDB, 100)

	result, source, _, err := svc.GetOrder("test-123")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if source != "cache" {
		t.Errorf("Expected source 'cache', got '%s'", source)
	}

	if result.OrderUID != "test-123" {
		t.Errorf("Expected OrderUID 'test-123', got '%s'", result.OrderUID)
	}

	if result.OrderUID != "test-123" {
		t.Errorf("Expected OrderUID 'test-123', got '%s'", result.OrderUID)
	}
}

func TestService_GetOrder_FromDB(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCache := mocks.NewMockCacheInterface(ctrl)
	mockDB := mocks.NewMockDatabaseInterface(ctrl)

	order := &models.Order{
		OrderUID: "test-456",
	}

	// Ожидаем, что кеш не содержит заказ
	mockCache.EXPECT().Get("test-456").Return(nil, false)

	// Ожидаем, что БД вернет заказ
	mockDB.EXPECT().GetOrderByUID(gomock.Any(), "test-456").Return(order, nil)

	// Ожидаем, что заказ будет сохранен в кеш
	mockCache.EXPECT().Set(order)

	svc := New(mockCache, mockDB, 100)

	result, source, _, err := svc.GetOrder("test-456")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if source != "db" {
		t.Errorf("Expected source 'db', got '%s'", source)
	}

	if result.OrderUID != "test-456" {
		t.Errorf("Expected OrderUID 'test-456', got '%s'", result.OrderUID)
	}

	if result.OrderUID != "test-456" {
		t.Errorf("Expected OrderUID 'test-456', got '%s'", result.OrderUID)
	}
}

func TestService_GetOrder_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCache := mocks.NewMockCacheInterface(ctrl)
	mockDB := mocks.NewMockDatabaseInterface(ctrl)

	// Ожидаем, что кеш не содержит заказ
	mockCache.EXPECT().Get("not-found").Return(nil, false)

	// Ожидаем, что БД вернет ошибку
	mockDB.EXPECT().GetOrderByUID(gomock.Any(), "not-found").Return(nil, errors.New("order not found"))

	svc := New(mockCache, mockDB, 100)

	_, _, _, err := svc.GetOrder("not-found")

	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestService_CreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCache := mocks.NewMockCacheInterface(ctrl)
	mockDB := mocks.NewMockDatabaseInterface(ctrl)

	order := &models.Order{
		OrderUID:    "test-789",
		DateCreated: time.Now(),
	}

	// Ожидаем, что заказ будет сохранен в БД
	mockDB.EXPECT().CreateOrder(gomock.Any(), order).Return(nil)

	// Ожидаем, что заказ будет сохранен в кеш
	mockCache.EXPECT().Set(order)

	svc := New(mockCache, mockDB, 100)

	err := svc.CreateOrder(order)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestService_CreateOrder_DBError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCache := mocks.NewMockCacheInterface(ctrl)
	mockDB := mocks.NewMockDatabaseInterface(ctrl)

	order := &models.Order{
		OrderUID:    "test-error",
		DateCreated: time.Now(),
	}

	// Ожидаем, что БД вернет ошибку
	mockDB.EXPECT().CreateOrder(gomock.Any(), order).Return(errors.New("db error"))

	svc := New(mockCache, mockDB, 100)

	err := svc.CreateOrder(order)

	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestService_RestoreCacheFromDB(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCache := mocks.NewMockCacheInterface(ctrl)
	mockDB := mocks.NewMockDatabaseInterface(ctrl)

	orders := []*models.Order{
		{OrderUID: "order-1"},
		{OrderUID: "order-2"},
		{OrderUID: "order-3"},
	}

	// Ожидаем, что БД вернет список заказов
	mockDB.EXPECT().GetAllOrders(gomock.Any(), 100).Return(orders, nil)

	// Ожидаем, что каждый заказ будет добавлен в кеш
	for _, order := range orders {
		mockCache.EXPECT().Set(order)
	}

	svc := New(mockCache, mockDB, 100)

	err := svc.RestoreCacheFromDB(mockCache, mockDB)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
