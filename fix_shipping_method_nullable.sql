-- Fix shipping_method_id to be nullable
-- Run this to fix the foreign key constraint issue

-- Step 1: Drop the foreign key constraint
ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_shipping_methods_orders;

-- Step 2: Make shipping_method_id nullable
ALTER TABLE orders ALTER COLUMN shipping_method_id DROP NOT NULL;

-- Step 3: Re-add the foreign key constraint with ON DELETE SET NULL
ALTER TABLE orders 
ADD CONSTRAINT fk_shipping_methods_orders 
FOREIGN KEY (shipping_method_id) 
REFERENCES shipping_methods(id) 
ON DELETE SET NULL;

-- Verify the change
\d orders
