package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
)

// структура игры
type Game struct {
	secretNumber       int    // секретное число
	attempts           int    // попытки
	maxAttempts        int    // число попыток
	difficulty         string // сложность
	history            []int  // история попыток
	rangeMin, rangeMax int    // диапазон чисел
}

// структура json
type GameResult struct {
	Date             string `json:"date"`     // дата игры
	Result           string `json:"result"`   // результат игры
	QuantityAttempts int    `json:"attempts"` // количество попыток
}

// генерация случайного числа из заданной сложности (rangeMin, rangeMax)
func (g *Game) generateNumber() {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	min := g.rangeMin
	max := g.rangeMax
	g.secretNumber = rand.Intn(max-min+1) + min
}

// модуль числа для подсказок по расстоянию
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// результат определения числа с подсказками
func (g Game) checkGuess(guess int) string {

	var result string

	// реализация поиска секретного числа
	if guess > g.secretNumber {
		result = color.BlueString("Секретное число меньше👇\n")
	} else if guess < g.secretNumber {
		result = color.CyanString("Секретное число больше👆\n")
	} else {
		return result + color.New(color.FgGreen, color.Bold).Sprint("🎯 ПОБЕДА!")
	}

	// реализация подсказок расстояния
	var hint string
	diff := abs(guess - g.secretNumber)
	if diff <= 5 {
		hint = " 🔥 Горячо!"
	} else if diff <= 15 {
		hint = " 🙂 Тепло"
	} else {
		hint = " ❄️ Холодно"
	}
	return result + hint

}

// счетчик попыток (сколько осталось)
func (g Game) quantityAttempts() {
	remaining := g.maxAttempts - g.attempts
	color.Yellow("Осталось попыток: %d\n", remaining)
}

// запись истории попыток
func (g *Game) addToHistory(guess int) {
	g.history = append(g.history, guess)
	g.attempts++
}

// вывод истории попыток
func (g Game) showHistory() {
	if len(g.history) == 0 {
		fmt.Println("История попыток пуста")
		return
	}

	fmt.Println("Ваши предыдущие попытки: ")
	for i, val := range g.history {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(val)
	}
	fmt.Println()
}

// выбор сложности игры
func (g *Game) setDifficulty(level string) bool {
	g.difficulty = level
	switch level {
	case "easy":
		g.rangeMin, g.rangeMax, g.maxAttempts = 1, 50, 15
		fmt.Printf("Выбрана сложность easy. Диапазон чисел: %d - %d. Число попыток: %d\n", g.rangeMin, g.rangeMax, g.maxAttempts)
		return true
	case "medium":
		g.rangeMin, g.rangeMax, g.maxAttempts = 1, 100, 10
		fmt.Printf("Выбрана сложность medium. Диапазон чисел: %d - %d. Число попыток: %d\n", g.rangeMin, g.rangeMax, g.maxAttempts)
		return true
	case "hard":
		g.rangeMin, g.rangeMax, g.maxAttempts = 1, 200, 5
		fmt.Printf("Выбрана сложность hard. Диапазон чисел: %d - %d. Число попыток: %d\n", g.rangeMin, g.rangeMax, g.maxAttempts)
		return true
	default:
		fmt.Printf("Введите правильный уровень сложности!\n")
		return false
	}
}

// старт игры
func playGame() {

	game := Game{} // инициализация игры

	//выбор сложности
	for {

		var input string
		fmt.Print("Выберите сложность: (easy/medium/hard)")
		fmt.Scan(&input)

		if game.setDifficulty(input) {
			break
		}
	}
	game.generateNumber() // генерация секретного числа

	// ввод числа и проверка на победу
	for game.attempts < game.maxAttempts {

		guess := getNumberInput("Введите число:")

		game.addToHistory(guess)

		result := game.checkGuess(guess)
		fmt.Println(result)

		if strings.Contains(result, "🎯") {
			break
		}

		game.quantityAttempts()
		game.showHistory()
	}

	// если попытки закончились => вывод сообщения
	if game.attempts >= game.maxAttempts {
		color.Red("\nВы проиграли! Число было: %d", game.secretNumber)
	}

	// запись в json
	result := game.getResult()
	if err := saveResult(result); err != nil {
		fmt.Println("Ошибка сохранения:", err)
	}

}

// проверка введеного числа
func getNumberInput(promt string) int {
	var num int

	for {
		fmt.Print(promt)
		_, err := fmt.Scan(&num)
		if err == nil {
			return num
		}
		fmt.Println("Ошибка! Введите число")
	}
}

// получение результата для записи в json
func (g Game) getResult() GameResult {
	gameTime := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("Время игры: %v\n", gameTime)

	result := "Поражение"
	if g.attempts < g.maxAttempts {
		result = "Победа"
	}

	return GameResult{
		Date:             gameTime,
		Result:           result,
		QuantityAttempts: g.attempts,
	}
}

// проверка файла json и запись в файл
func loadResults(filename string) ([]GameResult, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []GameResult{}, nil
		}
		return nil, err
	}

	var results []GameResult
	err = json.Unmarshal(data, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

// сохранение результата в файл
func saveResult(result GameResult) error {
	results, err := loadResults("results.json")
	if err != nil {
		return err
	}

	results = append(results, result)

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile("results.json", data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func main() {
	for {
		fmt.Println("🎮 ДОБРО ПОЖАЛОВАТЬ В ИГРУ УГАДАЙ ЧИСЛО!")
		playGame()

		// запрос повтора игры
		var again string
		fmt.Print("Сыграть еще раз? y/n")
		fmt.Scan(&again)

		if again != "y" && again != "Y" {
			fmt.Println("До скорой встречи!") // прощальное сообщение
			break
		}
	}
}
