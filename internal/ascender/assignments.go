package ascender

import (
	"encoding/json"
	"errors"
	"fmt"
)

// AssignmentsResponse contains the status and records from findAssignments.
type AssignmentsResponse struct {
	Code        int          `json:"code"`
	Message     string       `json:"message"`
	Assignments []Assignment `json:"data"`
}

type Assignment struct {
	Title        string `json:"assignment"`
	Note         string `json:"assignmentNote"`
	Category     string `json:"category"`
	Course       string `json:"course"`
	DueDate      string `json:"dueDate"`
	Grade        string `json:"grade"`
	FailingGrade bool   `json:"failingGrade"`
}

// ParseAssignments decodes a findAssignments response body. It preserves
// dates and grades as portal display text.
func ParseAssignments(body []byte) (AssignmentsResponse, error) {
	var response AssignmentsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return AssignmentsResponse{}, fmt.Errorf("decode findAssignments response: %w", err)
	}
	if response.Assignments == nil {
		return AssignmentsResponse{}, errors.New("findAssignments response has no assignment data array")
	}
	return response, nil
}
