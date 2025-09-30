-- Create extension for UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Drop tables if they exist (for development)
DROP TABLE IF EXISTS "Newsletter" CASCADE;
DROP TABLE IF EXISTS "Wishlist" CASCADE;
DROP TABLE IF EXISTS "Coupon" CASCADE;
DROP TABLE IF EXISTS "Review" CASCADE;
DROP TABLE IF EXISTS "Shipment" CASCADE;
DROP TABLE IF EXISTS "Payment" CASCADE;
DROP TABLE IF EXISTS "Address" CASCADE;
DROP TABLE IF EXISTS "OrderItem" CASCADE;
DROP TABLE IF EXISTS "Order" CASCADE;
DROP TABLE IF EXISTS "CartItem" CASCADE;
DROP TABLE IF EXISTS "Cart" CASCADE;
DROP TABLE IF EXISTS "ProductVariant" CASCADE;
DROP TABLE IF EXISTS "Color" CASCADE;
DROP TABLE IF EXISTS "Size" CASCADE;
DROP TABLE IF EXISTS "ProductImage" CASCADE;
DROP TABLE IF EXISTS "Product" CASCADE;
DROP TABLE IF EXISTS "Brand" CASCADE;
DROP TABLE IF EXISTS "Category" CASCADE;
DROP TABLE IF EXISTS "User" CASCADE;

-- Create User table
CREATE TABLE "User" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "email" VARCHAR(255) UNIQUE NOT NULL,
    "passwordHash" VARCHAR(255) NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "role" VARCHAR(50) DEFAULT 'customer',
    "isEmailVerified" BOOLEAN DEFAULT FALSE,
    "resetToken" VARCHAR(255),
    "resetTokenExpiry" TIMESTAMP,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create Category table
CREATE TABLE "Category" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(255) UNIQUE NOT NULL,
    "slug" VARCHAR(255) UNIQUE NOT NULL,
    "description" TEXT,
    "parentId" UUID,
    "isActive" BOOLEAN DEFAULT TRUE,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("parentId") REFERENCES "Category"("id")
);

-- Create Brand table
CREATE TABLE "Brand" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(255) UNIQUE NOT NULL,
    "slug" VARCHAR(255) UNIQUE NOT NULL,
    "description" TEXT,
    "logo" VARCHAR(500),
    "website" VARCHAR(500),
    "isActive" BOOLEAN DEFAULT TRUE,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create Size table
CREATE TABLE "Size" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(100) UNIQUE NOT NULL,
    "code" VARCHAR(10) UNIQUE NOT NULL,
    "sortOrder" INTEGER DEFAULT 0
);

-- Create Color table
CREATE TABLE "Color" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(100) UNIQUE NOT NULL,
    "hexCode" VARCHAR(7) UNIQUE NOT NULL,
    "sortOrder" INTEGER DEFAULT 0
);

-- Create Product table
CREATE TABLE "Product" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "slug" VARCHAR(255) UNIQUE NOT NULL,
    "title" VARCHAR(255) NOT NULL,
    "description" TEXT,
    "basePriceCents" INTEGER NOT NULL,
    "currency" VARCHAR(3) DEFAULT 'USD',
    "categoryId" UUID NOT NULL,
    "brandId" UUID,
    "sku" VARCHAR(100) UNIQUE,
    "weight" DECIMAL(8,2),
    "dimensions" VARCHAR(100),
    "isActive" BOOLEAN DEFAULT TRUE,
    "isFeatured" BOOLEAN DEFAULT FALSE,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("categoryId") REFERENCES "Category"("id"),
    FOREIGN KEY ("brandId") REFERENCES "Brand"("id")
);

-- Create ProductImage table
CREATE TABLE "ProductImage" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "productId" UUID NOT NULL,
    "url" VARCHAR(500) NOT NULL,
    "alt" VARCHAR(255),
    "isPrimary" BOOLEAN DEFAULT FALSE,
    "sortOrder" INTEGER DEFAULT 0,
    FOREIGN KEY ("productId") REFERENCES "Product"("id") ON DELETE CASCADE
);

-- Create ProductVariant table
CREATE TABLE "ProductVariant" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "productId" UUID NOT NULL,
    "sizeId" UUID,
    "colorId" UUID,
    "sku" VARCHAR(100) UNIQUE NOT NULL,
    "priceCents" INTEGER NOT NULL,
    "stock" INTEGER DEFAULT 0,
    "isActive" BOOLEAN DEFAULT TRUE,
    FOREIGN KEY ("productId") REFERENCES "Product"("id") ON DELETE CASCADE,
    FOREIGN KEY ("sizeId") REFERENCES "Size"("id"),
    FOREIGN KEY ("colorId") REFERENCES "Color"("id"),
    UNIQUE("productId", "sizeId", "colorId")
);

-- Create Cart table
CREATE TABLE "Cart" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "userId" UUID NOT NULL,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE
);

-- Create CartItem table
CREATE TABLE "CartItem" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "cartId" UUID NOT NULL,
    "productId" UUID NOT NULL,
    "variantId" UUID,
    "qty" INTEGER NOT NULL,
    "addedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("cartId") REFERENCES "Cart"("id") ON DELETE CASCADE,
    FOREIGN KEY ("productId") REFERENCES "Product"("id"),
    FOREIGN KEY ("variantId") REFERENCES "ProductVariant"("id"),
    UNIQUE("cartId", "productId", "variantId")
);

