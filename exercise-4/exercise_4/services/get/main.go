package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type BookStore struct {
	ID          string `bson:"custom_id" json:"id"`
	BookName    string `bson:"book_name" json:"title"`
	BookAuthor  string `bson:"book_author" json:"author"`
	BookEdition string `bson:"book_edition,omitempty" json:"edition,omitempty"`
	BookPages   string `bson:"book_pages,omitempty" json:"pages,omitempty"`
	BookYear    string `bson:"book_year,omitempty" json:"year,omitempty"`
}

func findAllBooks(coll *mongo.Collection) []map[string]interface{} {
	cursor, err := coll.Find(context.TODO(), bson.D{})
	if err != nil {
		panic(err)
	}
	var results []BookStore
	if err = cursor.All(context.TODO(), &results); err != nil {
		panic(err)
	}

	var ret []map[string]interface{}
	for _, res := range results {
		m := map[string]interface{}{
			"id":      res.ID,
			"title":   res.BookName,
			"author":  res.BookAuthor,
			"edition": res.BookEdition,
			"pages":   res.BookPages,
			"year":    res.BookYear,
		}
		ret = append(ret, m)
	}
	return ret
}

func prepareDatabase(client *mongo.Client, dbName string, collecName string) (*mongo.Collection, error) {
	db := client.Database(dbName)
	return db.Collection(collecName), nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	uri := os.Getenv("DATABASE_URI")
	if uri == "" {
		fmt.Println("Missing DATABASE_URI")
		os.Exit(1)
	}

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		fmt.Println("Mongo client creation failed")
		os.Exit(1)
	}

	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		fmt.Println("Failed to connect to MongoDB")
		os.Exit(1)
	}
	defer client.Disconnect(ctx)

	coll, err := prepareDatabase(client, "exercise-2", "information")
	if err != nil {
		fmt.Println("Failed to access collection")
		os.Exit(1)
	}

	e := echo.New()
	e.Use(middleware.Logger())

	// Provide JSON API endpoint
	e.GET("/api/books", func(c echo.Context) error {
		books := findAllBooks(coll)
		return c.JSON(http.StatusOK, books)
	})

	e.Logger.Fatal(e.Start(":3030"))
}
