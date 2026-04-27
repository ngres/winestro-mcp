package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	winestro "github.com/nico0302/go-winestro"
)

var client *winestro.Client

type GetProductInput struct {
	SKU string `json:"sku" jsonschema:"the product SKU to look up"`
}

type SearchProductsInput struct {
	Query string `json:"query" jsonschema:"search query to filter products by name or description"`
}

type GetProductOutput struct {
	Product winestro.Product `json:"product"`
}

type SearchProductsOutput struct {
	Products []winestro.Product `json:"products"`
	Count    int                `json:"count"`
}

func handleGetProduct(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input GetProductInput,
) (*mcp.CallToolResult, GetProductOutput, error) {
	if strings.TrimSpace(input.SKU) == "" {
		return nil, GetProductOutput{}, fmt.Errorf("sku is required")
	}

	products, err := client.FetchProducts(winestro.ProductOptions{SKU: input.SKU})
	if err != nil {
		return nil, GetProductOutput{}, fmt.Errorf("fetching product: %w", err)
	}
	if len(products) == 0 {
		return nil, GetProductOutput{}, fmt.Errorf("no product found with SKU %q", input.SKU)
	}

	p := products[0]
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("%s: %s (%.2f €)", p.SKU, p.Name, p.Price)},
		},
	}, GetProductOutput{Product: p}, nil
}

func handleSearchProducts(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input SearchProductsInput,
) (*mcp.CallToolResult, SearchProductsOutput, error) {
	if strings.TrimSpace(input.Query) == "" {
		return nil, SearchProductsOutput{}, fmt.Errorf("query is required")
	}

	products, err := client.FetchProducts(winestro.ProductOptions{Query: input.Query})
	if err != nil {
		return nil, SearchProductsOutput{}, fmt.Errorf("searching products: %w", err)
	}

	lines := make([]string, len(products))
	for i, p := range products {
		lines[i] = fmt.Sprintf("- %s: %s (%.2f €)", p.SKU, p.Name, p.Price)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Found %d product(s):\n%s", len(products), strings.Join(lines, "\n"))},
		},
	}, SearchProductsOutput{Products: products, Count: len(products)}, nil
}

func main() {
	godotenv.Load()
	client = winestro.NewClientFromEnv()
	if client == nil {
		log.Fatal("failed to create WINESTRO client from environment variables")
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "winestro-mcp",
		Version: "v0.1.0",
	}, &mcp.ServerOptions{
		Instructions: "Query wine products from the WINESTRO.",
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_product",
		Description: "Get a wine product by its SKU identifier (e.g. 'SL1+2024')",
	}, handleGetProduct)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_products",
		Description: "Search wine products by name or description",
	}, handleSearchProducts)

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)

	log.Println("winestro-mcp listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