-- Create Address table
CREATE TABLE "Address" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "userId" UUID NOT NULL,
    "type" VARCHAR(20) DEFAULT 'shipping',
    "firstName" VARCHAR(100) NOT NULL,
    "lastName" VARCHAR(100) NOT NULL,
    "company" VARCHAR(200),
    "address1" VARCHAR(255) NOT NULL,
    "address2" VARCHAR(255),
    "city" VARCHAR(100) NOT NULL,
    "state" VARCHAR(100) NOT NULL,
    "postalCode" VARCHAR(20) NOT NULL,
    "country" VARCHAR(2) DEFAULT 'US',
    "phone" VARCHAR(20),
    "isDefault" BOOLEAN DEFAULT FALSE,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE
);

-- Create Order table
CREATE TABLE "Order" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "orderNumber" VARCHAR(50) UNIQUE NOT NULL,
    "userId" UUID NOT NULL,
    "status" VARCHAR(50) DEFAULT 'pending',
    "subtotalCents" INTEGER DEFAULT 0,
    "taxCents" INTEGER DEFAULT 0,
    "shippingCents" INTEGER DEFAULT 0,
    "totalCents" INTEGER DEFAULT 0,
    "currency" VARCHAR(3) DEFAULT 'USD',
    "paymentStatus" VARCHAR(50) DEFAULT 'pending',
    "paymentIntentId" VARCHAR(255),
    "shippingAddressId" UUID,
    "billingAddressId" UUID,
    "notes" TEXT,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("userId") REFERENCES "User"("id"),
    FOREIGN KEY ("shippingAddressId") REFERENCES "Address"("id"),
    FOREIGN KEY ("billingAddressId") REFERENCES "Address"("id")
);

-- Create OrderItem table
CREATE TABLE "OrderItem" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "orderId" UUID NOT NULL,
    "productId" UUID NOT NULL,
    "variantId" UUID,
    "title" VARCHAR(255) NOT NULL,
    "size" VARCHAR(50),
    "color" VARCHAR(50),
    "priceCents" INTEGER NOT NULL,
    "qty" INTEGER NOT NULL,
    FOREIGN KEY ("orderId") REFERENCES "Order"("id") ON DELETE CASCADE,
    FOREIGN KEY ("productId") REFERENCES "Product"("id"),
    FOREIGN KEY ("variantId") REFERENCES "ProductVariant"("id"),
    UNIQUE("orderId", "productId", "variantId")
);

-- Create Payment table
CREATE TABLE "Payment" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "orderId" UUID NOT NULL,
    "paymentIntentId" VARCHAR(255) UNIQUE NOT NULL,
    "method" VARCHAR(50) NOT NULL,
    "status" VARCHAR(50) NOT NULL,
    "amountCents" INTEGER NOT NULL,
    "currency" VARCHAR(3) DEFAULT 'USD',
    "gatewayResponse" JSONB,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "processedAt" TIMESTAMP,
    FOREIGN KEY ("orderId") REFERENCES "Order"("id") ON DELETE CASCADE
);

-- Create Shipment table
CREATE TABLE "Shipment" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "orderId" UUID NOT NULL,
    "trackingNumber" VARCHAR(100) UNIQUE,
    "carrier" VARCHAR(100),
    "method" VARCHAR(100),
    "status" VARCHAR(50) DEFAULT 'pending',
    "shippedAt" TIMESTAMP,
    "deliveredAt" TIMESTAMP,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("orderId") REFERENCES "Order"("id") ON DELETE CASCADE
);

-- Create Review table
CREATE TABLE "Review" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "userId" UUID NOT NULL,
    "productId" UUID NOT NULL,
    "rating" INTEGER NOT NULL CHECK ("rating" >= 1 AND "rating" <= 5),
    "title" VARCHAR(255),
    "comment" TEXT,
    "isVerified" BOOLEAN DEFAULT FALSE,
    "isApproved" BOOLEAN DEFAULT FALSE,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE,
    FOREIGN KEY ("productId") REFERENCES "Product"("id") ON DELETE CASCADE,
    UNIQUE("userId", "productId")
);

-- Create Coupon table
CREATE TABLE "Coupon" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "code" VARCHAR(50) UNIQUE NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "description" TEXT,
    "type" VARCHAR(20) NOT NULL CHECK ("type" IN ('percentage', 'fixed')),
    "value" INTEGER NOT NULL,
    "minimumCents" INTEGER,
    "maxUsageCount" INTEGER,
    "currentUsageCount" INTEGER DEFAULT 0,
    "isActive" BOOLEAN DEFAULT TRUE,
    "startDate" TIMESTAMP,
    "endDate" TIMESTAMP,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create Wishlist table
CREATE TABLE "Wishlist" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "userId" UUID NOT NULL,
    "productId" UUID NOT NULL,
    "createdAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE,
    FOREIGN KEY ("productId") REFERENCES "Product"("id") ON DELETE CASCADE,
    UNIQUE("userId", "productId")
);

-- Create Newsletter table
CREATE TABLE "Newsletter" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "email" VARCHAR(255) UNIQUE NOT NULL,
    "isActive" BOOLEAN DEFAULT TRUE,
    "subscribedAt" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "unsubscribedAt" TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX idx_user_email ON "User"("email");
CREATE INDEX idx_product_category ON "Product"("categoryId");
CREATE INDEX idx_product_brand ON "Product"("brandId");
CREATE INDEX idx_product_active ON "Product"("isActive");
CREATE INDEX idx_product_featured ON "Product"("isFeatured");
CREATE INDEX idx_order_user ON "Order"("userId");
CREATE INDEX idx_order_status ON "Order"("status");
CREATE INDEX idx_cart_user ON "Cart"("userId");
CREATE INDEX idx_review_product ON "Review"("productId");
CREATE INDEX idx_review_approved ON "Review"("isApproved");