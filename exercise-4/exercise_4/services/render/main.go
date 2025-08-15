package main

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Defines a "model" that we can use to communicate with the
// frontend or the database
type BookStore struct {
	MongoID     primitive.ObjectID `bson:"_id,omitempty" json:"-"`
	ID          string             `bson:"custom_id" json:"id"`
	BookName    string             `bson:"book_name" json:"title"`
	BookAuthor  string             `bson:"book_author" json:"author"`
	BookEdition string             `bson:"book_edition,omitempty" json:"edition,omitempty"`
	BookPages   string             `bson:"book_pages,omitempty" json:"pages,omitempty"`
	BookYear    string             `bson:"book_year,omitempty" json:"year,omitempty"`
}

// Wraps the "Template" struct to associate a necessary method
// to determine the rendering procedure
type Template struct {
	tmpl *template.Template
}

// Preload the available templates for the view folder.
// This builds a local "database" of all available "blocks"
// to render upon request, i.e., replace the respective
// variable or expression.
// For more on templating, visit https://jinja.palletsprojects.com/en/3.0.x/templates/
// to get to know more about templating
// You can also read Golang's documentation on their templating
// https://pkg.go.dev/text/template
func loadTemplates() *Template {
	return &Template{
		tmpl: template.Must(template.ParseGlob("views/*.html")),
	}
}

// Method definition of the required "Render" to be passed for the Rendering
// engine.
// Contraire to method declaration, such syntax defines methods for a given
// struct. "Interfaces" and "structs" can have methods associated with it.
// The difference lies that interfaces declare methods whether struct only
// implement them, i.e., only define them. Such differentiation is important
// for a compiler to ensure types provide implementations of such methods.
func (t *Template) Render(w io.Writer, name string, data interface{}, ctx echo.Context) error {
	return t.tmpl.ExecuteTemplate(w, name, data)
}

// Here we make sure the connection to the database is correct and initial
// configurations exists. Otherwise, we create the proper database and collection
// we will store the data.
// To ensure correct management of the collection, we create a return a
// reference to the collection to always be used. Make sure if you create other
// files, that you pass the proper value to ensure communication with the
// database
// More on what bson means: https://www.mongodb.com/docs/drivers/go/current/fundamentals/bson/
func prepareDatabase(client *mongo.Client, dbName string, collecName string) (*mongo.Collection, error) {
	db := client.Database(dbName)

	names, err := db.ListCollectionNames(context.TODO(), bson.D{{}})
	if err != nil {
		return nil, err
	}
	if !slices.Contains(names, collecName) {
		cmd := bson.D{{"create", collecName}}
		var result bson.M
		if err = db.RunCommand(context.TODO(), cmd).Decode(&result); err != nil {
			log.Fatal(err)
			return nil, err
		}
	}

	coll := db.Collection(collecName)
	return coll, nil
}

// Prepare initial data - insert only if no exact duplicate exists
func prepareData(client *mongo.Client, coll *mongo.Collection) {
	startData := []BookStore{
		{
			ID:          "example1",
			BookName:    "The Vortex",
			BookAuthor:  "José Eustasio Rivera",
			BookEdition: "958-30-0804-4",
			BookPages:   "292",
			BookYear:    "1924",
		},
		{
			ID:          "example2",
			BookName:    "Frankenstein",
			BookAuthor:  "Mary Shelley",
			BookEdition: "978-3-649-64609-9",
			BookPages:   "280",
			BookYear:    "1818",
		},
		{
			ID:          "example3",
			BookName:    "The Black Cat",
			BookAuthor:  "Edgar Allan Poe",
			BookEdition: "978-3-99168-238-7",
			BookPages:   "280",
			BookYear:    "1843",
		},
	}

	for _, book := range startData {
		// Check for duplicates by all fields except MongoID
		filter := bson.M{
			"custom_id":    book.ID,
			"book_name":    book.BookName,
			"book_author":  book.BookAuthor,
			"book_edition": book.BookEdition,
			"book_pages":   book.BookPages,
			"book_year":    book.BookYear,
		}

		count, err := coll.CountDocuments(context.TODO(), filter)
		if err != nil {
			panic(err)
		}
		if count == 0 {
			book.MongoID = primitive.NewObjectID()
			res, err := coll.InsertOne(context.TODO(), book)
			if err != nil {
				panic(err)
			} else {
				fmt.Printf("Inserted: %+v\n", res.InsertedID)
			}
		}
	}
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
    for i, res := range results {
        m := map[string]interface{}{
            "id":      res.ID,
            "title":   res.BookName,
            "author":  res.BookAuthor,
            "edition": res.BookEdition,
            "pages":   res.BookPages,
            "year":    res.BookYear,
        }
        fmt.Printf("Book %d: %+v\n", i, m) // Debug log
        ret = append(ret, m)
    }

    return ret
}


