-- Часть 1. Проектирование таблиц с нуля
-- Бизнес-требования:
-- - Кандидат имеет ID, имя и уникальный email.
CREATE TABLE candidate(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL CHECK(CHAR_LENGTH(name) >= 3),
    email VARCHAR(100) NOT NULL UNIQUE
);
-- - Навык имеет ID и уникальное название.
CREATE TABLE skill(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE CHECK(CHAR_LENGTH(name) >= 3)
);
-- - Вакансия имеет ID, название и предлагаемую зарплату.
CREATE TABLE vacancy(
    id INT PRIMARY KEY,
    name VARCHAR(100) NOT NULL CHECK(CHAR_LENGTH(name) >= 3),
    salary DECIMAL(10, 2) NOT NULL CHECK(salary > 0)
);
-- - Кандидат может обладать множеством навыков. Для каждого навыка указан уровень владения от 1 до 5.
CREATE TABLE candidate_skill(
    candidate_id INT NOT NULL REFERENCES candidate(id),
    skill_id INT NOT NULL REFERENCES skill(id),
    level INT NOT NULL CHECK(level >= 1 AND level <= 5),

    PRIMARY KEY (candidate_id, skill_id)
);
-- - Для каждой вакансии может требоваться множество навыков. Для каждого указан минимально необходимый уровень от 1 до 5.
CREATE TABLE vacancy_skill(
    vacancy_id INT NOT NULL REFERENCES vacancy(id),
    skill_id INT NOT NULL REFERENCES skill(id),
    min_level INT NOT NULL CHECK(level >= 1 AND level <= 5),

    PRIMARY KEY (vacancy_id, skill_id)
);
-- - Кандидат может откликаться на несколько вакансий.
-- - Повторный отклик на одну вакансию запрещён.
-- - У отклика есть дата создания и статус (pending, interview, accepted, rejected).
-- Спроектируй все необходимые таблицы, связи и ограничения.
CREATE TABLE candidate_response(
    candidate_id INT NOT NULL REFERENCES candidate(id),
    vacancy_id INT NOT NULL REFERENCES vacancy(id),
    created_at DATE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status ENUM('pending', 'interview', 'accepted', 'rejected') NOT NULL DEFAULT 'pending',

    PRIMARY KEY (candidate_id, vacancy_id)
);

-- Часть 2. SQL-запросы
-- 1. Для каждого кандидата вывести ID, имя, количество его навыков и количество откликов. Включить кандидатов без навыков и откликов.
SELECT candidate.id, candidate.name, COUNT(DISTINCT candidate_skill.skill_id), COUNT(DISTINCT candidate_response.vacancy_id)
FROM candidate
LEFT JOIN candidate_skill ON candidate.id = candidate_skill.candidate_id
LEFT JOIN candidate_response ON candidate.id = candidate_response.candidate_id
GROUP BY (candidate.id, candidate.name);

-- 2. Для каждой вакансии вывести ID, название и количество откликнувшихся кандидатов, обладающих хотя бы одним требуемым навыком на необходимом уровне или выше. Включить вакансии без подходящих кандидатов.
SELECT vacancy.id, vacancy.name, COUNT(DISTINCT candidate_skill.candidate_id)
FROM vacancy
LEFT JOIN vacancy_skill ON vacancy.id = vacancy_skill.vacancy_id
LEFT JOIN candidate_response ON vacancy.id = candidate_response.vacancy_id
LEFT JOIN candidate_skill ON candidate_response.candidate_id = candidate_skill.candidate_id
    AND candidate_response.vacancy_id = vacancy.id
    AND candidate_skill.skill_id = vacancy_skill.skill_id
    AND candidate_skill.level >= vacancy_skill.min_level
GROUP BY vacancy.id, vacancy.name;

-- 3. Для каждого отклика вывести ID кандидата, ID вакансии и количество требований, которым кандидат не соответствует. Учитывать как отсутствующие навыки, так и недостаточный уровень владения.
SELECT candidate_response.candidate_id, candidate_response.vacancy_id, COUNT(DISTINCT vacancy_skill.skill_id) - COUNT(DISTINCT candidate_skill.skill_id)
FROM candidate_response
LEFT JOIN vacancy_skill ON candidate_response.vacancy_id = vacancy_skill.vacancy_id
LEFT JOIN candidate_skill ON candidate_response.candidate_id = candidate_skill.candidate_id
    AND vacancy_skill.skill_id = candidate_skill.skill_id
    AND candidate_skill.level >= vacancy_skill.min_level
GROUP BY candidate_response.candidate_id, candidate_response.vacancy_id;

-- 4. Вывести ID и имена кандидатов и ID соответствующих вакансий, на которые они откликнулись и соответствуют абсолютно всем требованиям. Если у вакансии нет требований к навыкам, любой откликнувшийся кандидат считается подходящим.
SELECT candidate.id, candidate.name, vacancy.id
FROM candidate
INNER JOIN candidate_response ON candidate.id = candidate_response.candidate_id
LEFT JOIN vacancy_skill ON candidate_response.vacancy_id = vacancy_skill.vacancy_id
LEFT JOIN candidate_skill ON candidate.id = candidate_skill.candidate_id
    AND vacancy_skill.skill_id = candidate_skill.skill_id
    AND candidate_skill.level >= vacancy_skill.min_level
GROUP BY candidate.id, candidate.name, vacancy.id
HAVING COUNT(DISTINCT candidate_skill.skill_id) = COUNT(DISTINCT vacancy_skill.skill_id)

-- 5. Вывести ID и названия вакансий, предлагаемая зарплата которых выше средней зарплаты по всем вакансиям и на которые никто не откликнулся.
SELECT vacancy.id, vacancy.name, vacancy.salary
FROM vacancy
LEFT JOIN candidate_response ON vacancy.id = candidate_response.vacancy_id
WHERE vacancy.salary > (
    SELECT AVG(vacancy.salary)
    FROM vacancy
)
GROUP BY vacancy.id, vacancy.name, vacancy.salary
HAVING COUNT(candidate_response.candidate_id) = 0;

-- Запросы 2–4 — основной челлендж. Подсказок заранее не даю.
