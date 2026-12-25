package ascender

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// NewLoginRequest builds the ParentPortal sign-in form request from the sign-in page URL.
// The CSRF token must come from the sign-in page for the same session.
func NewLoginRequest(ctx context.Context, portal *url.URL, username, password, csrf string) (*http.Request, error) {
	if portal == nil || portal.Scheme != "https" || portal.Hostname() == "" || portal.User != nil {
		return nil, errors.New("ParentPortal requires an HTTPS URL without embedded credentials")
	}
	if username == "" || password == "" || csrf == "" {
		return nil, errors.New("ParentPortal sign-in requires a username, password and CSRF token")
	}

	endpoint := portal.ResolveReference(&url.URL{Path: "/ParentPortal/loginPP"})
	form := url.Values{
		"username": {username},
		"password": {password},
		"_csrf":    {csrf},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	origin := url.URL{Scheme: portal.Scheme, Host: portal.Host}
	referer := *portal
	referer.Fragment = ""
	referer.RawFragment = ""
	req.Header.Set("Origin", origin.String())
	req.Header.Set("Referer", referer.String())
	return req, nil
}
