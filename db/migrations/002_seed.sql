INSERT INTO products (slug, title, description, price_cents, currency, stock)
VALUES
  ('tshirt-basic', 'Basic T-Shirt', 'Comfortable cotton t-shirt', 1500, 'USD', 100)
ON CONFLICT DO NOTHING;