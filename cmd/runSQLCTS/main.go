package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/luis13005/sqlc/internal/db"
)

type CourseDB struct {
	dbConn *sql.DB
	*db.Queries
}

func newCourseDB(dbConn *sql.DB) *CourseDB {
	return &CourseDB{
		dbConn:  dbConn,
		Queries: db.New(dbConn),
	}
}

func main() {
	ctx := context.Background()

	dbConn, err := sql.Open("postgres", "postgres://admin:admin@localhost:5432/faculdade?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer dbConn.Close()

	courseDB := newCourseDB(dbConn)

	courses, err := courseDB.ListCourses(ctx)

	fmt.Println(courses)
	// idCategory := uuid.NewString()

	// categoryParam := db.CreateCategoryParams{ID: idCategory,
	// 	Name:        "BackEnd",
	// 	Description: sql.NullString{String: "BackEnd Golang", Valid: true},
	// }

	// courseParam := db.CreateCourseParams{ID: uuid.NewString(),
	// 	Name:        "Pós GOLANG",
	// 	Price:       "5000.50",
	// 	Description: sql.NullString{String: "Curso de BackEnd em go", Valid: true},
	// 	CategoryID:  idCategory}

	// err = courseDB.CreateCourseAndCategory(ctx, categoryParam, courseParam)

	// if err != nil {
	// 	fmt.Println(err.Error())
	// }

	// categories, _ := courseDB.ListCategories(ctx)
	// fmt.Println(categories)
}

func (c *CourseDB) callTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := c.dbConn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	q := db.New(tx)
	err = fn(q)
	if err != nil {
		if erRb := tx.Rollback(); erRb != nil {
			return fmt.Errorf("Erro no rollback: %v, erro original: %w", erRb, err)
		}
		return err
	}
	return tx.Commit()
}

func (c *CourseDB) CreateCourseAndCategory(ctx context.Context, argsCategory db.CreateCategoryParams, argsCourse db.CreateCourseParams) error {
	err := c.callTx(ctx, func(*db.Queries) error {
		_, err := c.CreateCategory(ctx, argsCategory)
		if err != nil {
			return err
		}

		err = c.CreateCourse(ctx, argsCourse)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return err
	}

	return nil
}
