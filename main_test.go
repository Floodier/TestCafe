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

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
		"/cafe",
		"/cafe?city=omsk",
		"/cafe?city=tula&count=na",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		fmt.Println(response.Body.String())
	}
}

func TestCafeWhenNotOk(t *testing.T) {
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

	for city := range cafeList {
		totalCityCafe := len(cafeList[city])
		exp100 := totalCityCafe
		if totalCityCafe > 100 {
			exp100 = 100
		}

		requests := []struct {
			count int
			want  int
		}{
			{0, 0},
			{1, 1},
			{2, 2},
			{100, exp100},
		}

		for _, v := range requests {
			url := fmt.Sprintf("/cafe?city=%s&count=%d", city, v.count)
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code, "city: %s, count=%d: status must be 200", city, v.count)
			body := strings.TrimSpace(response.Body.String())

			if v.want == 0 {
				assert.Empty(t, body,
					"city:%s, count = 0. response must be empty", city)
				continue
			}
			cafes := strings.Split(body, ",")

			assert.Equal(t, v.want, len(cafes),
				"city:%s, count:%d, expected:%d, returned:%d, response:%s\n", city, v.count, v.want, len(cafes), body)

		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code, "search=%s: status must be 200", v.search)

		body := strings.TrimSpace(response.Body.String())

		if v.wantCount == 0 {
			assert.Empty(t, body, "search %s must be empty", v.search)
			continue
		}

		cafes := strings.Split(body, ",")

		assert.Equal(t, v.wantCount, len(cafes),
			"search=%s: expected %d cafes, got %d. Response: %s",
			v.search, v.wantCount, len(cafes), body)

		searchLower := strings.ToLower(v.search)
		for _, cafe := range cafes {
			cafe = strings.TrimSpace(cafe)
			cafeLower := strings.ToLower(cafe)

			assert.True(t, strings.Contains(cafeLower, searchLower),
				"search='%s': cafe '%s' should contain '%s'",
				v.search, cafe, v.search)

		}
	}
}
