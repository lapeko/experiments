CREATE TABLE customer(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

CREATE TABLE product(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    price DECIMAL(10, 2) NOT NULL CHECK (price >= 0)
);

CREATE TABLE orders(
    id INT PRIMARY KEY,
    customer_id INT REFERENCES customer(id) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
);

CREATE TABLE order_product(
    order_id INT REFERENCES orders(id) NOT NULL,
    product_id INT REFERENCES product(id) NOT NULL,
    price DECIMAL(10, 2) NOT NULL CHECK (price > 0),
    product_count INT  CHECK (product_count > 0)

    PRIMARY KEY (order_id, product_id)
);

SELECT c.id, c.name, COALESCE(SUM(op.product_count * op.price), 0)
FROM customers as c
LEFT JOIN orders as o ON c.id = o.customer_id
LEFT JOIN order_product as op ON o.id = op.order_id
GROUP BY c.id, c.name;

SELECT o.id, COALESCE(SUM(op.product_count * op.price), 0)
FROM orders as o
LEFT JOIN order_product as op ON o.id = op.order_id
GROUP BY o.id;

SELECT p.id, p.name, COALESCE(SUM(op.product_count), 0)
FROM product as p
LEFT JOIN order_product as op ON p.id = op.product_id
GROUP BY p.id, p.name;
