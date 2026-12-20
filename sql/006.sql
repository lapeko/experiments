CREATE TABLE employee(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    salary DECIMAL(15, 2) NOT NULL CHECK (salary >= 0)
);

CREATE TABLE project(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    budget DECIMAL(15, 2) NOT NULL CHECK (budget > 0),
    start_date DATE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE project_employee(
    project_id INT NOT NULL REFERENCES project(id),
    employee_id INT NOT NULL REFERENCES employee(id),
    role ENUM('developer', 'lead', 'tester') NOT NULL,
    join_date DATE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (project_id, employee_id)
);

CREATE TABLE task(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    status ENUM ('pending', 'in_progress', 'done') NOT NULL,
    spent_hours INT NOT NULL DEFAULT 0,
    project_id INT NOT NULL REFERENCES project(id),
    employee_id INT REFERENCES employee(id),

    FOREIGN KEY (project_id, employee_id) REFERENCES project_employee(project_id, employee_id)
);

-- Для каждого проекта вывести ID, название, количество участников и количество задач, включая проекты без участников и задач.
SELECT p.id, p.name, COUNT(DISTINCT pe.employee_id), COUNT(DISTINCT t.id)
FROM project as p
LEFT JOIN project_employee as pe ON p.id = pe.project_id
LEFT JOIN task as t ON p.id = t.project_id
GROUP BY p.id, p.name;

-- Для каждого сотрудника вывести ID, имя и суммарное количество часов, затраченных на выполненные им задачи. Включить сотрудников без задач.
SELECT e.id, e.name, COALESCE(SUM(t.spent_hours), 0)
FROM employee as e
LEFT JOIN task as t ON e.id = t.employee_id AND t.status = 'done'
GROUP BY e.id, e.name;

-- Вывести ID, имя и зарплату сотрудников, получающих больше средней зарплаты по компании.
SELECT id, name, salary
FROM employee
WHERE salary > (
    SELECT AVG(salary)
    FROM employee
);

-- Вывести ID и названия проектов, в которых нет ни одной завершённой задачи.
SELECT p.id, p.name
FROM project as p
LEFT JOIN task as t ON p.id = t.project_id AND t.status = 'done'
GROUP BY p.id, p.name
HAVING COUNT(t.id) = 0;
