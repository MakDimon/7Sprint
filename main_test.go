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

// Тест, предоставленный в теоретической части задания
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

// Тест, написан как самостоятельная работа в конце теоретическойц части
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

// Тест-функция 1, итоговая работа 7 спринта
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		city  string
		count int
		want  int
	}{
		{"moscow", 0, 0},
		{"tula", 1, 1},
		{"tula", 2, 2},
		{"moscow", 100, 100},
	}
	for _, v := range requests {
		if v.want > len(cafeList[v.city]) {
			fmt.Print("проверяемое значение ", v.want, " больше, чем позиций в списке кафе; изменено на ")
			v.want = len(cafeList[v.city]) // если в запросе значение больше, чем в списке, присваиваем значение списка
			fmt.Println(v.want)
		}
		request := fmt.Sprintf("/cafe?city=%s&count=%d", v.city, v.count) // формируем запрос
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)

		slice := strings.Split(response.Body.String(), ",") // разбиваем строку на слайс согласно заданию, хотя проще посчитать запятые и нулевую длину :)
		lenslice := len(slice)
		for _, w := range slice {
			if len(w) == 0 { // если в слайсе есть пустые строки, то их вычитаем
				lenslice--
			}
		}

		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.want, lenslice)
	}
}

// Тест-функция 2, итоговая работа 7 спринта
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

		request := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search) // формируем запрос
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)

		slice := strings.Split(response.Body.String(), ",") // разбиваем строку на слайс согласно заданию
		lenslice := len(slice)
		for _, w := range slice {
			if len(w) == 0 { // если в слайсе есть пустые строки, то их вычитаем
				lenslice--
			} else {
				assert.True(t, strings.Contains(strings.ToLower(w), strings.ToLower(v.search)), "в ответе нет искомого слова") // если в строке нет искомого слова, выводим ошибку
			}
		}
		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.wantCount, lenslice)
	}
}
