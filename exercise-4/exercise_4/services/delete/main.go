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
	ID string `bson:"custom_id" json:"id"`
}

func prepareDatabase(client *mongo.Client, dbName string, collecName string) (*mongo.Collection, error) {
	return client.Database(dbName).Collection(collecName), nil
}

func deleteBookHandler(coll *mongo.Collection) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")
		if id == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Missing book id in path"})
		}

		filter := bson.M{"custom_id": id}

		result, err := coll.DeleteOne(context.TODO(), filter)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete book"})
		}
		if result.DeletedCount == 0 {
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
		fmt.Println("Failed to create MongoDB client")
		os.Exit(1)
	}
	defer client.Disconnect(ctx)

	if err = client.Ping(ctx, readpref.Primary()); err != nil {
		fmt.Printf("MongoDB is not reachable: %v\n", err)
		os.Exit(1)
	}

	coll, err := prepareDatabase(client, "exercise-4", "information")
	if err != nil {
		fmt.Println("Failed to prepare collection")
		os.Exit(1)
	}

	e := echo.New()
	e.Use(middleware.Logger())

	e.DELETE("/api/books/:id", deleteBookHandler(coll))

	e.Logger.Fatal(e.Start(":3030"))
}
