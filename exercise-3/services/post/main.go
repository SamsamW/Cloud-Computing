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
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type BookStore struct {
	MongoID     primitive.ObjectID `bson:"_id,omitempty" json:"-"`
	ID          string             `bson:"custom_id" json:"id"`
	BookName    string             `bson:"book_name" json:"title"`
	BookAuthor  string             `bson:"book_author" json:"author"`
	BookEdition string             `bson:"book_edition,omitempty" json:"edition,omitempty"`
	BookPages   string             `bson:"book_pages,omitempty" json:"pages,omitempty"`
	BookYear    string             `bson:"book_year,omitempty" json:"year,omitempty"`
}

func prepareDatabase(client *mongo.Client, dbName string, collecName string) (*mongo.Collection, error) {
	return client.Database(dbName).Collection(collecName), nil
}

func createBookHandler(coll *mongo.Collection) echo.HandlerFunc {
	return func(c echo.Context) error {
		var newBook BookStore

		if err := c.Bind(&newBook); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		}

		if newBook.ID == "" || newBook.BookName == "" || newBook.BookAuthor == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "id, title, and author are required"})
		}

		filter := bson.M{
			"custom_id":    newBook.ID,
			"book_name":    newBook.BookName,
			"book_author":  newBook.BookAuthor,
			"book_edition": newBook.BookEdition,
			"book_pages":   newBook.BookPages,
			"book_year":    newBook.BookYear,
		}

		count, err := coll.CountDocuments(context.TODO(), filter)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to check duplicates"})
		}

		if count > 0 {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Duplicate book entry"})
		}

		newBook.MongoID = primitive.NewObjectID()
		_, err = coll.InsertOne(context.TODO(), newBook)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to insert book"})
		}

		return c.NoContent(http.StatusCreated)
	}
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
		fmt.Println("Failed to create MongoDB client")
		os.Exit(1)
	}
	defer client.Disconnect(ctx)

	if err = client.Ping(ctx, readpref.Primary()); err != nil {
		fmt.Println("MongoDB is not reachable")
		os.Exit(1)
	}

	coll, err := prepareDatabase(client, "exercise-2", "information")
	if err != nil {
		fmt.Println("Failed to prepare collection")
		os.Exit(1)
	}

	e := echo.New()
	e.Use(middleware.Logger())

	e.POST("/api/books", createBookHandler(coll))

	e.Logger.Fatal(e.Start(":3030"))
}
