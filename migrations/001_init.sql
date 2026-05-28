-- Used Car Marketplace — PostgreSQL Schema
-- Run via GORM AutoMigrate or apply manually

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE user_role AS ENUM ('buyer', 'seller', 'inspector', 'admin');
CREATE TYPE verified_status AS ENUM ('pending', 'in_review', 'verified', 'rejected');
CREATE TYPE gearbox_type AS ENUM ('automatic', 'manual', 'cvt', 'other');
CREATE TYPE fuel_type AS ENUM ('petrol', 'diesel', 'hybrid', 'electric', 'lpg', 'other');

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    phone VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(255),
    full_name VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role user_role NOT NULL DEFAULT 'buyer',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE financing_partners (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    logo_url TEXT,
    base_interest_rate DECIMAL(5,2) NOT NULL DEFAULT 8.50,
    max_term_months INT NOT NULL DEFAULT 84,
    min_down_payment_pct DECIMAL(5,2) NOT NULL DEFAULT 10.00,
    contact_phone VARCHAR(20),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE cars (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    seller_id UUID NOT NULL REFERENCES users(id),
    brand VARCHAR(100) NOT NULL,
    model VARCHAR(100) NOT NULL,
    year INT NOT NULL,
    price DECIMAL(12,2) NOT NULL,
    mileage INT NOT NULL DEFAULT 0,
    gearbox gearbox_type NOT NULL,
    fuel fuel_type NOT NULL,
    color VARCHAR(50),
    description TEXT,
    location VARCHAR(255),
    verified_status verified_status NOT NULL DEFAULT 'pending',
    inspector_id UUID REFERENCES users(id),
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    view_360_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cars_brand ON cars(brand);
CREATE INDEX idx_cars_price ON cars(price);
CREATE INDEX idx_cars_year ON cars(year);
CREATE INDEX idx_cars_verified ON cars(verified_status);
CREATE INDEX idx_cars_published ON cars(is_published);

CREATE TABLE car_media (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    car_id UUID NOT NULL REFERENCES cars(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    media_type VARCHAR(20) NOT NULL DEFAULT 'image',
    sort_order INT NOT NULL DEFAULT 0,
    is_cover BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE inspection_reports (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    car_id UUID NOT NULL UNIQUE REFERENCES cars(id) ON DELETE CASCADE,
    inspector_id UUID NOT NULL REFERENCES users(id),
    engine_score INT NOT NULL CHECK (engine_score BETWEEN 0 AND 100),
    body_score INT NOT NULL CHECK (body_score BETWEEN 0 AND 100),
    interior_score INT NOT NULL CHECK (interior_score BETWEEN 0 AND 100),
    overall_score INT NOT NULL CHECK (overall_score BETWEEN 0 AND 100),
    summary TEXT,
    document_urls TEXT[],
    inspected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE loan_inquiries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    car_id UUID REFERENCES cars(id),
    partner_id UUID REFERENCES financing_partners(id),
    vehicle_price DECIMAL(12,2) NOT NULL,
    down_payment DECIMAL(12,2) NOT NULL,
    interest_rate DECIMAL(5,2) NOT NULL,
    term_months INT NOT NULL,
    monthly_payment DECIMAL(12,2) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
