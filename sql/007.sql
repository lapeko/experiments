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
SELECT conference.id, conference.name, COUNT(DISTINCT conference_registration.participant_id), COUNT(DISTINCT report.id)
FROM conference
LEFT JOIN conference_registration ON conference.id = conference_registration.conference_id
LEFT JOIN report ON conference.id = report.conference_id
GROUP BY conference.id, conference.name;

-- Для каждого участника вывести ID, имя и общую сумму, потраченную на регистрацию на конференциях. Включить участников без регистраций с суммой 0.
SELECT participant.id, participant.name, COALESCE(SUM(conference_registration.price), 0)
FROM participant
LEFT JOIN conference_registration ON participant.id = conference_registration.participant_id
GROUP BY participant.id, participant.name;

-- Для каждой конференции вывести ID, название и количество докладов по каждому из трёх статусов отдельными столбцами. Включить конференции без докладов.
SELECT conference.id, conference.name,
COUNT(
    CASE
        WHEN report.status = 'scheduled' THEN 1 ELSE NULL
    END
),
COUNT(
    CASE
        WHEN report.status = 'completed' THEN 1 ELSE NULL
    END
),
COUNT(
    CASE
        WHEN report.status = 'cancelled' THEN 1 ELSE NULL
    END
)
FROM conference
LEFT JOIN report ON conference.id = report.conference_id
GROUP BY conference.id, conference.name;

-- Вывести ID, названия и продолжительность докладов, продолжительность которых выше средней продолжительности всех докладов.
SELECT report.id, report.name, report.duration_min
FROM report
WHERE report.duration_min > (
    SELECT AVG(report.duration_min)
    FROM report
);

-- Вывести ID и имена участников, которые зарегистрированы хотя бы на одну конференцию, но ни разу не выступали спикерами.
SELECT DISTINCT participant.id, participant.name
FROM participant
INNER JOIN conference_registration ON participant.id = conference_registration.participant_id
WHERE NOT EXISTS (
    SELECT 1
    FROM report
    WHERE participant.id = report.speaker
);

-- Вывести ID, названия и продолжительность докладов, продолжительность которых выше средней продолжительности докладов в рамках той же конференции.
SELECT report.id, report.name, report.duration_min
FROM report
WHERE report.duration_min > (
    SELECT AVG(r.duration_min)
    FROM report as r
    WHERE r.conference_id = report.conference_id
);
