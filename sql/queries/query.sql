-- name: ListCategories :many
SELECT * FROM categories;

-- name: GeCategory :one
SELECT * FROM categories
WHERE ID = $1;

-- name: CreateCategory :execresult
INSERT INTO categories (id,name,description)
VALUES ($1,$2,$3);

-- name: UpdateCategory :execresult
UPDATE categories set name = $1, description = $2 
where ID = $3;

-- name: DeleteCategory :execresult
DELETE FROM categories where ID = $1;

-- name: CreateCourse :exec
INSERT INTO courses (id, name,price, description, category_id)
VALUES ($1,$2,$3,$4,$5);

-- name: ListCourses :many
SELECT c.*, ca.name FROM courses c
INNER JOIN categories ca on ca.id = c.category_id;