SELECT * FROM users;

INSERT INTO users (email, password_hash)
VALUES ('test@mail.com', 'test_hash');

SELECT * FROM users;

INSERT INTO users (email, password_hash)
VALUES ('test@mail.com', 'another_hash');

SELECT * FROM users;