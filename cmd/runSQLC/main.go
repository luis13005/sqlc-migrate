package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/luis13005/sqlc/internal/db"
)

func main() {
	ctx := context.Background()

	dbConn, err := sql.Open("postgres", "postgres://admin:admin@localhost:5432/faculdade?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer dbConn.Close()

	queries := db.New(dbConn)
	// _, err = queries.CreateCategory(ctx, db.CreateCategoryParams{
	// 	ID:          uuid.New().String(),
	// 	Name:        "BackEnd",
	// 	Description: sql.NullString{String: "Curso de BackEnd", Valid: true},
	// })
	// if err != nil {
	// 	panic(err)
	// }

	// categories, err := queries.ListCategories(ctx)
	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(categories)

	_, err = queries.UpdateCategory(ctx, db.UpdateCategoryParams{Name: "Tchau",
		Description: sql.NullString{
			String: "Esse foi o primeiro a ser inserido", Valid: true},
		ID: "2d42b64c-b04e-49f3-8b3e-2d9a5ec84e0e"})

	if err != nil {
		panic(err)
	}

	categories, err := queries.ListCategories(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Println(categories)

	_, err = queries.DeleteCategory(ctx, "2d42b64c-b04e-49f3-8b3e-2d9a5ec84e0e")
	if err != nil {
		panic(err)
	}

	categories, err = queries.ListCategories(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Println(categories)

}
