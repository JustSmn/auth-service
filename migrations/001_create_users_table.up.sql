CREATE TABLE IF NOT EXISTS users(
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
);

INSERT INTO users (username, password_hash)
VALUES ('testuser', '$2a$10$N9qo8uLOickgx2ZMRZoMye3sY7Y6kz/8QJwdb7.8J6ZJq3VY5zXaK');


CREATE TABLE IF NOT EXISTS users(id SERIAL PRIMARY KEY,username VARCHAR(255) UNIQUE NOT NULL,password_hash VARCHAR(255) NOT NULL);

INSERT INTO users (username, password_hash) VALUES ('testuser', '$2a$10$N9qo8uLOickgx2ZMRZoMye3sY7Y6kz/8QJwdb7.8J6ZJq3VY5zXaK');
