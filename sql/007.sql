CREATE TABLE participant(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE conference(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    schedule DATE NOT NULL
);

CREATE TABLE conference_registration(
    conference_id INT NOT NULL REFERENCES conference(id),
    participant_id INT NOT NULL REFERENCES participant(id),
    registration DATE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    price DECIMAL(15, 2) NOT NULL CHECK(price > 0),

    PRIMARY KEY (conference_id, participant_id)
);

CREATE TABLE report(
    id INT PRIMARY KEY,
    conference_id INT NOT NULL REFERENCES conference(id),
    speaker INT REFERENCES participant(id),
    name VARCHAR(100) NOT NULL,
    duration_min INT NOT NULL CHECK(duration_min > 0),
    status ENUM('scheduled', 'completed', 'cancelled') NOT NULL,

    FOREIGN KEY (conference_id, speaker) REFERENCES conference_registration(conference_id, participant_id)
);

-- Для каждой конференции вывести ID, название, количество зарегистрированных участников и количество докладов. Включить конференции без участников и докладов.
SELECT c.id, c.name, COUNT(DISTINCT cr.participant_id), COUNT(DISTINCT r.id)
FROM conference as c
LEFT JOIN conference_registration as cr ON c.id = cr.conference_id
LEFT JOIN report as r ON c.id = r.conference_id
GROUP BY c.id, c.name;

-- Для каждого участника вывести ID, имя и общую сумму, потраченную на регистрацию на конференциях. Включить участников без регистраций с суммой 0.
SELECT p.id, p.name, COALESCE(SUM(cr.price), 0)
FROM participant as p
LEFT JOIN conference_registration as cr ON p.id = cr.participant_id
GROUP BY p.id, p.name;

-- Для каждой конференции вывести ID, название и количество докладов по каждому из трёх статусов отдельными столбцами. Включить конференции без докладов.
SELECT conference.id, conference.name, COUNT(
    CASE
        WHEN report.status = 'scheduled' THEN 1 ELSE NULL
    END
), COUNT(
    CASE
        WHEN report.status = 'completed' THEN 1 ELSE NULL
    END
), COUNT(
    CASE
        WHEN report.status = 'cancelled' THEN 1 ELSE NULL
    END
)
FROM conference
LEFT JOIN report ON conference.id = report.conference_id
GROUP BY (conference.id, conference.name);

-- TODO
-- Вывести ID, названия и продолжительность докладов, продолжительность которых выше средней продолжительности всех докладов.
-- Вывести ID и имена участников, которые зарегистрированы хотя бы на одну конференцию, но ни разу не выступали спикерами.
-- Вывести ID, названия и продолжительность докладов, продолжительность которых выше средней продолжительности докладов в рамках той же конференции.
