-- Create Nationality Table
CREATE TABLE nationality (
    nationality_id SERIAL PRIMARY KEY,
    nationality_name VARCHAR(50) NOT NULL,
    nationality_code VARCHAR(2) NOT NULL
);

-- Create Customer Table
CREATE TABLE customer (
    cst_id SERIAL PRIMARY KEY,
    cst_nationality_id INT NOT NULL,
    cst_name VARCHAR(50) NOT NULL,
    cst_dob DATE NOT NULL,
    cst_phone_number VARCHAR(20) NOT NULL,
    cst_email VARCHAR(50) NOT NULL,

    FOREIGN KEY (cst_nationality_id) REFERENCES nationality(nationality_id)
);

-- Create Family List Table
CREATE TABLE family_list (
    fl_id SERIAL PRIMARY KEY,
    cst_id INT NOT NULL,
    fl_relationship VARCHAR(50) NOT NULL,
    fl_name VARCHAR(50) NOT NULL,
    fl_dob DATE NOT NULL,

    FOREIGN KEY (cst_id) REFERENCES customer(cst_id)
);

-- Seeder Nationality
INSERT INTO nationality (nationality_name, nationality_code) VALUES
('Indonesia', 'ID'),
('Malaysia', 'MY'),
('Singapore', 'SG'),
('Thailand', 'TH'),
('Vietnam', 'VN');