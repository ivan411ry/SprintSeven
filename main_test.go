package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}
 func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	cases := []struct {
		count int
	}{
		{0}, {1}, {2}, {100},
 }
 for _, tc := range cases {
	url := fmt.Sprintf("/cafe?city=%s&count=%d", city, tc.count)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	handler.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code, "count=%d", tc.count)
	body := strings.TrimSpace(rr.Body.String())
	var got int
	if body == "" {
		got = 0
	} else {
		got = len(strings.Split(body, ","))
	}
	total := len(cafeList[city])
	want := tc.count
	if want > total {
		want = total
	}
	assert.Equal(t, want, got, "count=%d body=%q", tc.count, body)
	}
 }
 func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	cases := []struct {
		search string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, tc := range cases {
		url := fmt.Sprintf("/cafe?city=%s&search=%s", city, tc.search)
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, url, nil)
		handler.ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code, "search=%q", tc.search)
		body := strings.TrimSpace(rr.Body.String())
		var items [] string
		if body == "" {
			items = []string{}
		} else {
			items = strings.Split(body, ",")
		}
		assert.Equal(t, tc.wantCount, len(items), "search=%q body=%q", tc.search, body)
		for _, name := range items {
			assert.True( t,
			strings.Contains(strings.ToLower(name), strings.ToLower(tc.search)),
		"items%q doesn't containt %q", name, tc.search,)
		}
		}
	}
 
	