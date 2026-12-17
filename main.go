package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Todo struct {
	ID        bson.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Completed bool          `json:"completed"`
	Body      string        `json:"body"`
}

var collection *mongo.Collection

func main() {

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	MONGODB_URI := os.Getenv("MONGODB_URI")
	if MONGODB_URI == "" {
		log.Fatal("MONGODB_URI is required")
	}

	// Connect MongoDB
	clientOptions := options.Client().ApplyURI(MONGODB_URI)

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		log.Fatal("MongoDB connect error:", err)
	}

	defer client.Disconnect(context.Background())

	err = client.Ping(context.Background(), nil)
	if err != nil {
		log.Fatal("MongoDB ping error:", err)
	}

	fmt.Println("Connected to MongoDB Atlas!")

	// Initialize collection
	collection = client.Database("golang_db").Collection("todos")

	// Initialize Fiber
	app := fiber.New()

	// Routes
	app.Get("/api/todos", getTodos)
	app.Post("/api/todos", createTodos)
	app.Patch("/api/todos/:id", updateTodos)
	app.Delete("/api/todos/:id", deleteTodos)

	// Start server
	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "5001"
	}

	log.Fatal(app.Listen("0.0.0.0:" + PORT))

}

// GET /api/todos
func getTodos(ctx fiber.Ctx) error {
	var todos []Todo

	opts := options.Find()
	orderBy := ctx.Query("orderBy", "_id")

	switch ctx.Query("sortBy") {
	case "":

	case "asc":
		opts.SetSort(bson.D{{Key: orderBy, Value: 1}})

	case "desc":
		opts.SetSort(bson.D{{Key: orderBy, Value: -1}})

	default:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Sort By can only be asc or desc"})
	}

	cursor, err := collection.Find(context.Background(), bson.M{}, opts)

	if err != nil {
		return err
	}

	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var todo Todo
		if err := cursor.Decode(&todo); err != nil {
			return err
		}

		todos = append(todos, todo)
	}

	return ctx.JSON(todos)
}

func createTodos(ctx fiber.Ctx) error {
	todo := new(Todo)
	// {id:0,completed:false,body:""}

	if err := ctx.Bind().Body(todo); err != nil {
		return err
	}

	if todo.Body == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Todo body cannot be empty"})
	}

	todo.ID = bson.NewObjectID()
	insertResult, err := collection.InsertOne(context.Background(), todo)

	if err != nil {
		return err
	}

	todo.ID = insertResult.InsertedID.(bson.ObjectID)

	return ctx.Status(fiber.StatusCreated).JSON(todo)
}

func updateTodos(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Id cannot be empty !"})
	}

	objectID, err := bson.ObjectIDFromHex(id)

	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid todo id"})
	}

	filter := bson.M{"_id": objectID}
	update := bson.M{"$set": bson.M{"completed": true}}

	var updatedTodo Todo

	err = collection.FindOneAndUpdate(
		context.Background(),
		filter,
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updatedTodo)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error while updating the todo !, Please try again later !"})
	}

	return ctx.Status(fiber.StatusAccepted).JSON(
		fiber.Map{
			"success": "Todo updated", "data": updatedTodo,
		},
	)
}

func deleteTodos(ctx fiber.Ctx) error {
	id := ctx.Params("id")

	if id == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Id cannot be empty !"})
	}

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid todo id"})
	}

	var deleted Todo

	filter := bson.D{{Key: "_id", Value: objectID}}

	err = collection.FindOneAndDelete(context.Background(), filter).Decode(&deleted)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid todo id"})
	} else if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error while deleting the todo !, Please try again later !"})
	}

	return ctx.Status(fiber.StatusNoContent).JSON(fiber.Map{
		"success": "no content",
	})
}
