INSERT INTO transactions (
    user_id,
    category_id,
    amount,
    description
)
VALUES (
    1,
    1,
    1500.50,
    'Покупка продуктов'
);

SELECT * FROM transactions;

SELECT
    u.email,
    c.name AS category,
    c.type,
    t.amount,
    t.description,
    t.transaction_date
FROM transactions t
JOIN users u ON t.user_id = u.id
JOIN categories c ON t.category_id = c.id;