package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type grade struct {
	Course        string `json:"course"`
	MarkingPeriod string `json:"marking_period"`
	Score         int    `json:"score"`
}

type gradesResult struct {
	Synthetic bool    `json:"synthetic"`
	Grades    []grade `json:"grades"`
}

func getGrades(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, gradesResult, error) {
	return nil, gradesResult{
		Synthetic: true,
		Grades: []grade{
			{Course: "Sample Algebra", MarkingPeriod: "Quarter 1", Score: 94},
			{Course: "Sample Earth Science", MarkingPeriod: "Quarter 1", Score: 88},
		},
	}, nil
}

func newHandler() http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "personal-ascender-mcp", Version: "0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_grades",
		Description: "Return fixed synthetic course grades for the connector proof of concept.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, getGrades)

	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true}))
	return mux
}

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8088",
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s/mcp", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
