// Пакет daysteps предоставляет функционал для анализа дневной активности по шагам.
// Выполняет функцию преобразования сырых данных о шагах и времени в удобочитаемую
// статистику, включая пройденную дистанцию и потраченные калории.
package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	sp "github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// Разбирает строку с данными о активности на составляющие.
// Функция нужна для валидации и преобразования входных данных в структурированный формат.
// Возвращает количество шагов, продолжительность активности и ошибку (если есть).
func parsePackage(data string) (int, time.Duration, error) {
	lists := strings.Split(data, ",")
	if len(lists) != 2 {
		return 0, 0, errors.New("Элементов не 2")
	}
	step, err := strconv.Atoi(lists[0])
	if err != nil {
		return 0, 0, errors.New("Oшибка преобразования строки в int, " + err.Error())

	}
	if step <= 0 {
		return 0, 0, errors.New("Шагов меньше 0")
	}
	duration, err := time.ParseDuration(lists[1])

	if err != nil {
		return 0, 0, errors.New("Oшибка преобразования строки в time, " + err.Error())

	}

	if duration <= 0 {
		return 0, 0, errors.New("Время равно или меньше 0")
	}
	return step, duration, nil

}

// Функция для получения полной статистики по дневной активности пользователя.
// Принимает сырые данные о шагах, вес и рост пользователя.
// Возвращает форматированную строку с результатами или пустую строку при ошибках.
func DayActionInfo(data string, weight, height float64) string {
	if data == "" {
		log.Println("Входные данные не могут быть пустыми")
		return ""
	}

	if weight <= 0 {
		log.Println("Вес должен быть положительным числом")
		return ""
	}

	if height <= 0 {
		log.Println("Рост должен быть положительным числом")
		return ""
	}

	step, duration, err := parsePackage(data)
	if err != nil {
		log.Println("Ошибка парсинга данных:", err)
		return ""
	}

	if step <= 0 {
		log.Println("Количество шагов должно быть положительным числом")
		return ""
	}

	if duration <= 0 {
		log.Println("Продолжительность должна быть положительной")
		return ""
	}

	durationMetr := float64(step) * stepLength
	durationKM := durationMetr / mInKm

	calor, err := sp.WalkingSpentCalories(step, weight, height, duration)
	if err != nil {
		log.Println("Ошибка расчета калорий:", err)
		return ""
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		step,
		durationKM,
		calor,
	)

	return result
}
