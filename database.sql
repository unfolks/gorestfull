-- Category RESTful API Database Schema
-- PostgreSQL Database

-- Create database
CREATE DATABASE gorestfull;

-- Connect to the database
\c gorestfull;

-- Drop table if exists (for clean setup)
DROP TABLE IF EXISTS category;

-- Create category table
CREATE TABLE category (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index on name column
CREATE INDEX idx_name ON category (name);

-- Insert sample data (optional)
INSERT INTO category (name) VALUES
    ('Electronics'),
    ('Books'),
    ('Clothing'),
    ('Home & Garden'),
    ('Sports & Outdoors');

-- Drop table if exists (for clean setup)
DROP TABLE IF EXISTS product;

-- Create product table
CREATE TABLE product (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    quantity INT NOT NULL DEFAULT 0,
    category_id INT NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_category FOREIGN KEY (category_id) REFERENCES category(id) ON DELETE CASCADE
);

-- Create indexes for better query performance
CREATE INDEX idx_product_name ON product (name);
CREATE INDEX idx_product_category ON product (category_id);

-- Insert sample products (optional)
INSERT INTO product (name, price, quantity, category_id, description) VALUES
    ('iPhone 15 Pro', 15999000.00, 50, 1, 'Latest Apple smartphone with A17 Pro chip'),
    ('Samsung Galaxy S24', 12999000.00, 30, 1, 'Flagship Android phone with AI features'),
    ('Laptop ASUS ROG', 25000000.00, 15, 1, 'Gaming laptop with RTX 4060'),
    ('Clean Code Book', 450000.00, 100, 2, 'Book by Robert C. Martin about software craftsmanship'),
    ('Design Patterns', 500000.00, 75, 2, 'Gang of Four classic programming book');
