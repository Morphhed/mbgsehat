CREATE TABLE IF NOT EXISTS reports (
    id SERIAL PRIMARY KEY,
    city_name VARCHAR(100) NOT NULL,
    district_name VARCHAR(100) NOT NULL,
    food_type VARCHAR(100) NOT NULL,
    food_qty INT NOT NULL,
    gas_value INT NOT NULL,
    temperature FLOAT NOT NULL,
    ph_value FLOAT NOT NULL,
    status VARCHAR(50) NOT NULL,
    time_range VARCHAR(50) NOT NULL,
    photo_mbg TEXT,
    photo_school TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);