INSERT INTO categories (user_id, name, type)
VALUES
    (1, 'Продукты', 'expense'),
    (1, 'Зарплата', 'income'),
    (1, 'Транспорт', 'expense');

SELECT * FROM categories;

INSERT INTO categories (user_id, name, type)
VALUES (999, 'Тест', 'expense');

SELECT
    users.email,
    categories.name,
    categories.type
FROM users
JOIN categories ON users.id = categories.user_id;