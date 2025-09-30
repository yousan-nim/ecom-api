-- Insert sample categories for clothing brand
INSERT INTO "Category" (id, name, slug, description) VALUES
  (uuid_generate_v4(), 'Men', 'men', 'Men''s clothing collection'),
  (uuid_generate_v4(), 'Women', 'women', 'Women''s clothing collection'),
  (uuid_generate_v4(), 'Kids', 'kids', 'Kids'' clothing collection');

-- Get category IDs for subcategories
WITH category_ids AS (
  SELECT id as men_id, 'men' as name FROM "Category" WHERE slug = 'men'
  UNION ALL
  SELECT id as women_id, 'women' as name FROM "Category" WHERE slug = 'women'
  UNION ALL
  SELECT id as kids_id, 'kids' as name FROM "Category" WHERE slug = 'kids'
)

-- Insert subcategories
INSERT INTO "Category" (id, name, slug, description, "parentId")
SELECT
  uuid_generate_v4(),
  CASE
    WHEN c.name = 'men' THEN 'T-Shirts'
    WHEN c.name = 'women' THEN 'Dresses'
    WHEN c.name = 'kids' THEN 'T-Shirts'
  END,
  CASE
    WHEN c.name = 'men' THEN 'men-t-shirts'
    WHEN c.name = 'women' THEN 'women-dresses'
    WHEN c.name = 'kids' THEN 'kids-t-shirts'
  END,
  CASE
    WHEN c.name = 'men' THEN 'Men''s t-shirts and tops'
    WHEN c.name = 'women' THEN 'Women''s dresses'
    WHEN c.name = 'kids' THEN 'Kids'' t-shirts and tops'
  END,
  c.men_id
FROM category_ids c;

-- Insert more subcategories
INSERT INTO "Category" (id, name, slug, description, "parentId")
SELECT
  uuid_generate_v4(),
  sub.name,
  sub.slug,
  sub.description,
  p.id
FROM "Category" p
CROSS JOIN (
  VALUES
    ('Shirts', 'men-shirts', 'Men''s casual and formal shirts'),
    ('Jeans', 'men-jeans', 'Men''s denim jeans'),
    ('Jackets', 'men-jackets', 'Men''s jackets and outerwear'),
    ('Tops', 'women-tops', 'Women''s tops and blouses'),
    ('Jeans', 'women-jeans', 'Women''s denim jeans'),
    ('Skirts', 'women-skirts', 'Women''s skirts'),
    ('Shorts', 'kids-shorts', 'Kids'' shorts'),
    ('Pants', 'kids-pants', 'Kids'' pants')
) AS sub(name, slug, description)
WHERE (p.slug = 'men' AND sub.slug LIKE 'men-%')
   OR (p.slug = 'women' AND sub.slug LIKE 'women-%')
   OR (p.slug = 'kids' AND sub.slug LIKE 'kids-%');

-- Insert sample brand
INSERT INTO "Brand" (id, name, slug, description, website) VALUES
  (uuid_generate_v4(), 'StyleCo', 'styleco', 'Premium clothing brand for modern lifestyle', 'https://styleco.com');

-- Insert sizes
INSERT INTO "Size" (id, name, code, "sortOrder") VALUES
  (uuid_generate_v4(), 'Extra Small', 'XS', 1),
  (uuid_generate_v4(), 'Small', 'S', 2),
  (uuid_generate_v4(), 'Medium', 'M', 3),
  (uuid_generate_v4(), 'Large', 'L', 4),
  (uuid_generate_v4(), 'Extra Large', 'XL', 5),
  (uuid_generate_v4(), '2X Large', 'XXL', 6);

-- Insert colors
INSERT INTO "Color" (id, name, "hexCode", "sortOrder") VALUES
  (uuid_generate_v4(), 'Black', '#000000', 1),
  (uuid_generate_v4(), 'White', '#FFFFFF', 2),
  (uuid_generate_v4(), 'Navy Blue', '#000080', 3),
  (uuid_generate_v4(), 'Gray', '#808080', 4),
  (uuid_generate_v4(), 'Red', '#FF0000', 5),
  (uuid_generate_v4(), 'Green', '#008000', 6),
  (uuid_generate_v4(), 'Blue', '#0000FF', 7);

