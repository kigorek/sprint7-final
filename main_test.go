package main

import (
	"fmt"
	"math"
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
	city := "moscow"

	countCafeCity := len(cafeList[city])

	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, int(math.Min(float64(countCafeCity), float64(100)))},
	}

	for _, v := range requests {
		url := fmt.Sprintf("/cafe?city=%s&count=%d", city, v.count)
		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		body := strings.TrimSpace(response.Body.String())

		var countCafe int
		if body != "" {
			countCafe = len(strings.Split(body, ","))
		}

		assert.Equal(t, v.want, countCafe)
		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeSearch(t *testing.T) {
	city := "moscow"
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {

		url := fmt.Sprintf("/cafe?city=%s&search=%s", city, v.search)
		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		body := strings.TrimSpace(response.Body.String())

		wordsFromCafe := strings.Split(body, ",") //[]
		var entryCount int
		for _, word := range wordsFromCafe {
			entry := strings.Contains(strings.ToLower(word), v.search)
			if entry {
				entryCount++
			}
		}
		assert.Equal(t, v.wantCount, entryCount)
	}

}
