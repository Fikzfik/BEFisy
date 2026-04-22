DROP DATABASE IF EXISTS fisy;
CREATE DATABASE fisy;
USE fisy;

-- =========================================
-- PLANS (SUBSCRIPTION PACKAGES)
-- =========================================
CREATE TABLE plans (
    id_plan INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    max_user INT DEFAULT 3,
    storage_limit_mb INT DEFAULT 50,
    feature_modules INT DEFAULT 2,
    feature_reports BOOLEAN DEFAULT FALSE,
    feature_api BOOLEAN DEFAULT FALSE,
    feature_priority_support BOOLEAN DEFAULT FALSE,
    feature_custom_integration BOOLEAN DEFAULT FALSE,
    feature_account_manager BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    price DECIMAL(15,2) DEFAULT 0.00,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Seed Plans
INSERT INTO plans (name, price, max_user, storage_limit_mb, description) VALUES 
('Free', 0.00, 3, 50, 'Free plan for testing'),
('Starter', 9.99, 5, 200, 'Small business plan'),
('Business', 29.99, 20, 1000, 'Growing business plan'),
('Enterprise', 99.99, 100, 10000, 'Large scale business');

-- =========================================
-- COMPANIES
-- =========================================
CREATE TABLE companies (
    id_company INT AUTO_INCREMENT PRIMARY KEY,
    id_plan INT,
    name VARCHAR(100) NOT NULL,
    status ENUM('active','inactive','suspended') DEFAULT 'active',
    address TEXT,
    contact VARCHAR(100),
    company_type VARCHAR(50),
    max_user INT DEFAULT 5,
    storage_limit_mb INT DEFAULT 100,
    storage_used_mb INT DEFAULT 0,
    subscription_start DATE,
    subscription_end DATE,
    is_suspended BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (id_plan) REFERENCES plans(id_plan)
);

-- =========================================
-- MODULES
-- =========================================
CREATE TABLE modules (
    id_module INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    icon VARCHAR(50),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

-- Seed Modules
INSERT INTO modules (name, description, icon) VALUES 
('Inventory', 'Manage items and stock', 'package'),
('Suppliers', 'Manage suppliers', 'truck'),
('Reports', 'View business reports', 'bar-chart'),
('Settings', 'System settings', 'settings');

-- =========================================
-- COMPANY MODULES
-- =========================================
CREATE TABLE company_modules (
    id_company_module INT AUTO_INCREMENT PRIMARY KEY,
    id_company INT NOT NULL,
    id_module INT NOT NULL,
    status ENUM('active','inactive') DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (id_company) REFERENCES companies(id_company) ON DELETE CASCADE,
    FOREIGN KEY (id_module) REFERENCES modules(id_module) ON DELETE CASCADE,
    UNIQUE(id_company, id_module)
);

-- =========================================
-- ROLES
-- =========================================
CREATE TABLE roles (
    id_role INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT
);

-- Seed Roles (ID 1 = Super Admin, ID 2 = Admin, ID 3 = User)
INSERT INTO roles (name, description) VALUES 
('Super Admin', 'System Owner'),
('Admin', 'Company Administrator'),
('User', 'Regular Employee');

-- =========================================
-- ROLE PERMISSIONS
-- =========================================
CREATE TABLE role_permissions (
    id_role_permission INT AUTO_INCREMENT PRIMARY KEY,
    id_role INT NOT NULL,
    id_module INT NOT NULL,
    can_create BOOLEAN DEFAULT FALSE,
    can_read BOOLEAN DEFAULT TRUE,
    can_update BOOLEAN DEFAULT FALSE,
    can_delete BOOLEAN DEFAULT FALSE,
    FOREIGN KEY (id_role) REFERENCES roles(id_role) ON DELETE CASCADE,
    FOREIGN KEY (id_module) REFERENCES modules(id_module) ON DELETE CASCADE
);

-- =========================================
-- USERS
-- =========================================
CREATE TABLE users (
    id_user INT AUTO_INCREMENT PRIMARY KEY,
    id_company INT NULL,
    id_role INT NOT NULL,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    phone VARCHAR(20),
    avatar_url VARCHAR(255),
    status ENUM('active','inactive', 'pending') DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (id_company) REFERENCES companies(id_company) ON DELETE CASCADE,
    FOREIGN KEY (id_role) REFERENCES roles(id_role) ON DELETE CASCADE
);

-- =========================================
-- LOGIN LOGS
-- =========================================
CREATE TABLE login_logs (
    id_login_log INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT,
    ip_address VARCHAR(50),
    device TEXT,
    login_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id_user) ON DELETE SET NULL
);

-- =========================================
-- CATEGORIES
-- =========================================
CREATE TABLE categories (
    id_category INT AUTO_INCREMENT PRIMARY KEY,
    company_id INT NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    icon VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (company_id) REFERENCES companies(id_company) ON DELETE CASCADE
);

-- =========================================
-- SUPPLIERS
-- =========================================
CREATE TABLE suppliers (
    id_supplier INT AUTO_INCREMENT PRIMARY KEY,
    company_id INT NOT NULL,
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    address TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (company_id) REFERENCES companies(id_company) ON DELETE CASCADE
);

-- =========================================
-- INVENTORY ITEMS
-- =========================================
CREATE TABLE inventory_items (
    id_inventory INT AUTO_INCREMENT PRIMARY KEY,
    company_id INT NOT NULL,
    name VARCHAR(100) NOT NULL,
    sku VARCHAR(50) UNIQUE,
    category_id INT,
    supplier_id INT,
    unit VARCHAR(20) DEFAULT 'pcs',
    min_stock INT DEFAULT 5,
    stock_total INT DEFAULT 0,
    stock_available INT DEFAULT 0,
    price DECIMAL(15,2) DEFAULT 0,
    status ENUM('available','out_of_stock') DEFAULT 'available',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (company_id) REFERENCES companies(id_company) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id_category) ON DELETE SET NULL,
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id_supplier) ON DELETE SET NULL
);