-- Insert sample products
WITH brand_id AS (SELECT id FROM "Brand" WHERE slug = 'styleco'),
     tshirt_category AS (SELECT id FROM "Category" WHERE slug = 'men-t-shirts'),
     dress_category AS (SELECT id FROM "Category" WHERE slug = 'women-dresses')

INSERT INTO "Product" (id, slug, title, description, "basePriceCents", "categoryId", "brandId", sku, "isFeatured")
SELECT
  uuid_generate_v4(),
  p.slug,
  p.title,
  p.description,
  p.price_cents,
  CASE
    WHEN p.category = 'tshirt' THEN tc.id
    WHEN p.category = 'dress' THEN dc.id
  END,
  b.id,
  p.sku,
  p.featured
FROM brand_id b
CROSS JOIN tshirt_category tc
CROSS JOIN dress_category dc
CROSS JOIN (
  VALUES
    ('classic-mens-tshirt', 'Classic Men''s T-Shirt', 'Comfortable cotton t-shirt perfect for everyday wear', 2999, 'tshirt', 'TSH001', true),
    ('premium-polo-shirt', 'Premium Polo Shirt', 'High-quality polo shirt for smart casual occasions', 4999, 'tshirt', 'TSH002', false),
    ('elegant-summer-dress', 'Elegant Summer Dress', 'Beautiful flowy dress perfect for summer occasions', 7999, 'dress', 'DRS001', true),
    ('casual-midi-dress', 'Casual Midi Dress', 'Comfortable midi dress for daily wear', 5999, 'dress', 'DRS002', false)
) AS p(slug, title, description, price_cents, category, sku, featured);

-- Create admin user
INSERT INTO "User" (id, email, "passwordHash", name, role, "isEmailVerified") VALUES
  (uuid_generate_v4(), 'admin@styleco.com', '$2a$10$rBVNQOQaXMN3ePcqNwGKoOHaXu.YPvBpZLEsxg3.RGd/hR3OmFz5W', 'Admin User', 'admin', true);

-- Create sample customer
INSERT INTO "User" (id, email, "passwordHash", name, role, "isEmailVerified") VALUES
  (uuid_generate_v4(), 'customer@example.com', '$2a$10$rBVNQOQaXMN3ePcqNwGKoOHaXu.YPvBpZLEsxg3.RGd/hR3OmFz5W', 'John Doe', 'customer', true);

-- Insert product variants with sizes and colors
WITH products AS (SELECT id, sku FROM "Product" WHERE sku IN ('TSH001', 'TSH002', 'DRS001', 'DRS002')),
     sizes AS (SELECT id, code FROM "Size" WHERE code IN ('S', 'M', 'L', 'XL')),
     colors AS (SELECT id, name FROM "Color" WHERE name IN ('Black', 'White', 'Navy Blue', 'Gray'))

INSERT INTO "ProductVariant" (id, "productId", "sizeId", "colorId", sku, "priceCents", stock)
SELECT
  uuid_generate_v4(),
  p.id,
  s.id,
  c.id,
  p.sku || '-' || s.code || '-' || REPLACE(LOWER(c.name), ' ', '-'),
  CASE
    WHEN p.sku LIKE 'TSH%' THEN 2999
    WHEN p.sku LIKE 'DRS%' THEN
      CASE WHEN p.sku = 'DRS001' THEN 7999 ELSE 5999 END
  END,
  FLOOR(RANDOM() * 50) + 10  -- Random stock between 10-60
FROM products p
CROSS JOIN sizes s
CROSS JOIN colors c
WHERE (p.sku LIKE 'TSH%' AND c.name IN ('Black', 'White', 'Navy Blue', 'Gray'))
   OR (p.sku LIKE 'DRS%' AND c.name IN ('Black', 'Navy Blue'));

-- Insert product images
WITH products AS (SELECT id, slug FROM "Product")
INSERT INTO "ProductImage" (id, "productId", url, alt, "isPrimary", "sortOrder")
SELECT
  uuid_generate_v4(),
  p.id,
  '/images/products/' || p.slug || '-' || (row_number() OVER (PARTITION BY p.id ORDER BY p.id)) || '.jpg',
  p.slug || ' image ' || (row_number() OVER (PARTITION BY p.id ORDER BY p.id)),
  row_number() OVER (PARTITION BY p.id ORDER BY p.id) = 1,
  row_number() OVER (PARTITION BY p.id ORDER BY p.id)
FROM products p
CROSS JOIN generate_series(1, 3) -- 3 images per product;