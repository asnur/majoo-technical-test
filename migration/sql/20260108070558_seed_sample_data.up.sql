-- Seed sample data for development and testing

-- Insert sample users
-- Password for all users is: 'password123' (hashed with bcrypt)
INSERT INTO users (username, email, password_hash, created_at, updated_at) VALUES
('john_doe', 'john.doe@example.com', '$2a$10$HqCL0w3ZFne5vEmGjxYCZuFG4H4GM/v/9iz9OTaLuuaq.46JkjJAS', NOW(), NOW()),
('jane_smith', 'jane.smith@example.com', '$2a$10$HqCL0w3ZFne5vEmGjxYCZuFG4H4GM/v/9iz9OTaLuuaq.46JkjJAS', NOW(), NOW()),
('mike_johnson', 'mike.johnson@example.com', '$2a$10$HqCL0w3ZFne5vEmGjxYCZuFG4H4GM/v/9iz9OTaLuuaq.46JkjJAS', NOW(), NOW()),
('sarah_wilson', 'sarah.wilson@example.com', '$2a$10$HqCL0w3ZFne5vEmGjxYCZuFG4H4GM/v/9iz9OTaLuuaq.46JkjJAS', NOW(), NOW()),
('alex_brown', 'alex.brown@example.com', '$2a$10$HqCL0w3ZFne5vEmGjxYCZuFG4H4GM/v/9iz9OTaLuuaq.46JkjJAS', NOW(), NOW())
ON CONFLICT (email) DO NOTHING;

-- Insert sample articles
INSERT INTO articles (title, content, author_id, created_at, updated_at) VALUES
('Getting Started with Go', 'Go is a programming language developed by Google. It is known for its simplicity, efficiency, and excellent support for concurrent programming. In this article, we will explore the basics of Go and how to get started with your first Go program.', 1, NOW(), NOW()),
('Building REST APIs with Fiber', 'Fiber is a fast and lightweight web framework for Go, inspired by Express.js. It provides excellent performance and is perfect for building REST APIs. This article covers how to create your first API using Fiber framework.', 1, NOW(), NOW()),
('Database Design Best Practices', 'Designing a good database schema is crucial for any application. In this comprehensive guide, we will discuss various best practices for database design, including normalization, indexing, and performance optimization techniques.', 2, NOW(), NOW()),
('Introduction to Clean Architecture', 'Clean Architecture is a software design philosophy that separates the concerns of a software application into distinct layers. This article explains the principles of Clean Architecture and how to implement it in Go applications.', 2, NOW(), NOW()),
('JWT Authentication in Go', 'JSON Web Tokens (JWT) are a popular method for handling authentication in modern web applications. This article demonstrates how to implement JWT authentication in a Go application with proper security practices.', 3, NOW(), NOW()),
('Redis Caching Strategies', 'Redis is an in-memory data structure store that can be used as a cache, database, and message broker. This article explores different caching strategies and how to implement them effectively in your applications.', 3, NOW(), NOW()),
('Docker Best Practices', 'Docker has revolutionized how we deploy and manage applications. This article covers Docker best practices including multi-stage builds, security considerations, and optimization techniques for production deployments.', 4, NOW(), NOW()),
('Microservices vs Monolith', 'Choosing between microservices and monolithic architecture is a crucial decision for any project. This article compares both approaches, discussing their pros and cons, and when to choose each architecture pattern.', 4, NOW(), NOW()),
('API Documentation with Swagger', 'Good API documentation is essential for any REST API. Swagger provides excellent tools for documenting APIs. This article shows how to integrate Swagger documentation in your Go API projects.', 5, NOW(), NOW()),
('Testing Go Applications', 'Testing is a critical part of software development. This article covers various testing strategies in Go, including unit testing, integration testing, and best practices for writing maintainable tests.', 5, NOW(), NOW())
ON CONFLICT DO NOTHING;

-- Insert sample tags
INSERT INTO tags (name, article_id, created_at, updated_at) VALUES
-- Tags for "Getting Started with Go"
('golang', 1, NOW(), NOW()),
('programming', 1, NOW(), NOW()),
('tutorial', 1, NOW(), NOW()),
('beginners', 1, NOW(), NOW()),

-- Tags for "Building REST APIs with Fiber"
('golang', 2, NOW(), NOW()),
('fiber', 2, NOW(), NOW()),
('rest-api', 2, NOW(), NOW()),
('web-development', 2, NOW(), NOW()),

-- Tags for "Database Design Best Practices"
('database', 3, NOW(), NOW()),
('design', 3, NOW(), NOW()),
('postgresql', 3, NOW(), NOW()),
('best-practices', 3, NOW(), NOW()),

-- Tags for "Introduction to Clean Architecture"
('architecture', 4, NOW(), NOW()),
('clean-code', 4, NOW(), NOW()),
('design-patterns', 4, NOW(), NOW()),
('golang', 4, NOW(), NOW()),

-- Tags for "JWT Authentication in Go"
('jwt', 5, NOW(), NOW()),
('authentication', 5, NOW(), NOW()),
('security', 5, NOW(), NOW()),
('golang', 5, NOW(), NOW()),

-- Tags for "Redis Caching Strategies"
('redis', 6, NOW(), NOW()),
('caching', 6, NOW(), NOW()),
('performance', 6, NOW(), NOW()),
('optimization', 6, NOW(), NOW()),

-- Tags for "Docker Best Practices"
('docker', 7, NOW(), NOW()),
('containerization', 7, NOW(), NOW()),
('devops', 7, NOW(), NOW()),
('deployment', 7, NOW(), NOW()),

-- Tags for "Microservices vs Monolith"
('microservices', 8, NOW(), NOW()),
('architecture', 8, NOW(), NOW()),
('scalability', 8, NOW(), NOW()),
('design-patterns', 8, NOW(), NOW()),

-- Tags for "API Documentation with Swagger"
('swagger', 9, NOW(), NOW()),
('documentation', 9, NOW(), NOW()),
('api', 9, NOW(), NOW()),
('golang', 9, NOW(), NOW()),

-- Tags for "Testing Go Applications"
('testing', 10, NOW(), NOW()),
('unit-testing', 10, NOW(), NOW()),
('golang', 10, NOW(), NOW()),
('quality-assurance', 10, NOW(), NOW())
ON CONFLICT DO NOTHING;