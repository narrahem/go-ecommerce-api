-- 1. Base Roles
INSERT INTO roles (name, description) VALUES
    ('CUSTOMER', 'Standard e-commerce customer account'),
    ('ADMIN', 'Full administrative access to manage store, catalog, and operations'),
    ('WAREHOUSE_MANAGER', 'Manages inventory, stock movements, and shipments')
ON CONFLICT (name) DO NOTHING;

-- 2. Core Granular Permissions
INSERT INTO permissions (name, description) VALUES
    -- Catalog & Products
    ('catalog:read', 'Browse products, categories, variants, and images'),
    ('catalog:write', 'Create, update, or archive catalog items'),

    -- Inventory & Warehouses
    ('inventory:read', 'View warehouse stock and ledger transactions'),
    ('inventory:write', 'Adjust quantities, restock, and manage allocations'),

    -- Orders
    ('orders:read_own', 'View personal orders and delivery timelines'),
    ('orders:read_all', 'View all customer orders platform-wide'),
    ('orders:manage', 'Update order statuses, cancel items, or manage workflows'),

    -- Shipments & Logistics
    ('shipments:read', 'View shipment tracking and carrier statuses'),
    ('shipments:write', 'Create shipments, assign waybills, and mark dispatches'),

    -- Payments, Refunds & Wallet
    ('payments:read', 'Inspect payment gateway logs and statuses'),
    ('refunds:manage', 'Authorize and execute refunds to gateway or wallet'),
    ('wallets:read_own', 'Check personal wallet balance and ledger history'),
    ('wallets:manage', 'Adjust or audit customer wallet balances'),

    -- Returns & Exchanges
    ('returns:request_own', 'Submit return or exchange requests for eligible items'),
    ('returns:manage', 'Review, approve, or reject return submissions'),

    -- Marketing & Discounts
    ('discounts:read', 'View active promo campaigns and coupon constraints'),
    ('discounts:write', 'Create and configure promo rules, limits, and caps'),

    -- Administration & Users
    ('users:read_all', 'View registered user records and active devices'),
    ('users:manage', 'Update account statuses, ban accounts, or revoke tokens'),
    ('roles:manage', 'Manage role definitions and assign access permissions')
ON CONFLICT (name) DO NOTHING;

-- 3. Role Permission Mappings
-- Customer Permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'CUSTOMER'
  AND p.name IN (
      'catalog:read',
      'orders:read_own',
      'returns:request_own',
      'wallets:read_own'
  )
ON CONFLICT DO NOTHING;

-- Warehouse Manager Permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'WAREHOUSE_MANAGER'
  AND p.name IN (
      'catalog:read',
      'inventory:read',
      'inventory:write',
      'shipments:read',
      'shipments:write'
  )
ON CONFLICT DO NOTHING;

-- Admin Permissions (All)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'ADMIN'
ON CONFLICT DO NOTHING;