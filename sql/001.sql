CREATE TABLE customer (
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    age INT CHECK (age >= 0),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE orders (
    id INT PRIMARY KEY,
    customer_id INT NOT NULL,
    amount BIGINT CHECK (amount >= 0) NOT NULL,
    status ENUM('pending', 'paid', 'cancelled') NOT NULL DEFAULT 'pending',

    FOREIGN KEY (customer_id) REFERENCES customer(id)
);

SELECT *
FROM orders
WHERE status = 'paid';

SELECT *
FROM orders
WHERE amount > 100
ORDER BY amount DESC;

SELECT o.id, c.name, o.amount
FROM orders as o
LEFT JOIN customer as c ON o.customer_id = c.id;

SELECT COUNT(*)
FROM orders
WHERE status = 'paid';

SELECT COALESCE(SUM(amount), 0)
FROM orders
WHERE status = 'paid';

SELECT c.id, c.name, COUNT(o.id)
FROM customer as c
LEFT JOIN orders as o ON o.customer_id = c.id
GROUP BY c.id, c.name;

SELECT c.id, c.name, COUNT(o.id)
FROM customer as c
LEFT JOIN orders as o ON o.customer_id = c.id
GROUP BY c.id, c.name
HAVING COUNT(o.id) > 3;
