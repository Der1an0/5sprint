package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// Создаем структуру
	Steps                 int
	TrainingType          string
	Duration              time.Duration
	personaldata.Personal // встроенная структура
}

func (t *Training) Parse(datastring string) (err error) {
	// Разделяем строку на слайс строк
	parts := strings.Split(datastring, ",")
	// Проверяем на ошибку
	if len(parts) != 3 {
		return fmt.Errorf("invalid data format")
	}
	// Преобразуем первый элемент слайса в int
	stepsStr := strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("incorrect format of the number of steps")
	}

	// Проверяем, что количество шагов больше нуля
	if steps <= 0 {
		return fmt.Errorf("the number of steps must be greater than 0")
	}
	// Сохраняем шаги в поле структуры
	t.Steps = steps

	// Обрабатываем тип тренировки
	trainingType := strings.TrimSpace(parts[1])
	if trainingType == "" {
		return fmt.Errorf("wrong type of training")
	}
	// Сохраняем тип тренировки в поле структуры
	t.TrainingType = trainingType

	// Обрабатываем продолжительность тренировки
	durationStr := strings.TrimSpace(parts[2])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("incorrect duration format")
	}

	// Проверяем, что продолжительность положительная
	if duration <= 0 {
		return fmt.Errorf("the duration should be positive")
	}

	// Сохраняем продолжительность в  поле структуры
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	// Вычисляем дистанцию
	distance := spentenergy.Distance(t.Steps, t.Height)

	// Вычисляем среднюю скорость
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// Проверяем тип тренировки
	validTraining := map[string]bool{
		"Бег":    true,
		"бег":    true,
		"Ходьба": true,
		"ходьба": true,
	}

	// Если неизвестный тип тренировки
	if !validTraining[t.TrainingType] {
		return "", fmt.Errorf("incorrect training type")
	}

	// Расчитываем калории
	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег", "бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Height, t.Weight, t.Duration)
	case "Ходьба", "ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Height, t.Weight, t.Duration)
	}

	if err != nil {
		return "", fmt.Errorf("calorie calculation error: %w", err)
	}

	// Форматируем вывод на экран
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories)
	return result, nil
}
