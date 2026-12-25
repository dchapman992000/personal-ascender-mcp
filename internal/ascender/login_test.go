package ascender

import (
	"net/url"
	"testing"
)

func TestNewLoginRequest(t *testing.T) {
	portal := &url.URL{Scheme: "https", Host: "portal.example", Path: "/ParentPortal/login", RawQuery: "distid=sample"}
	req, err := NewLoginRequest(t.Context(), portal, "sample user", "fake&password", "fake+token")
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "POST" || req.URL.String() != "https://portal.example/ParentPortal/loginPP" {
		t.Fatal("incorrect login method or URL")
	}
	if req.Header.Get("Origin") != "https://portal.example" ||
		req.Header.Get("Referer") != "https://portal.example/ParentPortal/login?distid=sample" {
		t.Fatal("incorrect login origin or referer")
	}
	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}
	if len(req.PostForm) != 3 || req.PostForm.Get("username") != "sample user" ||
		req.PostForm.Get("password") != "fake&password" || req.PostForm.Get("_csrf") != "fake+token" {
		t.Fatal("incorrect form encoding")
	}
}
