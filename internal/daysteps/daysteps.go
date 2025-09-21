package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// Создаем экспортируемую структуру
	Steps                 int
	Duration              time.Duration
	personaldata.Personal // встроенная структура
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// Разделяем строку на слайс строк
	parts := strings.Split(datastring, ",")

	// Проверяем что 2 части
	if len(parts) != 2 {
		return fmt.Errorf("invalid data format")
	}
	// Проверяем на нечисловые символы
	stepsStr := parts[0]
	for i, char := range stepsStr {
		if i == 0 && char == '+' {
			continue // разрешаем + в начале
		}
		if char < '0' || char > '9' {
			return fmt.Errorf("non-numeric characters")
		}
	}

	// Преобразуем первый элемент слайса в int
	stepsStr = strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("incorrect format of the number of steps")
	}

	// Проверяем, количество шагов больше нуля
	if steps <= 0 {
		return fmt.Errorf("the number of steps must be greater than 0")
	}

	// Сохраняем шаги в поле структуры
	ds.Steps = steps

	// Обрабатываем продолжительность тренировки
	durationStr := strings.TrimSpace(parts[1])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("incorrect duration format")
	}

	// Проверяем, что продолжительность положительная
	if duration <= 0 {
		return fmt.Errorf("the duration should be positive")
	}

	// Сохраняем продолжительность в поле структуры
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Проверяем корректность данных
	if ds.Steps <= 0 {
		return "", fmt.Errorf("incorrect step parameters")
	}

	if ds.Duration <= 0 {
		return "", fmt.Errorf("incorrect duration parameters")
	}

	if ds.Weight <= 0 {
		return "", fmt.Errorf("incorrect weight parameters")
	}

	if ds.Height <= 0 {
		return "", fmt.Errorf("incorrect height parameters")
	}

	// Вычисляем дистанцию в метрах и переводим в километры
	distanse := spentenergy.Distance(ds.Steps, ds.Height)

	// Вычисляем калории
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	// Выводим результат
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distanse, calories), nil
}
