-- name: ListCatalog :many
-- Every product, sold ones first, as the seller app orders them.
SELECT p.id, p.name, p.price, coalesce(p.image_url, '')::text AS image_url, coalesce(p.is_active, false)::bool AS sold
FROM tenant_products p WHERE p.tenant_id = @tenant_id
ORDER BY sold DESC, p.popularity_rank ASC NULLS LAST, p.price, lower(p.name);

-- name: GetCatalogProduct :one
SELECT id, name, price, coalesce(image_url, '')::text AS image_url, coalesce(is_active, false)::bool AS sold
FROM tenant_products WHERE id = @id AND tenant_id = @tenant_id FOR UPDATE;

-- name: CreateProduct :one
-- status is what v1 reads.
INSERT INTO tenant_products (tenant_id, name, price, image_url, image_path, is_active, status)
VALUES (@tenant_id, @name, @price, sqlc.narg(image_url), sqlc.narg(image_path), @sold::bool, CASE WHEN @sold::bool THEN 'active' ELSE 'inactive' END)
RETURNING id;

-- name: UpdateProduct :exec
UPDATE tenant_products SET name = @name, price = @price, updated_at = now(), is_active = @sold::bool,
    image_path = CASE WHEN image_url IS DISTINCT FROM sqlc.narg(image_url) THEN sqlc.narg(image_path) ELSE image_path END,
    image_url = sqlc.narg(image_url),
    status = CASE WHEN @sold::bool = coalesce(is_active, false) THEN status WHEN @sold::bool THEN 'active' ELSE 'inactive' END
WHERE id = @id AND tenant_id = @tenant_id;

-- name: ListSupplyLinks :many
-- Which items go in which products, for the items we have.
SELECT l.item_id, l.product_id, i.name AS item, coalesce(i.icon, '')::text AS icon, p.name AS product
FROM supply_item_products l
JOIN supply_items i ON i.id = l.item_id AND i.deleted_at IS NULL
JOIN tenant_products p ON p.id = l.product_id
WHERE l.tenant_id = @tenant_id
ORDER BY lower(i.name), lower(p.name);

-- name: UnlinkProduct :exec
-- A product's items that are no longer picked; a removed item keeps its links, for when it is brought back.
DELETE FROM supply_item_products l USING supply_items i
WHERE l.product_id = @product_id AND l.tenant_id = @tenant_id AND i.id = l.item_id AND i.deleted_at IS NULL AND l.item_id <> ALL(@items::uuid[]);

-- name: LinkProduct :exec
INSERT INTO supply_item_products (tenant_id, product_id, item_id)
SELECT i.tenant_id, @product_id, i.id FROM supply_items i WHERE i.tenant_id = @tenant_id AND i.deleted_at IS NULL AND i.id = ANY(@items::uuid[])
ON CONFLICT DO NOTHING;

-- name: CountSupplyItems :one
SELECT count(*) FROM supply_items WHERE tenant_id = @tenant_id AND deleted_at IS NULL AND id = ANY(@ids::uuid[]);

-- name: UnlinkSupplyItem :exec
DELETE FROM supply_item_products WHERE item_id = @item_id AND tenant_id = @tenant_id AND product_id <> ALL(@products::uuid[]);

-- name: LinkSupplyItem :exec
INSERT INTO supply_item_products (tenant_id, item_id, product_id)
SELECT p.tenant_id, @item_id, p.id FROM tenant_products p WHERE p.tenant_id = @tenant_id AND p.id = ANY(@products::uuid[])
ON CONFLICT DO NOTHING;

-- name: CountProducts :one
SELECT count(*) FROM tenant_products WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]);
