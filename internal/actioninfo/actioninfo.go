package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// Добавляем методы добавить методы
	Parse(dataString string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// Перебираем значения слайса dataset в цикле
	for i, data := range dataset {
		i++

		// Парсим данные
		err := dp.Parse(data)
		if err != nil {
			log.Printf("parsing error")
			continue
		}

		// Получаем информацию об активности
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("error receiving data")
			continue
		}
		fmt.Println(info)
	}
}
