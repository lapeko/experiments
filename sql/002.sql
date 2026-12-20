CREATE TABLE student(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE course(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    price DECIMAL(10, 2) NOT NULL CHECK (price >= 0)
);

CREATE TABLE student_course(
    student_id INT REFERENCES student(id),
    course_id INT REFERENCES course(id),
    enrolled_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (student_id, course_id)
);

SELECT s.name, c.name
FROM student as s
INNER JOIN student_course as sc ON sc.student_id = s.id
INNER JOIN course as c ON sc.course_id = c.id;

SELECT c.id, c.name, COUNT(sc.student_id)
FROM course as c
LEFT JOIN student_course as sc ON c.id = sc.course_id
GROUP BY c.id, c.name;

SELECT s.id, s.name
FROM student as s
LEFT JOIN student_course as sc ON sc.student_id = s.id
GROUP BY s.id, s.name
HAVING COUNT(sc.course_id) > 2;
