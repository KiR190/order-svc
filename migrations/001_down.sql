-- Удаляем индексы
DROP INDEX IF EXISTS idx_orders_date_created_desc;
DROP INDEX IF EXISTS idx_items_order_uid;

-- Удаляем таблицы в обратном порядке (из-за внешних ключей)
DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS deliveries;
DROP TABLE IF EXISTS orders;
