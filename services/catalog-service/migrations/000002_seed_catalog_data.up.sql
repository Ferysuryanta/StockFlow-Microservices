
-- =====================================================
-- StockFlow: Catalog Seed Data
-- Migration: 000002_seed_catalog_data
-- PostgreSQL 15+
--
-- Seed:
-- 5 Categories
-- 10 Products
-- 20 Product Variants
-- =====================================================

-- =====================================================
-- 1. CATEGORIES
-- =====================================================

INSERT INTO categories (
    id,
    name,
    slug,
    status
)
VALUES
    (
        '10000000-0000-4000-8000-000000000001',
        'Electronics',
        'electronics',
        'ACTIVE'
    ),
    (
        '10000000-0000-4000-8000-000000000002',
        'Apparel',
        'apparel',
        'ACTIVE'
    ),
    (
        '10000000-0000-4000-8000-000000000003',
        'Home & Living',
        'home-living',
        'ACTIVE'
    ),
    (
        '10000000-0000-4000-8000-000000000004',
        'Office Supplies',
        'office-supplies',
        'ACTIVE'
    ),
    (
        '10000000-0000-4000-8000-000000000005',
        'Sports & Outdoors',
        'sports-outdoors',
        'ACTIVE'
    );

-- =====================================================
-- 2. PRODUCTS
-- =====================================================

INSERT INTO products (
    id,
    category_id,
    name,
    description,
    status
)
VALUES

-- Electronics
(
    '20000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000001',
    'Android Smartphone 128GB',
    'Android smartphone with 128GB internal storage.',
    'ACTIVE'
),
(
    '20000000-0000-4000-8000-000000000002',
    '10000000-0000-4000-8000-000000000001',
    'Wireless Mouse',
    'Wireless optical mouse for everyday computing.',
    'ACTIVE'
),
(
    '20000000-0000-4000-8000-000000000003',
    '10000000-0000-4000-8000-000000000001',
    'Mechanical Keyboard',
    'Mechanical keyboard with different switch options.',
    'ACTIVE'
),

-- Apparel
(
    '20000000-0000-4000-8000-000000000004',
    '10000000-0000-4000-8000-000000000002',
    'Basic Cotton T-Shirt',
    'Basic cotton t-shirt for everyday use.',
    'ACTIVE'
),
(
    '20000000-0000-4000-8000-000000000005',
    '10000000-0000-4000-8000-000000000002',
    'Casual Hoodie',
    'Casual hoodie for daily activities.',
    'ACTIVE'
),

-- Home & Living
(
    '20000000-0000-4000-8000-000000000006',
    '10000000-0000-4000-8000-000000000003',
    'Stainless Steel Bottle',
    'Reusable stainless steel drinking bottle.',
    'ACTIVE'
),
(
    '20000000-0000-4000-8000-000000000007',
    '10000000-0000-4000-8000-000000000003',
    'Ceramic Coffee Mug',
    'Ceramic mug for coffee and beverages.',
    'ACTIVE'
),

-- Office Supplies
(
    '20000000-0000-4000-8000-000000000008',
    '10000000-0000-4000-8000-000000000004',
    'A5 Notebook',
    'A5 notebook for writing and documentation.',
    'ACTIVE'
),
(
    '20000000-0000-4000-8000-000000000009',
    '10000000-0000-4000-8000-000000000004',
    'Ballpoint Pen Set',
    'Ballpoint pen set for office and school.',
    'ACTIVE'
),

-- Sports & Outdoors
(
    '20000000-0000-4000-8000-000000000010',
    '10000000-0000-4000-8000-000000000005',
    'Yoga Mat',
    'Non-slip yoga mat for exercise and fitness.',
    'ACTIVE'
);

-- =====================================================
-- 3. PRODUCT VARIANTS
-- =====================================================

INSERT INTO product_variants (
    id,
    product_id,
    sku,
    barcode,
    attributes,
    status
)
VALUES

-- Smartphone
(
    '30000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000001',
    'PHONE-128-GRAPHITE',
    '8991000000001',
    '{"color": "Graphite", "storage": "128GB"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000001',
    'PHONE-128-BLUE',
    '8991000000002',
    '{"color": "Blue", "storage": "128GB"}',
    'ACTIVE'
),

