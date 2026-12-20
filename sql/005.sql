CREATE TABLE bank_account(
    id INT PRIMARY KEY,
    account_number CHAR(24) NOT NULL UNIQUE,
    operating_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
);

CREATE TABLE operation(
    id INT PRIMARY KEY,
    sum DECIMAL(15, 2) NOT NULL CHECK (sum > 0),
    type ENUM ('deposit', 'withdrawal') NOT NULL,
    operation_date DATE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    bank_account_id INT REFERENCES bank_account(id) NOT NULL
);

SELECT a.id, a.account_number, COUNT(o.id),
FROM bank_account as a
LEFT JOIN operation as o ON a.id = o.bank_account_id
GROUP BY a.id, a.account_number;

SELECT a.id, a.account_number, SUM(
    CASE
        WHEN o.type = 'deposit' THEN o.sum ELSE 0
    END
), SUM(
    CASE
        WHEN o.type = 'withdrawal' THEN o.sum ELSE 0
    END
),
FROM bank_account as a
LEFT JOIN operation as o ON a.id = o.bank_account_id
GROUP BY a.id, a.account_number;

SELECT a.id, a.account_number, COALESCE(SUM(
    CASE
        WHEN o.type = 'deposit' THEN o.sum ELSE -o.sum
    END
), 0)
FROM bank_account as a
LEFT JOIN operation as o ON a.id = o.bank_account_id
GROUP BY a.id, a.account_number;

SELECT a.id, a.account_number
FROM bank_account as a
LEFT JOIN operation as o ON a.id = o.bank_account_id
WHERE o.operation_date >= '2026-11-01' AND o.operation_date < '2026-12-01'
GROUP BY a.id, a.account_number
HAVING SUM(
    CASE
        WHEN o.type = 'deposit' THEN o.sum ELSE 0
    END
) > 10000;
