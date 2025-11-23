-- Включает проверку внешних ключей 
PRAGMA foreign_keys = ON;

-- Таблица для хранения миграций
CREATE TABLE migrations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE users (
    user_id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_name TEXT NOT NULL UNIQUE,
    user_login TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL
);

CREATE TABLE posts (
    post_id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER REFERENCES users(user_id),
    title TEXT NOT NULL UNIQUE,
    content TEXT NOT NULL,
    created_at DATETIME
);

CREATE TABLE comments (
    comment_id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER REFERENCES users(user_id),
    post_id INTEGER REFERENCES posts(post_id), 
    content TEXT NOT NULL,
    created_at DATETIME
);

CREATE TABLE categories (
    category_id INTEGER PRIMARY KEY AUTOINCREMENT, 
    category_name TEXT NOT NULL UNIQUE
);

-- Связь постов и категорий 
CREATE TABLE post_categories (
    post_id INTEGER REFERENCES posts(post_id),
    category_id INTEGER REFERENCES categories(category_id),
    PRIMARY KEY (post_id, category_id)
);

-- Таблица лайков и дизлайков 
CREATE TABLE likes (
    like_id INTEGER PRIMARY KEY AUTOINCREMENT, 
    post_id INTEGER REFERENCES posts(post_id), 
    comment_id INTEGER REFERENCES comments(comment_id), 
    user_id INTEGER REFERENCES users(user_id),
    is_like BOOLEAN, 
    CHECK (is_like IN (0, 1)),
    CHECK ((post_id IS NOT NULL AND comment_id IS NULL) OR (post_id IS NULL AND comment_id IS NOT NULL))
);

CREATE TABLE sessions (
    session_id INTEGER PRIMARY KEY AUTOINCREMENT, 
    user_id INTEGER UNIQUE REFERENCES users(user_id), 
    token TEXT UNIQUE NOT NULL,
    expires_at DATETIME
);

-- Индексы для оптимизации запросов 
CREATE INDEX idx_posts_user_id ON posts (user_id);
CREATE INDEX idx_comments_user_id ON comments (user_id);
CREATE INDEX idx_posts_categories_post_id ON post_categories (post_id); 
CREATE INDEX idx_posts_categories_category_id ON post_categories (category_id);
CREATE UNIQUE INDEX idx_likes_user_post ON likes (user_id, post_id);
CREATE UNIQUE INDEX idx_likes_user_comment ON likes (user_id, comment_id);
CREATE INDEX idx_sessions_token ON sessions (token);

INSERT INTO categories (category_name) VALUES 
('Animals & Pets'),
('Arts'),
('Business'),
('Education & Career'),
('Fashion & Beauty'),
('Food & Drinks'),
('Funny'),
('Games'),
('Home & Garden'),
('Humanities & Law'),
('Interesting'),
('Memes'),
('Movies & TV'),
('Music'),
('Nature & Outdoors'),
('News & Politics'),
('Places & Travel'),
('Pop Culture'),
('Programming'),
('Q&As'),
('Science'),
('Spooky'),
('Sports'),
('Technology'),
('Vehicles'),
('Wellness');

INSERT INTO users (user_name, user_login, email, password_hash) VALUES
('alice', 'Alice', 'alice@gmail.com', '$2a$10$ERTx68Zi/n1eV24bmRwbquK2vF51N5tTsbcGrd.GeeZUq43aWN5qK'),
('bob123', 'Bob123', 'bob@gmail.com', '$2a$10$FKllpG.DO/OjuoTnmqB3Oel1F..5MFeefcuCP6QaCHbhMQy.30O6K'),
('charlie', 'Charlie', 'charlie@gmail.com', '$2a$10$qwbu3SvDa0vIN.MzsJT0xOLREtJJ7WLecaH7lUxNORHnubkDPlIxa');

-- Вставка постов
INSERT INTO posts (user_id, title, content, created_at) VALUES
(1, 'Why Cats Are the Best Pets', 
 'Cats are amazing companions! They are independent, affectionate, and great at keeping pests away. I have two cats, and they bring so much joy to my life. What’s your favorite cat breed?', 
 '2025-09-03 10:00:00'),
(2, 'Top 5 Programming Tips for Beginners', 
 'Starting with programming can be tough, but here are my top tips: 1) Practice daily, 2) Read documentation, 3) Join communities, 4) Debug step-by-step, 5) Build small projects. What’s your go-to resource for learning code?', 
 '2025-09-03 11:30:00'),
(3, 'Exploring National Parks in 2025', 
 'I recently visited Yellowstone, and it was breathtaking! The geysers, wildlife, and hiking trails are a must-see. Planning to hit Grand Canyon next. Any park recommendations?', 
 '2025-09-03 12:15:00'),
(1, 'The Best Sci-Fi Movies of the Decade', 
 'From Interstellar to Dune, sci-fi movies keep getting better. My favorite is Blade Runner 2049 for its visuals and story. What sci-fi films do you recommend?', 
 '2025-09-03 13:00:00'),
(2, 'How to Make Perfect Sushi at Home', 
 'Making sushi is easier than you think! Use fresh fish, sticky rice, and a bamboo mat. My favorite is a spicy tuna roll. Share your sushi-making tips!', 
 '2025-09-03 14:45:00');

-- Привязка постов к категориям
INSERT INTO post_categories (post_id, category_id) VALUES
(1, 1),  -- Cats post -> Animals & Pets
(2, 19), -- Programming post -> Programming
(3, 17), -- National Parks post -> Places & Travel
(4, 13), -- Sci-Fi Movies post -> Movies & TV
(5, 6);  -- Sushi post -> Food & Drinks