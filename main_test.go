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

func genUrlCount(city string, count int) string {
	return fmt.Sprintf("/cafe?city=%s&count=%d", city, count)
}

func genUrlSearch(city string, search string) string {
	return fmt.Sprintf("/cafe?city=%s&search=%s", city, search)
}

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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		name    string
		count   int
		want    int
		request string
		status  int
		city    string
	}{
		{
			name:   "No one cafe",
			count:  0,
			want:   0,
			status: http.StatusOK,
			city:   "moscow",
		},
		{
			name:   "One cafe",
			count:  1,
			want:   1,
			status: http.StatusOK,
			city:   "moscow",
		},
		{
			name:   "Two cafe",
			count:  2,
			want:   2,
			status: http.StatusOK,
			city:   "moscow",
		},
		{
			name:   "min cafe and 100",
			count:  100,
			want:   len(cafeList["moscow"]),
			status: http.StatusOK,
			city:   "moscow",
		},
	}
	for _, test := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, genUrlCount(test.city, test.count), nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, test.status, response.Code)

		bodyStr := strings.TrimSpace(response.Body.String())
		lenBody := 0
		if bodyStr != "" {
			lenBody = len(strings.Split(bodyStr, ","))
		}

		assert.Equal(t, test.want, lenBody)

	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
		city      string
		status    int
	}{
		{
			search:    "фасоль",
			wantCount: 0,
			city:      "moscow",
			status:    http.StatusOK,
		},
		{
			search:    "кофе",
			wantCount: 2,
			city:      "moscow",
			status:    http.StatusOK,
		},
		{
			search:    "вилка",
			wantCount: 1,
			city:      "moscow",
			status:    http.StatusOK,
		},
	}
	for _, test := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, genUrlSearch(test.city, test.search), nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, test.status, response.Code)

		bodyStr := strings.TrimSpace(response.Body.String())

		var cafes []string
		if bodyStr != "" {
			cafes = strings.Split(bodyStr, ",")
		}

		assert.Equal(t, test.wantCount, len(cafes))

		for _, cafe := range cafes {
			assert.Contains(t, strings.ToLower(cafe), strings.ToLower(test.search))
		}
	}
}
