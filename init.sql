-- Create country table for testing
CREATE TABLE IF NOT EXISTS country (
    id SERIAL PRIMARY KEY,
    code VARCHAR(10) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    description TEXT,
    image_url VARCHAR(255),
    name VARCHAR(100) NOT NULL,
    ordinal INTEGER DEFAULT 0,
    phone_code VARCHAR(10),
    status INTEGER DEFAULT 1,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert sample data
INSERT INTO country (code, name, description, phone_code, ordinal, status) VALUES
('US', 'United States', 'United States of America', '+1', 1, 1),
('CA', 'Canada', 'Canada', '+1', 2, 1),
('GB', 'United Kingdom', 'United Kingdom of Great Britain and Northern Ireland', '+44', 3, 1),
('FR', 'France', 'French Republic', '+33', 4, 1),
('DE', 'Germany', 'Federal Republic of Germany', '+49', 5, 1),
('IT', 'Italy', 'Italian Republic', '+39', 6, 1),
('ES', 'Spain', 'Kingdom of Spain', '+34', 7, 1),
('AU', 'Australia', 'Commonwealth of Australia', '+61', 8, 1),
('JP', 'Japan', 'Japan', '+81', 9, 1),
('KR', 'South Korea', 'Republic of Korea', '+82', 10, 1),
('CN', 'China', 'People''s Republic of China', '+86', 11, 1),
('IN', 'India', 'Republic of India', '+91', 12, 1),
('BR', 'Brazil', 'Federative Republic of Brazil', '+55', 13, 1),
('MX', 'Mexico', 'United Mexican States', '+52', 14, 1),
('RU', 'Russia', 'Russian Federation', '+7', 15, 1),
('ZA', 'South Africa', 'Republic of South Africa', '+27', 16, 1),
('EG', 'Egypt', 'Arab Republic of Egypt', '+20', 17, 1),
('NG', 'Nigeria', 'Federal Republic of Nigeria', '+234', 18, 1),
('AR', 'Argentina', 'Argentine Republic', '+54', 19, 1),
('CL', 'Chile', 'Republic of Chile', '+56', 20, 1);

-- Create an update trigger for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_country_updated_at BEFORE UPDATE
    ON country FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
