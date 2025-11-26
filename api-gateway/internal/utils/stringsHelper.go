package utils

import (
	"fmt"
	"strings"
)

// ContainsAny возвращает результат проверки
// вхождения хотя бы одной подстроки в исходной строке
func ContainsAny(strsMap *map[string]string, subs ...string) error {

	for name, value := range *strsMap {
		for _, sub := range subs {
			//Если вхождение есть - возвращаем true
			if strings.Contains(value, sub) {
				return fmt.Errorf("ошибка значения параметра %s: содержится недопустимый символ: %s", name, sub)
			}
		}
	}
	// Если вхождений нет - false
	return nil
}
