package utils

import (
	"strings"
)

// ContainsAny возвращает результат проверки
// вхождения хотя бы одной подстроки в исходной строке
func ContainsAny(str string, subs ...string) bool {

	for _, sub := range subs {
		//Если вхождение есть - возвращаем true
		if strings.Contains(str, sub) {
			return true
		}
	}
	// Если вхождений нет - false
	return false
}
