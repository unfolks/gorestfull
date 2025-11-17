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
