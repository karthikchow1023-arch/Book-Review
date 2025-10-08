package handlers

import (
	"bookreview/database"
	"bookreview/models"
	"context"

	"github.com/gofiber/fiber/v2"
)

// Get all books
func GetBooks(c *fiber.Ctx) error {
	rows, err := database.DB.Query(context.Background(), "SELECT id, title, author, rating, review FROM books ORDER BY id")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		rows.Scan(&b.ID, &b.Title, &b.Author, &b.Rating, &b.Review)
		books = append(books, b)
	}

	return c.JSON(books)
}

// Get book by ID
func GetBook(c *fiber.Ctx) error {
	id := c.Params("id")
	row := database.DB.QueryRow(context.Background(), "SELECT id, title, author, rating, review FROM books WHERE id=$1", id)

	var b models.Book
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Rating, &b.Review)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Book not found"})
	}

	return c.JSON(b)
}

// Add a new book
func AddBook(c *fiber.Ctx) error {
	var b models.Book
	if err := c.BodyParser(&b); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	_, err := database.DB.Exec(context.Background(), "INSERT INTO books (title, author, rating, review) VALUES ($1,$2,$3,$4)",
		b.Title, b.Author, b.Rating, b.Review)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Book added successfully"})
}

// Update book by ID
func UpdateBook(c *fiber.Ctx) error {
	id := c.Params("id")
	var b models.Book
	if err := c.BodyParser(&b); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	_, err := database.DB.Exec(context.Background(),
		"UPDATE books SET title=$1, author=$2, rating=$3, review=$4 WHERE id=$5",
		b.Title, b.Author, b.Rating, b.Review, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	} 

	return c.JSON(fiber.Map{"message": "Book updated successfully"})
}

// Delete book by ID
func DeleteBook(c *fiber.Ctx) error {
	id := c.Params("id")
	_, err := database.DB.Exec(context.Background(), "DELETE FROM books WHERE id=$1", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Book deleted successfully"})
}
