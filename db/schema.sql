-- Enable PostGIS
CREATE EXTENSION IF NOT EXISTS postgis;

-- Addresses table (from BAG data)
CREATE TABLE addresses (
    id SERIAL PRIMARY KEY,
    bag_id VARCHAR(255) UNIQUE NOT NULL,
    street VARCHAR(255) NOT NULL,
    number VARCHAR(20) NOT NULL,
    postcode VARCHAR(10) NOT NULL,
    city VARCHAR(255) NOT NULL,
    building_year INT,
    surface_area INT,
    geom GEOMETRY(Point, 4326),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_addresses_postcode ON addresses(postcode);
CREATE INDEX idx_addresses_city ON addresses(city);
CREATE INDEX idx_addresses_bag_id ON addresses(bag_id);
CREATE INDEX idx_addresses_geom ON addresses USING gist(geom);

-- Neighborhoods table (CBS data)
CREATE TABLE neighborhoods (
    id SERIAL PRIMARY KEY,
    postcode VARCHAR(10) UNIQUE NOT NULL,
    city VARCHAR(255) NOT NULL,
    population INT,
    average_income DECIMAL(10, 2),
    unemployment_rate DECIMAL(5, 2),
    green_space_percentage DECIMAL(5, 2),
    average_house_price DECIMAL(12, 2),
    average_house_age INT,
    sustainability VARCHAR(50),
    geom GEOMETRY(Polygon, 4326),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_neighborhoods_postcode ON neighborhoods(postcode);
CREATE INDEX idx_neighborhoods_geom ON neighborhoods USING gist(geom);

-- Energy labels table (RVO data)
CREATE TABLE energy_labels (
    id SERIAL PRIMARY KEY,
    bag_id VARCHAR(255) UNIQUE NOT NULL,
    label VARCHAR(1) NOT NULL,
    rating DECIMAL(3, 1),
    issue_date DATE,
    expiry_date DATE,
    energy_consumption DECIMAL(8, 2),
    renewable_percentage DECIMAL(5, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (bag_id) REFERENCES addresses(bag_id)
);

CREATE INDEX idx_energy_labels_bag_id ON energy_labels(bag_id);
CREATE INDEX idx_energy_labels_label ON energy_labels(label);

-- Amenities table (Points of Interest)
CREATE TABLE amenities (
    id SERIAL PRIMARY KEY,
    neighborhood_id INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    geom GEOMETRY(Point, 4326),
    distance_from_center DECIMAL(10, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (neighborhood_id) REFERENCES neighborhoods(id)
);

CREATE INDEX idx_amenities_neighborhood ON amenities(neighborhood_id);
CREATE INDEX idx_amenities_type ON amenities(type);
CREATE INDEX idx_amenities_geom ON amenities USING gist(geom);

-- Eco factors table
CREATE TABLE eco_factors (
    id SERIAL PRIMARY KEY,
    neighborhood_id INT UNIQUE NOT NULL,
    air_quality VARCHAR(50),
    noise_level VARCHAR(50),
    green_cover DECIMAL(5, 2),
    carbon_footprint VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (neighborhood_id) REFERENCES neighborhoods(id)
);

CREATE INDEX idx_eco_factors_neighborhood ON eco_factors(neighborhood_id);
