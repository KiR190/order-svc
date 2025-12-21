package cache

import (
	"container/list"
	"sync"

	"orders-svc/internal/models"
)

type CacheInterface interface {
	Get(orderUID string) (*models.Order, bool)
	Set(order *models.Order)
	Delete(orderUID string)
	Len() int
	GetAll() map[string]*models.Order
}

type Cache struct {
	mu      sync.RWMutex
	items   map[string]*list.Element
	lruList *list.List
	maxSize int
}

type entry struct {
	key   string
	value *models.Order
}

func New(maxSize int) *Cache {
	return &Cache{
		items:   make(map[string]*list.Element),
		lruList: list.New(),
		maxSize: maxSize,
	}
}

func (c *Cache) Get(orderUID string) (*models.Order, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, exists := c.items[orderUID]; exists {
		// Перемещаем элемент в начало списка (most recently used)
		c.lruList.MoveToFront(elem)
		return elem.Value.(*entry).value, true
	}
	return nil, false
}

func (c *Cache) Set(order *models.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Если элемент уже существует, обновляем его и перемещаем в начало
	if elem, exists := c.items[order.OrderUID]; exists {
		c.lruList.MoveToFront(elem)
		elem.Value.(*entry).value = order
		return
	}

	// Если кеш переполнен, удаляем самый старый элемент
	if c.lruList.Len() >= c.maxSize {
		oldest := c.lruList.Back()
		if oldest != nil {
			c.lruList.Remove(oldest)
			delete(c.items, oldest.Value.(*entry).key)
		}
	}

	// Добавляем новый элемент в начало списка
	elem := c.lruList.PushFront(&entry{
		key:   order.OrderUID,
		value: order,
	})
	c.items[order.OrderUID] = elem
}

func (c *Cache) Delete(orderUID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, exists := c.items[orderUID]; exists {
		c.lruList.Remove(elem)
		delete(c.items, orderUID)
	}
}

func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lruList.Len()
}

func (c *Cache) GetAll() map[string]*models.Order {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]*models.Order, len(c.items))
	for key, elem := range c.items {
		result[key] = elem.Value.(*entry).value
	}
	return result
}