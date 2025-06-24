-- +migrate Up
CREATE TABLE sliders (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    image_url VARCHAR(200) NOT NULL,
    order_number INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE trading_topics (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    question TEXT NOT NULL,
    text_title TEXT NOT NULL,
    description TEXT NOT NULL,
    image_url VARCHAR(200) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE image_collection (
    id SERIAL PRIMARY KEY,
    image_url VARCHAR(200) NOT NULL,
    order_number INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE global_agencies (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    Num_of_products VARCHAR(100) NOT NULL,
    title VARCHAR(255) NOT NULL,
    image_url VARCHAR(200) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE about_us (
    id SERIAL PRIMARY KEY,
    question TEXT NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    image_url VARCHAR(200) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE org_products (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    image_url VARCHAR(200)NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE contact (
    id SERIAL PRIMARY KEY,
    title1 VARCHAR(255) NOT NULL,
    title2 VARCHAR(255) NOT NULL,
    title3 VARCHAR(255) NOT NULL,
    address VARCHAR(255) NULL,
    email1 VARCHAR(255) NOT NULL,
    email2 VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    instagram VARCHAR(255) NOT NULL,
    telegram VARCHAR(255) NOT NULL,
    whatsapp VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE logo (
    id SERIAL PRIMARY KEY,
    image_url1 VARCHAR(200) NOT NULL,
    image_url2 VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE contact_input (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    company_name VARCHAR(50) NOT NULL,
    email VARCHAR(255) NOT NULL,
    subject VARCHAR(50) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE galery (
    id SERIAL PRIMARY KEY,
    file_url VARCHAR(200) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);