// Вычисление потраченных калорий, пройденной дистанции и средней скорости
// на основе данных о тренировке (тип активности, количество шагов, продолжительность).
package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// Разбирает строку с данными о тренировке на составляющие.
// Функция нужна для извлечения и валидации данных из входной строки формата "шаги,тип_активности,время".
// Возвращает количество шагов, тип активности, продолжительность и ошибку (если есть).
func parseTraining(data string) (int, string, time.Duration, error) {
	lists := strings.Split(data, ",")
	if len(lists) != 3 {
		return 0, "", 0, errors.New("Элементов не 3")
	}

	step, err := strconv.Atoi(lists[0])
	if err != nil {
		return 0, "", 0, errors.New("Ошибка преобразования строки количества шагов в int," + err.Error())

	}
	if step <= 0 {
		return 0, "", 0, errors.New("Шагов меньше 0")
	}

	duration, err := time.ParseDuration(lists[2])
	if err != nil {
		return 0, "", 0, errors.New("Ошибка преобразования строки в time," + err.Error())

	}

	if duration <= 0 {
		return 0, "", 0, errors.New("Время равно или меньше 0")
	}

	return step, lists[1], duration, nil
}

// Рассчитывает пройденную дистанцию в километрах.
// Функция для перевода количества шагов в километры с учетом роста пользователя.
// Формула: дистанция = (рост * коэффициент * шаги) / 1000
func distance(steps int, height float64) float64 {
	lenStep := height * stepLengthCoefficient
	res := (lenStep * float64(steps)) / mInKm
	return res
}

// Рассчитывает среднюю скорость в км/ч.
// Функция для определения интенсивности тренировки.
// Формула: скорость = дистанция / время (в часах)
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

// Является основной экспортируемой функцией пакета.
// Функция для получения полной статистики по тренировке пользователя.
// Принимает сырые данные о тренировке, вес и рост пользователя.
// Возвращает форматированную строку с результатами и ошибку (если есть).
func TrainingInfo(data string, weight, height float64) (string, error) {
	if data == "" {
		err := errors.New("Некорректные входные данные")
		log.Println(err)
		return "", err
	}

	if weight <= 0 {
		err := errors.New("Вес должен быть положительным числом")
		log.Println(err)
		return "", err
	}

	if height <= 0 {
		err := errors.New("Рост должен быть положительным числом")
		log.Println(err)
		return "", err
	}

	step, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", errors.New("Ошибка в функции parseTraining()," + err.Error())
	}

	if step <= 0 {
		err := errors.New("Количество шагов должно быть положительным")
		log.Println(err)
		return "", err
	}

	if duration <= 0 {
		err := errors.New("Продолжительность должна быть положительной")
		log.Println(err)
		return "", err
	}

	distance := distance(step, height)
	speed := meanSpeed(step, height, duration)

	var calories float64
	switch strings.ToLower(strings.TrimSpace(activity)) {
	case "бег":
		calories, err = RunningSpentCalories(step, weight, height, duration)
	case "ходьба":
		calories, err = WalkingSpentCalories(step, weight, height, duration)
	default:
		err := errors.New("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	if err != nil {
		log.Println(err)
		return "", errors.New("Ошибка в расчете калорий," + err.Error())
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity,
		duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}

// Рассчитывает количество потраченных калорий при беге.
// Функция для точного расчета энергозатрат во время беговой тренировки.
// Формула: калории = (вес * средняя_скорость * время_в_минутах) / 60
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Количество шагов должно быть положительным числом")
	}

	if weight <= 0 {
		return 0, errors.New("Вес должен быть положительным числом")
	}

	if height <= 0 {
		return 0, errors.New("Рост должен быть положительным числом")
	}

	if duration <= 0 {
		return 0, errors.New("Продолжительность должна быть положительной")
	}

	speedAvg := meanSpeed(steps, height, duration)
	if speedAvg <= 0 {
		return 0, errors.New("Средняя скорость должна быть положительной")
	}

	minute := duration.Minutes()
	calMin := (weight * speedAvg * minute) / minInH

	return calMin, nil
}

// Рассчитывает количество потраченных калорий при ходьбе.
// Функция для точного расчета энергозатрат во время пешей прогулки.
// Формула: калории = ((вес * средняя_скорость * время_в_минутах) / 60) * коэффициент_ходьбы
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Количество шагов должно быть положительным числом")
	}

	if weight <= 0 {
		return 0, errors.New("Вес должен быть положительным числом")
	}

	if height <= 0 {
		return 0, errors.New("Рост должен быть положительным числом")
	}

	if duration <= 0 {
		return 0, errors.New("Продолжительность должна быть положительной")
	}

	speedAvg := meanSpeed(steps, height, duration)
	if speedAvg <= 0 {
		return 0, errors.New("Средняя скорость должна быть положительной")
	}

	minute := duration.Minutes()
	calMin := (weight * speedAvg * minute) / minInH

	return calMin * walkingCaloriesCoefficient, nil
}
