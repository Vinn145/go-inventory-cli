package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Item struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Stock     int     `json:"stock"`
	Price     float64 `json:"price"`
	CreatedAt string  `json:"created_at"`
}

const fileName = "inventory.json"

// Load items from JSON
func loadItems() ([]Item, error) {
	var items []Item
	data, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return []Item{}, nil
		}
		return nil, err
	}
	json.Unmarshal(data, &items)
	return items, nil
}

// Save items to JSON
func saveItems(items []Item) error {
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, data, 0644)
}

// Add new item
func addItem(id, name string, stock int, price float64) {
	items, _ := loadItems()
	items = append(items, Item{
		ID:        id,
		Name:      name,
		Stock:     stock,
		Price:     price,
		CreatedAt: time.Now().Format("2006-01-02"),
	})
	saveItems(items)
	fmt.Println("✅ Item added:", name)
}

// List all items
func listItems() {
	items, _ := loadItems()
	if len(items) == 0 {
		fmt.Println("⚠️ Inventory is empty")
		return
	}
	fmt.Println("📋 Inventory List:")
	for _, i := range items {
		fmt.Printf("- %s (%s) | Stock: %d | Price: %.2f\n", i.Name, i.ID, i.Stock, i.Price)
	}
}

// Delete item
func deleteItem(id string) {
	items, _ := loadItems()
	var newItems []Item
	found := false
	for _, i := range items {
		if i.ID != id {
			newItems = append(newItems, i)
		} else {
			found = true
		}
	}
	if !found {
		fmt.Println("❌ Item not found:", id)
		return
	}
	saveItems(newItems)
	fmt.Println("🗑️ Item deleted:", id)
}

// Calculate total value
func totalValue() {
	items, _ := loadItems()
	if len(items) == 0 {
		fmt.Println("⚠️ Inventory is empty")
		return
	}
	total := 0.0
	for _, i := range items {
		total += float64(i.Stock) * i.Price
	}
	fmt.Printf("💰 Total inventory value: %.2f\n", total)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [add|list|delete|total] ...")
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 6 {
			fmt.Println("Usage: go run main.go add <id> <name> <stock> <price>")
			return
		}
		stock, _ := strconv.Atoi(os.Args[4])
		price, _ := strconv.ParseFloat(os.Args[5], 64)
		addItem(os.Args[2], os.Args[3], stock, price)

	case "list":
		listItems()

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go run main.go delete <id>")
			return
		}
		deleteItem(os.Args[2])

	case "total":
		totalValue()

	default:
		fmt.Println("Unknown command:", os.Args[1])
	}
}
