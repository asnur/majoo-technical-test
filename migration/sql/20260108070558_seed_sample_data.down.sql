-- Remove sample data in reverse order

-- Remove sample tags
DELETE FROM tags WHERE article_id IN (1, 2, 3, 4, 5, 6, 7, 8, 9, 10);

-- Remove sample articles
DELETE FROM articles WHERE author_id IN (1, 2, 3, 4, 5) AND title IN (
    'Getting Started with Go',
    'Building REST APIs with Fiber',
    'Database Design Best Practices',
    'Introduction to Clean Architecture',
    'JWT Authentication in Go',
    'Redis Caching Strategies',
    'Docker Best Practices',
    'Microservices vs Monolith',
    'API Documentation with Swagger',
    'Testing Go Applications'
);

-- Remove sample users
DELETE FROM users WHERE email IN (
    'john.doe@example.com',
    'jane.smith@example.com',
    'mike.johnson@example.com',
    'sarah.wilson@example.com',
    'alex.brown@example.com'
);