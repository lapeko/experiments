CREATE TABLE department(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
);

CREATE TABLE employee(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    salary DECIMAL(15, 2) NOT NULL CHECK (salary >= 0),
    hire_data TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status ENUM('active', 'dismissed') NOT NULL DEFAULT 'active',
    department_id INT NOT NULL REFERENCES department(id)
);

SELECT d.id, d.name, COUNT(e.id),
FROM department as d
LEFT JOIN employee as e ON e.department_id = d.id
GROUP BY d.id, d.name;

SELECT d.id, d.name, AVG(e.salary), MIN(e.salary), MAX(e.salary)
FROM department as d
INNER JOIN employee as e ON e.department_id = d.id
GROUP BY d.id, d.name;

SELECT d.id, d.name, SUM(
    CASE
        WHEN e.status = 'active' THEN 1 ELSE 0
    END
), SUM(
    CASE
        WHEN e.status = 'dismissed' THEN 1 ELSE 0
    END
)
FROM department as d
LEFT JOIN employee as e ON e.department_id = d.id
GROUP BY d.id, d.name;