-- =========================================
-- BORROW REQUESTS
-- =========================================
CREATE TABLE borrow_requests (
    id_borrow INT AUTO_INCREMENT PRIMARY KEY,
    company_id INT NOT NULL,
    user_id INT NOT NULL,
    inventory_id INT NOT NULL,
    quantity INT DEFAULT 1,
    status ENUM('pending', 'approved', 'rejected', 'returned') DEFAULT 'pending',
    request_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    action_date TIMESTAMP NULL,
    action_by INT NULL,
    return_date TIMESTAMP NULL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (company_id) REFERENCES companies(id_company) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id_user) ON DELETE CASCADE,
    FOREIGN KEY (inventory_id) REFERENCES inventory_items(id_inventory) ON DELETE CASCADE,
    FOREIGN KEY (action_by) REFERENCES users(id_user) ON DELETE SET NULL
);


-- =========================================
-- FILE STORAGE
-- =========================================
CREATE TABLE files (
    id_file INT AUTO_INCREMENT PRIMARY KEY,
    company_id INT NOT NULL,
    uploaded_by INT,
    file_name VARCHAR(255),
    file_path VARCHAR(255),
    file_size_mb INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (company_id) REFERENCES companies(id_company) ON DELETE CASCADE,
    FOREIGN KEY (uploaded_by) REFERENCES users(id_user) ON DELETE SET NULL
);

-- =========================================
-- SUBSCRIPTION TRANSACTIONS
-- =========================================
CREATE TABLE subscription_transactions (
    id_transaction INT AUTO_INCREMENT PRIMARY KEY,
    id_company INT NOT NULL,
    status ENUM('paid','pending','failed') DEFAULT 'pending',
    payment_method VARCHAR(50),
    price DECIMAL(15,2),
    period_start DATE,
    period_end DATE,
    is_active BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (id_company) REFERENCES companies(id_company) ON DELETE CASCADE
);

-- =========================================
-- ACTIVITY LOGS
-- =========================================
CREATE TABLE activity_logs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NULL,
    company_id INT NULL,
    action VARCHAR(100) NOT NULL,
    target_type VARCHAR(100),
    target_id INT,
    description TEXT,
    ip_address VARCHAR(50),
    user_agent TEXT,
    old_data JSON,
    new_data JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id_user) ON DELETE SET NULL,
    FOREIGN KEY (company_id) REFERENCES companies(id_company) ON DELETE CASCADE
);

-- =========================================
-- INDEXES (PERFORMANCE)
-- =========================================
CREATE INDEX idx_users_company ON users(id_company);
CREATE INDEX idx_inventory_company ON inventory_items(company_id);
CREATE INDEX idx_category_company ON categories(company_id);
CREATE INDEX idx_supplier_company ON suppliers(company_id);
CREATE INDEX idx_files_company ON files(company_id);
CREATE INDEX idx_logs_company ON activity_logs(company_id);
