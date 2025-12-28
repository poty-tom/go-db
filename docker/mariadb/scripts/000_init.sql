CREATE TABLE orders (
  id            UUID NOT NULL,
  customer_id   UUID NOT NULL,
  status        VARCHAR(20) NOT NULL,
  total_amount  INT NOT NULL,
  created_at    DATETIME(6) NOT NULL,
  updated_at    DATETIME(6) NOT NULL,
  PRIMARY KEY (id),
  INDEX idx_orders_customer (customer_id),
  INDEX idx_orders_status (status)
) ENGINE=InnoDB;

CREATE TABLE order_items (
  id          UUID NOT NULL,
  order_id    UUID NOT NULL,
  product_id  UUID NOT NULL,
  unit_price  INT NOT NULL,
  quantity    INT NOT NULL,
  created_at  DATETIME(6) NOT NULL,
  PRIMARY KEY (id),
  INDEX idx_items_order (order_id),
  CONSTRAINT fk_items_order
    FOREIGN KEY (order_id) REFERENCES orders(id)
    ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE products (
  id          UUID NOT NULL,
  name        VARCHAR(100) NOT NULL,
  price       INT NOT NULL,
  is_active   TINYINT(1) NOT NULL,
  created_at  DATETIME(6) NOT NULL,
  updated_at  DATETIME(6) NOT NULL,
  PRIMARY KEY (id),
  INDEX idx_products_active (is_active)
) ENGINE=InnoDB;

CREATE TABLE inventory (
  product_id   UUID NOT NULL,
  total_qty    INT NOT NULL,
  reserved_qty INT NOT NULL,
  updated_at   DATETIME(6) NOT NULL,
  PRIMARY KEY (product_id),
  CONSTRAINT fk_inventory_product
    FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB;

CREATE TABLE payments (
  id               UUID NOT NULL,
  order_id         UUID NOT NULL,
  amount           INT NOT NULL,
  status           VARCHAR(20) NOT NULL,
  idempotency_key  VARCHAR(64) NOT NULL,
  processed_at     DATETIME(6) NULL,
  created_at       DATETIME(6) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_payments_idempotency (idempotency_key),
  INDEX idx_payments_order (order_id),
  CONSTRAINT fk_payments_order
    FOREIGN KEY (order_id) REFERENCES orders(id)
) ENGINE=InnoDB;