-- Wireless Mouse
(
    '30000000-0000-4000-8000-000000000003',
    '20000000-0000-4000-8000-000000000002',
    'MOUSE-BLACK',
    '8991000000003',
    '{"color": "Black", "connectivity": "Wireless"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000004',
    '20000000-0000-4000-8000-000000000002',
    'MOUSE-WHITE',
    '8991000000004',
    '{"color": "White", "connectivity": "Wireless"}',
    'ACTIVE'
),

-- Mechanical Keyboard
(
    '30000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000003',
    'KEYBOARD-RED',
    '8991000000005',
    '{"switch": "Red", "layout": "US"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000006',
    '20000000-0000-4000-8000-000000000003',
    'KEYBOARD-BLUE',
    '8991000000006',
    '{"switch": "Blue", "layout": "US"}',
    'ACTIVE'
),

-- T-Shirt
(
    '30000000-0000-4000-8000-000000000007',
    '20000000-0000-4000-8000-000000000004',
    'TSHIRT-BASIC-S',
    '8991000000007',
    '{"size": "S", "color": "Black"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000008',
    '20000000-0000-4000-8000-000000000004',
    'TSHIRT-BASIC-M',
    '8991000000008',
    '{"size": "M", "color": "Black"}',
    'ACTIVE'
),

-- Hoodie
(
    '30000000-0000-4000-8000-000000000009',
    '20000000-0000-4000-8000-000000000005',
    'HOODIE-M',
    '8991000000009',
    '{"size": "M", "color": "Grey"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000010',
    '20000000-0000-4000-8000-000000000005',
    'HOODIE-L',
    '8991000000010',
    '{"size": "L", "color": "Grey"}',
    'ACTIVE'
),

-- Stainless Steel Bottle
(
    '30000000-0000-4000-8000-000000000011',
    '20000000-0000-4000-8000-000000000006',
    'BOTTLE-500ML',
    '8991000000011',
    '{"capacity": "500ml", "material": "Stainless Steel"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000012',
    '20000000-0000-4000-8000-000000000006',
    'BOTTLE-750ML',
    '8991000000012',
    '{"capacity": "750ml", "material": "Stainless Steel"}',
    'ACTIVE'
),

-- Ceramic Mug
(
    '30000000-0000-4000-8000-000000000013',
    '20000000-0000-4000-8000-000000000007',
    'MUG-330ML',
    '8991000000013',
    '{"capacity": "330ml", "color": "White"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000014',
    '20000000-0000-4000-8000-000000000007',
    'MUG-450ML',
    '8991000000014',
    '{"capacity": "450ml", "color": "White"}',
    'ACTIVE'
),

-- Notebook
(
    '30000000-0000-4000-8000-000000000015',
    '20000000-0000-4000-8000-000000000008',
    'NOTEBOOK-RULED',
    '8991000000015',
    '{"paper": "Ruled", "size": "A5"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000016',
    '20000000-0000-4000-8000-000000000008',
    'NOTEBOOK-PLAIN',
    '8991000000016',
    '{"paper": "Plain", "size": "A5"}',
    'ACTIVE'
),

-- Ballpoint Pen
(
    '30000000-0000-4000-8000-000000000017',
    '20000000-0000-4000-8000-000000000009',
    'PEN-BLUE',
    '8991000000017',
    '{"ink_color": "Blue", "type": "Ballpoint"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000018',
    '20000000-0000-4000-8000-000000000009',
    'PEN-BLACK',
    '8991000000018',
    '{"ink_color": "Black", "type": "Ballpoint"}',
    'ACTIVE'
),

-- Yoga Mat
(
    '30000000-0000-4000-8000-000000000019',
    '20000000-0000-4000-8000-000000000010',
    'YOGA-MAT-4MM',
    '8991000000019',
    '{"thickness": "4mm", "color": "Purple"}',
    'ACTIVE'
),
(
    '30000000-0000-4000-8000-000000000020',
    '20000000-0000-4000-8000-000000000010',
    'YOGA-MAT-6MM',
    '8991000000020',
    '{"thickness": "6mm", "color": "Purple"}',
    'ACTIVE'
);
