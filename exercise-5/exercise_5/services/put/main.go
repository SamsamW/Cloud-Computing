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

func prepareDatabase(client *mongo.Client, dbName, collecName string) (*mongo.Collection, error) {
	return client.Database(dbName).Collection(collecName), nil
}

func updateBookHandler(coll *mongo.Collection) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")
		if id == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Missing book id in path"})
		}

		var updatedData BookStore
		if err := c.Bind(&updatedData); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		}

		updateFields := bson.D{}
		if updatedData.BookName != "" {
			updateFields = append(updateFields, bson.E{Key: "book_name", Value: updatedData.BookName})
		}
		if updatedData.BookAuthor != "" {
			updateFields = append(updateFields, bson.E{Key: "book_author", Value: updatedData.BookAuthor})
		}
		if updatedData.BookEdition != "" {
			updateFields = append(updateFields, bson.E{Key: "book_edition", Value: updatedData.BookEdition})
		}
		if updatedData.BookPages != "" {
			updateFields = append(updateFields, bson.E{Key: "book_pages", Value: updatedData.BookPages})
		}
		if updatedData.BookYear != "" {
			updateFields = append(updateFields, bson.E{Key: "book_year", Value: updatedData.BookYear})
		}

		if len(updateFields) == 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "No fields to update"})
		}

		filter := bson.M{"custom_id": id}
		update := bson.D{{Key: "$set", Value: updateFields}}

		result, err := coll.UpdateOne(context.TODO(), filter, update)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update book"})
		}
		if result.MatchedCount == 0 {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Book not found"})
		}

		return c.NoContent(http.StatusOK)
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
		fmt.Println("Failed to connect to MongoDB")
		os.Exit(1)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		fmt.Println("MongoDB is not reachable")
		os.Exit(1)
	}

	coll, err := prepareDatabase(client, "exercise-2", "information")
	if err != nil {
		fmt.Println("Failed to get collection")
		os.Exit(1)
	}

	e := echo.New()
	e.Use(middleware.Logger())

	e.PUT("/api/books/:id", updateBookHandler(coll))

	e.Logger.Fatal(e.Start(":8080"))
}
