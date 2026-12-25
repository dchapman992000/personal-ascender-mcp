package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestGetGradesOverMCP(t *testing.T) {
	endpoint := os.Getenv("ASCENDER_MCP_SMOKE_URL")
	if endpoint == "" {
		server := httptest.NewServer(newHandler())
		t.Cleanup(server.Close)
		endpoint = server.URL + "/mcp"
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "grades-smoke-test", Version: "0.1.0"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	tools, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "get_grades" {
		t.Fatalf("expected only get_grades, got %v", tools.Tools)
	}
	if annotations := tools.Tools[0].Annotations; annotations == nil || !annotations.ReadOnlyHint {
		t.Fatal("get_grades must have a read-only annotation")
	}

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_grades", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call get_grades: %v", err)
	}
	if result.IsError {
		t.Fatal("get_grades returned a tool error")
	}
	encoded, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("encode structured result: %v", err)
	}
	var got gradesResult
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("decode structured result: %v", err)
	}
	want := gradesResult{
		Synthetic: true,
		Grades: []grade{
			{Course: "Sample Algebra", MarkingPeriod: "Quarter 1", Score: 94},
			{Course: "Sample Earth Science", MarkingPeriod: "Quarter 1", Score: 88},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("get_grades = %+v, want %+v", got, want)
	}
}