func findAllYears(coll *mongo.Collection) ([]string, error) {
	years, err := coll.Distinct(context.TODO(), "book_year", bson.D{})
	if err != nil {
		return nil, err
	}

	var yearList []string
	for _, year := range years {
		if yStr, ok := year.(string); ok && yStr != "" {
			yearList = append(yearList, yStr)
		}
	}
	return yearList, nil
}

func findAllAuthors(coll *mongo.Collection) ([]string, error) {
	authors, err := coll.Distinct(context.TODO(), "book_author", bson.D{})
	if err != nil {
		return nil, err
	}

	var authorNames []string
	for _, author := range authors {
		if aStr, ok := author.(string); ok && aStr != "" {
			authorNames = append(authorNames, aStr)
		}
	}
	return authorNames, nil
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

		// Check for exact duplicate (except MongoID)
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
			// Duplicate found, do NOT insert, return 409 Conflict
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

		// Build update document dynamically, exclude id and MongoID from updates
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
	// Connect to the database. Such defer keywords are used once the local
	// context returns; for this case, the local context is the main function
	// By user defer function, we make sure we don't leave connections
	// dangling despite the program crashing. Isn't this nice? :D
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	uri := os.Getenv("DATABASE_URI")
	if len(uri) == 0 {
		fmt.Printf("failure to load env variable\n")
		os.Exit(1)
	}

	// TODO: make sure to pass the proper username, password, and port
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		fmt.Printf("failed to create client for MongoDB\n")
		os.Exit(1)
	}

	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		fmt.Printf("failed to connect to MongoDB, please make sure the database is running\n")
		os.Exit(1)
	}

	// This is another way to specify the call of a function. You can define inline
	// functions (or anonymous functions, similar to the behavior in Python)
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()

	// You can use such name for the database and collection, or come up with
	// one by yourself!
	coll, err := prepareDatabase(client, "exercise-2", "information")

	prepareData(client, coll)

	// Here we prepare the server
	e := echo.New()

	// Define our custom renderer
	e.Renderer = loadTemplates()

	// Log the requests. Please have a look at echo's documentation on more
	// middleware
	e.Use(middleware.Logger())

	e.Static("/css", "css")

	// Endpoint definition. Here, we divided into two groups: top-level routes
	// starting with /, which usually serve webpages. For our RESTful endpoints,
	// we prefix the route with /api to indicate more information or resources
	// are available under such route.
	// Web pages
	e.GET("/", func(c echo.Context) error {
		return c.Render(http.StatusOK, "index", nil)
	})

	e.GET("/books", func(c echo.Context) error {
		books := findAllBooks(coll)
		return c.Render(http.StatusOK, "book-table", books)
	})

	// Render authors page with authors list
	e.GET("/authors", func(c echo.Context) error {
		authors, err := findAllAuthors(coll)
		if err != nil {
			return c.String(http.StatusInternalServerError, "Failed to fetch authors")
		}
		return c.Render(http.StatusOK, "authors-table", authors)
	})

	// Render years page with years list
	e.GET("/years", func(c echo.Context) error {
		years, err := findAllYears(coll)
		if err != nil {
			return c.String(http.StatusInternalServerError, "Failed to fetch years")
		}
		return c.Render(http.StatusOK, "years-table", years)
	})

	e.GET("/search", func(c echo.Context) error {
		return c.Render(http.StatusOK, "search-bar", nil)
	})

	e.GET("/create", func(c echo.Context) error {
		return c.Render(http.StatusOK, "create", nil)
	})

	// API endpoints
	e.GET("/api/books", func(c echo.Context) error {
		books := findAllBooks(coll)
		return c.JSON(http.StatusOK, books)
	})

	e.POST("/api/books", createBookHandler(coll))
	e.PUT("/api/books/:id", updateBookHandler(coll))
	e.DELETE("/api/books/:id", deleteBookHandler(coll))

	e.Logger.Fatal(e.Start(":3030"))
}